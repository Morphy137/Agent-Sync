package service_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"agentsync/internal/config"
	"agentsync/internal/service"
	"agentsync/internal/state"
)

func antigravityCandidates(t *testing.T, s *service.Service) []service.AgentCandidate {
	t.Helper()
	scan, err := s.ScanAgents()
	if err != nil {
		t.Fatal(err)
	}
	var found []service.AgentCandidate
	for _, c := range scan.Candidates {
		if c.Name == "Antigravity" {
			found = append(found, c)
		}
	}
	return found
}

func TestAgentAntigravityLegacyUsesActiveSharedMCP(t *testing.T) {
	s, home := setupAgents(t)
	legacy := filepath.Join(home, ".gemini", "antigravity")
	if err := os.MkdirAll(legacy, 0700); err != nil {
		t.Fatal(err)
	}
	oldTarget := filepath.Join(legacy, "mcp_config.json")
	old := []byte(`{"mcpServers":{"legacy":{"command":"keep"}}}`)
	if err := os.WriteFile(oldTarget, old, 0600); err != nil {
		t.Fatal(err)
	}
	found := antigravityCandidates(t, s)
	target := filepath.Join(home, ".gemini", "config", "mcp_config.json")
	if len(found) != 1 || found[0].Path != legacy || found[0].MCPPath != target {
		t.Fatalf("want legacy evidence with active shared MCP target %s, got %+v", target, found)
	}
	if _, err := os.Stat(filepath.Dir(target)); !os.IsNotExist(err) {
		t.Fatal("discovery created config directory")
	}
}

