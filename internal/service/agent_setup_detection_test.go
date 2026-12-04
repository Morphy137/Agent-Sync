package service_test

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"agentsync/internal/config"
	"agentsync/internal/recognize"
	"agentsync/internal/rules"
	"agentsync/internal/service"
	"agentsync/internal/state"
)

// Snapshot only the isolated fixture: discovery must not add files or alter bytes.
func agentDiscoverySnapshot(t *testing.T, root string) map[string]string {
	t.Helper()
	snapshot := map[string]string{}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if entry.IsDir() {
			snapshot[rel] = "directory"
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		snapshot[rel] = string(data)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return snapshot
}

func TestAgentGenericLocationsUseSharedIdentityMatcher(t *testing.T) {
	s, home := setupAgents(t)
	unknown := filepath.Join(home, ".pencil")
	if err := os.MkdirAll(filepath.Join(unknown, "skills"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(unknown, "settings.json"), []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(unknown, "AGENTS.md"), []byte("# Generic instructions"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "servers.json"), []byte(`{"mcpServers":{}}`), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := s.GetConfig()
	if err != nil {
		t.Fatal(err)
	}
	cfg.RootPath = home
	cfg.Locations = []config.Location{{Alias: "pencil", Path: unknown}}
	s = service.NewWithInstances(cfg, state.NewState(), nil, nil)
	locations, err := s.ListLocations()
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, location := range locations {
		if location.Alias == "pencil" {
			found = true
			if !location.Exists || location.ProfileID != "" || location.ProfileLabel != "" {
				t.Errorf("generic location was attributed: %+v", location)
			}
		}
	}
	if !found {
		t.Fatal("configured location missing")
	}
	suggestion, err := s.SuggestPlacement(rules.Source{Origin: rules.OriginRepo, Path: "servers.json"}, "pencil")
	if err != nil {
		t.Fatal(err)
	}
	if suggestion.Detected || suggestion.ProfileID != "" || suggestion.Location != "pencil" || suggestion.Path != "servers.json" || suggestion.Transform != nil {
		t.Errorf("generic location redirected: %+v", suggestion)
	}
}

func TestAgentDiscoveryDisabledProfilesStayDisabledInFixedDirectories(t *testing.T) {
	s, home := setupAgents(t)
	profiles := []recognize.Profile{}
	for _, fixture := range []struct{ id, rel string }{
		{"claude-code", ".claude"}, {"codex-cli", ".codex"}, {"gemini-cli", ".gemini"},
		{"opencode", ".config/opencode"}, {"shared-agents", ".agents"}, {"antigravity", ".gemini/antigravity"},
	} {
		if err := os.MkdirAll(filepath.Join(home, filepath.FromSlash(fixture.rel)), 0700); err != nil {
			t.Fatal(err)
		}
		profiles = append(profiles, recognize.Profile{ID: fixture.id, Disabled: true})
	}
	// This special evidence path must also respect the disabled Antigravity profile.
	shared := filepath.Join(home, ".gemini", "config")
	if err := os.MkdirAll(shared, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(shared, "mcp_config.json"), []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	configDir := config.GetConfigDir()
	if err := os.MkdirAll(configDir, 0700); err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(recognize.Set{Version: recognize.SchemaVersion, Profiles: profiles})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(configDir, recognize.UserFileName), data, 0600); err != nil {
		t.Fatal(err)
	}
	before := agentDiscoverySnapshot(t, home)
	scan, err := s.ScanAgents()
	if err != nil {
		t.Fatal(err)
	}
	if len(scan.Candidates) != 0 {
		t.Errorf("disabled profiles returned from fixed paths: %+v", scan.Candidates)
	}
	if after := agentDiscoverySnapshot(t, home); !reflect.DeepEqual(before, after) {
		t.Error("discovery wrote fixture")
	}
}

func TestAgentDiscoveryFixedDirectoriesRespectRecognizerIdentity(t *testing.T) {
	for _, mode := range []string{"renamed", "ambiguous", "disabled"} {
		t.Run(mode, func(t *testing.T) {
			s, home := setupAgents(t)
			claude := filepath.Join(home, ".claude")
			renamed := filepath.Join(home, "custom", "my-claude")
			for _, dir := range []string{claude, renamed} {
				if err := os.MkdirAll(dir, 0700); err != nil {
					t.Fatal(err)
				}
			}
			profile := `{"id":"claude-code","label":"My Claude","detect":{"folderNames":["my-claude"]},"placements":{"skill":{"path":"custom-skills/{name}"}}}`
			if mode == "ambiguous" {
				profile = `{"id":"other-claude","label":"Other Claude","detect":{"folderNames":[".claude"]},"placements":{"skill":{"path":"skills/{name}"}}}`
			}
			if mode == "disabled" {
				profile = `{"id":"claude-code","disabled":true}`
			}
			configDir := config.GetConfigDir()
			if err := os.MkdirAll(configDir, 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(configDir, recognize.UserFileName), []byte(`{"version":1,"profiles":[`+profile+`]}`), 0600); err != nil {
				t.Fatal(err)
			}
			cfg, err := s.GetConfig()
			if err != nil {
				t.Fatal(err)
			}
			cfg.Locations = []config.Location{{Alias: "custom-alias", Path: renamed}}
			s = service.NewWithInstances(cfg, state.NewState(), nil, nil)
			before := agentDiscoverySnapshot(t, home)
			scan, err := s.ScanAgents()
			if err != nil {
				t.Fatal(err)
			}
			if mode == "renamed" {
				if len(scan.Candidates) != 1 || scan.Candidates[0].Path != renamed || scan.Candidates[0].Name != "My Claude" || scan.Candidates[0].SkillPath != filepath.Join(renamed, "custom-skills", "agentsync") {
					t.Errorf("fixed directory bypassed loaded override: %+v", scan.Candidates)
				}
			} else if len(scan.Candidates) != 0 {
				t.Errorf("%s identity must not be scanned: %+v", mode, scan.Candidates)
			}
			if after := agentDiscoverySnapshot(t, home); !reflect.DeepEqual(before, after) {
				t.Error("discovery wrote fixture")
			}
		})
	}
}

func TestAgentDiscoveryAntigravitySharedConfigRespectsIdentity(t *testing.T) {
	for _, mode := range []string{"default", "label-only", "renamed", "renamed-present", "custom-config", "ambiguous", "disabled"} {
		t.Run(mode, func(t *testing.T) {
			s, home := setupAgents(t)
			shared := filepath.Join(home, ".gemini", "config")
			if err := os.MkdirAll(shared, 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(shared, "mcp_config.json"), []byte(`{"mcpServers":{}}`), 0600); err != nil {
				t.Fatal(err)
			}
			defaults, err := recognize.Defaults()
			if err != nil {
				t.Fatal(err)
			}
			var profile recognize.Profile
			for _, p := range defaults.Profiles {
				if p.ID == "antigravity" {
					profile = p
				}
			}
			wantPath := shared
			profiles := []recognize.Profile{}
			if mode != "default" {
				profile.Label = "Work Antigravity"
				if mode == "renamed" || mode == "renamed-present" {
					profile.Detect.FolderNames = []string{"work-antigravity"}
					wantPath = ""
					if mode == "renamed-present" {
						wantPath = filepath.Join(home, "work-antigravity")
						if err := os.MkdirAll(wantPath, 0700); err != nil {
							t.Fatal(err)
						}
					}
				}
				if mode == "custom-config" || mode == "ambiguous" {
					profile.Detect.FolderNames = []string{"config"}
				}
				if mode == "disabled" {
					profile.Disabled = true
					wantPath = ""
				}
				profiles = append(profiles, profile)
				if mode == "ambiguous" {
					other := profile
					other.ID = "other-antigravity"
					profiles = append(profiles, other)
					wantPath = ""
				}
			}
			data, err := json.Marshal(recognize.Set{Version: recognize.SchemaVersion, Profiles: profiles})
			if err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(config.GetConfigDir(), 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(recognize.UserFilePath(), data, 0600); err != nil {
				t.Fatal(err)
			}
			before := agentDiscoverySnapshot(t, home)
			scan, err := s.ScanAgents()
			if err != nil {
				t.Fatal(err)
			}
			var found []service.AgentCandidate
			for _, candidate := range scan.Candidates {
				// The parent .gemini is independently a Gemini CLI candidate.
				if candidate.Path != filepath.Dir(shared) {
					found = append(found, candidate)
				}
			}
			if wantPath == "" {
				if len(found) != 0 {
					t.Errorf("excluded or ambiguous identity returned: %+v", found)
				}
			} else if len(found) != 1 || found[0].Path != wantPath || found[0].Name != profile.Label || found[0].MCPPath != filepath.Join(shared, "mcp_config.json") {
				t.Errorf("want %s at %s with shared MCP target, got %+v", profile.Label, wantPath, found)
			}
			if after := agentDiscoverySnapshot(t, home); !reflect.DeepEqual(before, after) {
				t.Error("discovery wrote fixture")
			}
		})
	}
}

func TestAgentDiscoveryRejectsScreenshotGenericDirectoriesReadOnly(t *testing.T) {
	s, home := setupAgents(t)
	for _, rel := range []string{".arduinoIDE", ".pencil", ".openclaw", ".qwen", ".agent", ".config/waveterm"} {
		dir := filepath.Join(home, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Join(dir, "skills"), 0700); err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"settings.json", "AGENTS.md"} {
			if err := os.WriteFile(filepath.Join(dir, name), []byte("{}"), 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
	before := agentDiscoverySnapshot(t, home)
	scan, err := s.ScanAgents()
	if err != nil {
		t.Fatal(err)
	}
	if len(scan.Candidates) != 0 {
		t.Errorf("unknown application directories became agents: %+v", scan.Candidates)
	}
	if after := agentDiscoverySnapshot(t, home); !reflect.DeepEqual(before, after) {
		t.Errorf("discovery mutated fixture: before=%v after=%v", before, after)
	}
}