func TestAgentAntigravityDeduplicatesGlobalLayoutsAndAliases(t *testing.T) {
	s, home := setupAgents(t)
	for _, rel := range []string{".gemini/antigravity", ".gemini/antigravity-cli", ".gemini/config", "antigravity", ".config/antigravity-cli", "private/deep/antigravity"} {
		if err := os.MkdirAll(filepath.Join(home, rel), 0700); err != nil {
			t.Fatal(err)
		}
	}
	target := filepath.Join(home, ".gemini", "config", "mcp_config.json")
	if err := os.WriteFile(target, []byte(`{"mcpServers":{}}`), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := s.GetConfig()
	if err != nil {
		t.Fatal(err)
	}
	cfg.Locations = []config.Location{{Alias: "legacy", Path: filepath.Join(home, ".gemini", "antigravity-cli")}, {Alias: "shared", Path: filepath.Dir(target)}}
	s = service.NewWithInstances(cfg, state.NewState(), nil, nil)
	found := antigravityCandidates(t, s)
	if len(found) != 1 || found[0].MCPPath != target {
		t.Fatalf("want one logical shared client, got %+v", found)
	}
	firstID := found[0].ID
	if err := os.RemoveAll(filepath.Join(home, ".gemini", "antigravity")); err != nil {
		t.Fatal(err)
	}
	found = antigravityCandidates(t, s)
	if len(found) != 1 || found[0].ID != firstID {
		t.Fatalf("identity changed with evidence layout: %+v", found)
	}
}

func TestAgentAntigravityPreservesCustomMCPPlacement(t *testing.T) {
	for _, base := range []string{"", "home"} {
		t.Run(base, func(t *testing.T) {
			s, home := setupAgents(t)
			dir := filepath.Join(home, "antigravity-cli")
			cfgDir := filepath.Join(home, "agentsync-config")
			for _, p := range []string{dir, cfgDir} {
				if err := os.MkdirAll(p, 0700); err != nil {
					t.Fatal(err)
				}
			}
			custom := `{"version":1,"profiles":[{"id":"antigravity","label":"Antigravity","detect":{"folderNames":["antigravity-cli"]},"placements":{"mcp":{"base":"` + base + `","path":"custom.json","transform":{"type":"json_merge","key":"servers"}}}}]}`
			if err := os.WriteFile(filepath.Join(cfgDir, "recognizers.json"), []byte(custom), 0600); err != nil {
				t.Fatal(err)
			}
			found := antigravityCandidates(t, s)
			target := filepath.Join(dir, "custom.json")
			if base == "home" {
				target = filepath.Join(home, "custom.json")
			}
			if len(found) != 1 || found[0].MCPPath != target {
				t.Fatalf("custom MCP placement overwritten: %+v", found)
			}
		})
	}
}

func TestAgentAntigravityLegacyCLIDirectoryUsesActiveSharedMCP(t *testing.T) {
	s, home := setupAgents(t)
	legacy := filepath.Join(home, ".gemini", "antigravity-cli")
	if err := os.MkdirAll(legacy, 0700); err != nil {
		t.Fatal(err)
	}
	found := antigravityCandidates(t, s)
	if len(found) != 1 || found[0].Path != legacy || found[0].MCPPath != filepath.Join(home, ".gemini", "config", "mcp_config.json") {
		t.Fatalf("legacy CLI directory evidence not recognized: %+v", found)
	}
}

func TestAgentAntigravityRequiresEvidenceAndNeverRecurses(t *testing.T) {
	for _, rel := range []string{".gemini", ".gemini/config", "private/deep/antigravity", "private/deep/.gemini/config", ".gemini/config/mcp_config.json"} {
		t.Run(rel, func(t *testing.T) {
			s, home := setupAgents(t)
			if err := os.MkdirAll(filepath.Join(home, rel), 0700); err != nil {
				t.Fatal(err)
			}
			if strings.HasPrefix(rel, "private/") {
				if err := os.WriteFile(filepath.Join(home, rel, "mcp_config.json"), []byte(`{"mcpServers":{}}`), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if found := antigravityCandidates(t, s); len(found) != 0 {
				t.Fatalf("unsupported folder treated as Antigravity evidence: %+v", found)
			}
		})
	}
}

func TestAgentAntigravityRegistrationWritesOnlyActiveSharedMCP(t *testing.T) {
	for _, legacy := range []bool{false, true} {
		name := "current"
		if legacy {
			name = "legacy"
		}
		t.Run(name, func(t *testing.T) {
			s, home := setupAgents(t)
			target := filepath.Join(home, ".gemini", "config", "mcp_config.json")
			evidence := filepath.Dir(target)
			oldTarget := filepath.Join(home, ".gemini", "antigravity", "mcp_config.json")
			old := []byte(`{"mcpServers":{"old":{"command":"untouched"}}}`)
			if legacy {
				evidence = filepath.Dir(oldTarget)
			}
			if err := os.MkdirAll(evidence, 0700); err != nil {
				t.Fatal(err)
			}
			if legacy {
				if err := os.WriteFile(oldTarget, old, 0600); err != nil {
					t.Fatal(err)
				}
			} else {
				if err := os.WriteFile(target, old, 0600); err != nil {
					t.Fatal(err)
				}
			}
			cli := filepath.Join(home, "agentsync-cli")
			if runtime.GOOS == "windows" {
				cli += ".exe"
			}
			if err := os.WriteFile(cli, []byte("fixture never executed"), 0700); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", home)
			found := antigravityCandidates(t, s)
			if len(found) != 1 {
				t.Fatalf("want one client, got %+v", found)
			}
			req := service.AgentSetupRequest{AgentIDs: []string{found[0].ID}, ConnectMCP: true, Confirm: true}
			if _, err := s.InstallAgentIntegrations(req); err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(target)
			if err != nil {
				t.Fatal(err)
			}
			var doc struct {
				MCPServers map[string]struct {
					Command string   `json:"command"`
					Args    []string `json:"args"`
				} `json:"mcpServers"`
			}
			if err := json.Unmarshal(data, &doc); err != nil {
				t.Fatal(err)
			}
			entry := doc.MCPServers["agentsync"]
			if entry.Command != cli || len(entry.Args) != 1 || entry.Args[0] != "mcp" {
				t.Fatalf("wrong active MCP payload: %s", data)
			}
			if !legacy && doc.MCPServers["old"].Command != "untouched" {
				t.Fatal("lost unrelated server")
			}
			if legacy {
				unchanged, err := os.ReadFile(oldTarget)
				if err != nil || !bytes.Equal(unchanged, old) {
					t.Fatal("legacy file was changed", err)
				}
			}
			if _, err := s.InstallAgentIntegrations(req); err != nil {
				t.Fatal(err)
			}
			again, err := os.ReadFile(target)
			if err != nil || !bytes.Equal(again, data) {
				t.Fatal("registration not idempotent", err)
			}
			rescanned := antigravityCandidates(t, s)
			if len(rescanned) != 1 || !rescanned[0].Configured || rescanned[0].ID != found[0].ID {
				t.Fatalf("registration not recognized: %+v", rescanned)
			}
		})
	}
}

func TestAgentAntigravityDiscoversCurrentGlobalConfigOnly(t *testing.T) {
	s, home := setupAgents(t)
	dir := filepath.Join(home, ".gemini", "config")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(dir, "mcp_config.json")
	if err := os.WriteFile(target, []byte(`{"mcpServers":{}}`), 0600); err != nil {
		t.Fatal(err)
	}
	found := antigravityCandidates(t, s)
	if len(found) != 1 || found[0].Path != dir || found[0].MCPPath != target || !found[0].CanConnectMCP || found[0].Configured {
		t.Fatalf("want current Antigravity configuration candidate, got %+v", found)
	}
	if _, err := os.Stat(filepath.Join(dir, "skills")); !os.IsNotExist(err) {
		t.Fatal("discovery wrote skills")
	}
}
