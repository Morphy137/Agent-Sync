package service_test

import (
	"agentsync/internal/backup"
	"agentsync/internal/transform"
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

func setupAgents(t *testing.T) (*service.Service, string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("AGENTSYNC_HOME_OVERRIDE", home)
	t.Setenv("HERMES_HOME", filepath.Join(home, ".hermes"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv(config.ConfigEnvVar, filepath.Join(home, "agentsync-config"))
	return service.NewWithInstances(config.DefaultConfig(), state.NewState(), nil, nil), home
}

func TestAgentDiscoveryProfilesAndAliases(t *testing.T) {
	s, home := setupAgents(t)
	for _, rel := range []string{".claude", ".codex", ".gemini", ".gemini/antigravity", ".agents", ".config/opencode", ".hermes/profiles/work", "custom/.claude"} {
		if err := os.MkdirAll(filepath.Join(home, rel), 0700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("HERMES_HOME", filepath.Join(home, ".hermes/profiles/work"))
	cfg, _ := s.GetConfig()
	cfg.Locations = []config.Location{{Alias: "custom", Path: filepath.Join(home, "custom/.claude")}}
	s = service.NewWithInstances(cfg, state.NewState(), nil, nil)
	scan, err := s.ScanAgents()
	if err != nil {
		t.Fatal(err)
	}
	if len(scan.Candidates) != 8 {
		t.Fatalf("want 8 configuration directories, got %+v", scan.Candidates)
	}
	ids := map[string]bool{}
	for _, c := range scan.Candidates {
		if !filepath.IsAbs(c.Path) || !filepath.IsAbs(c.SkillPath) || ids[c.ID] {
			t.Fatalf("invalid candidate: %+v", c)
		}
		ids[c.ID] = true
		if c.Name == "Hermes" && (c.CanConnectMCP || c.MCPPath != "") {
			t.Fatal("Hermes MCP must be unsupported")
		}
	}
	second, _ := s.ScanAgents()
	for i, c := range second.Candidates {
		if c.ID != scan.Candidates[i].ID {
			t.Fatal("unstable ids")
		}
	}
	if _, err := os.Stat(filepath.Join(home, "agentsync-config")); !os.IsNotExist(err) {
		t.Fatal("scan persisted data")
	}
}

func TestAgentSkillConsentAndCompletion(t *testing.T) {
	s, home := setupAgents(t)
	dir := filepath.Join(home, ".claude")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	scan, _ := s.ScanAgents()
	id := scan.Candidates[0].ID
	req := service.AgentSetupRequest{AgentIDs: []string{id}, InstallSkill: true}
	if _, err := s.InstallAgentIntegrations(req); err == nil {
		t.Fatal("missing consent accepted")
	}
	if _, err := os.Stat(filepath.Join(dir, "skills")); !os.IsNotExist(err) {
		t.Fatal("wrote before consent")
	}
	req.Confirm = true
	res, err := s.InstallAgentIntegrations(req)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Installed) != 1 || res.Installed[0] != id {
		t.Fatalf("result %+v", res)
	}
	data, err := os.ReadFile(filepath.Join(dir, "skills/agentsync/SKILL.md"))
	if err != nil || len(data) == 0 {
		t.Fatal("skill missing", err)
	}
	cfg, err := config.Load()
	if err != nil || !cfg.AgentSetupCompleted {
		t.Fatal("completion not persisted", err)
	}
	scan, _ = s.ScanAgents()
	if !scan.Completed || !scan.Candidates[0].Configured {
		t.Fatal("scan not configured")
	}
	if _, err = s.InstallAgentIntegrations(req); err != nil {
		t.Fatal("not idempotent", err)
	}
}

func TestAgentDismissPersists(t *testing.T) {
	s, _ := setupAgents(t)
	cfg, err := s.DismissAgentSetup()
	if err != nil || !cfg.AgentSetupCompleted {
		t.Fatal("dismiss failed", err)
	}
	loaded, err := config.Load()
	if err != nil || !loaded.AgentSetupCompleted {
		t.Fatal("dismiss not persisted", err)
	}
}

func TestAgentMCPMergeBackupAndIdempotency(t *testing.T) {
	for _, kind := range []string{".claude", ".codex", ".gemini", ".gemini/antigravity"} {
		t.Run(kind, func(t *testing.T) {
			s, home := setupAgents(t)
			if err := os.MkdirAll(filepath.Join(home, kind), 0700); err != nil {
				t.Fatal(err)
			}
			cli := filepath.Join(home, "agentsync-cli")
			if runtime.GOOS == "windows" {
				cli += ".exe"
			}
			if err := os.WriteFile(cli, []byte("fixture never executed"), 0700); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", home)
			scan, _ := s.ScanAgents()
			var c service.AgentCandidate
			for _, candidate := range scan.Candidates {
				if candidate.Path == filepath.Join(home, kind) {
					c = candidate
				}
			}
			if !scan.CLIFound || scan.CLIPath != cli {
				t.Fatal("CLI not resolved")
			}
			original := `{"unrelated":true,"mcpServers":{"existing":{"command":"keep"}}}`
			spec := transform.Spec{Type: transform.TypeJSONMerge, Key: "mcpServers"}
			if kind == ".codex" {
				original = "theme = \"keep\"\n[mcp_servers.existing]\ncommand = \"keep\"\n"
				spec = transform.Spec{Type: transform.TypeTOMLMerge, Key: "mcp_servers"}
			}
			if err := os.MkdirAll(filepath.Dir(c.MCPPath), 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(c.MCPPath, []byte(original), 0600); err != nil {
				t.Fatal(err)
			}
			req := service.AgentSetupRequest{AgentIDs: []string{c.ID}, ConnectMCP: true, Confirm: true}
			if _, err := s.InstallAgentIntegrations(req); err != nil {
				t.Fatal(err)
			}
			data, _ := os.ReadFile(c.MCPPath)
			if !strings.Contains(string(data), "keep") {
				t.Fatal("unrelated entries lost")
			}
			view, err := transform.TargetView(spec, data, []string{"agentsync"})
			if err != nil {
				t.Fatal(err)
			}
			var entries map[string]struct {
				Command string   `json:"command"`
				Args    []string `json:"args"`
			}
			if err := json.Unmarshal(view, &entries); err != nil {
				t.Fatal(err)
			}
			if entries["agentsync"].Command != cli || strings.Join(entries["agentsync"].Args, " ") != "mcp" {
				t.Fatalf("wrong MCP payload: %s", view)
			}
			cfg, _ := s.GetConfig()
			owner := backup.Owner{Dir: filepath.Dir(c.MCPPath)}
			snapshots, err := backup.ListSnapshots(cfg.BackupPath, owner)
			if err != nil || len(snapshots) != 1 {
				t.Fatal("backup missing", err)
			}
			backed, _ := os.ReadFile(filepath.Join(snapshots[0].Path, filepath.Base(c.MCPPath)))
			if string(backed) != original {
				t.Fatal("backup changed original")
			}
			if _, err := s.InstallAgentIntegrations(req); err != nil {
				t.Fatal("not idempotent", err)
			}
			snapshots, _ = backup.ListSnapshots(cfg.BackupPath, owner)
			if len(snapshots) != 1 {
				t.Fatal("idempotent setup created backup")
			}
			scan, _ = s.ScanAgents()
			for _, candidate := range scan.Candidates {
				if candidate.ID == c.ID && !candidate.Configured {
					t.Fatal("MCP-only setup not configured")
				}
			}
		})
	}
}

func TestAgentMCPMissingCLIIsPreflightError(t *testing.T) {
	s, home := setupAgents(t)
	t.Setenv("PATH", home)
	if err := os.Mkdir(filepath.Join(home, ".claude"), 0700); err != nil {
		t.Fatal(err)
	}
	scan, _ := s.ScanAgents()
	c := scan.Candidates[0]
	_, err := s.InstallAgentIntegrations(service.AgentSetupRequest{AgentIDs: []string{c.ID}, Confirm: true, InstallSkill: true, ConnectMCP: true})
	if err == nil || !strings.Contains(err.Error(), "agentsync-cli") {
		t.Fatal("missing CLI must be clear error", err)
	}
	if _, err := os.Stat(c.SkillPath); !os.IsNotExist(err) {
		t.Fatal("partial skill write on MCP preflight error")
	}
}

func TestAgentDiscoveryUsesCustomProfilesWithoutRecursing(t *testing.T) {
	s, home := setupAgents(t)
	cfgDir := filepath.Join(home, "agentsync-config")
	if err := os.Mkdir(cfgDir, 0700); err != nil {
		t.Fatal(err)
	}
	custom := `{"version":1,"profiles":[{"id":"custom-agent","label":"Custom Agent","detect":{"folderNames":[".my-agent"]},"placements":{"skill":{"path":"skills/{name}"}}}]}`
	if err := os.WriteFile(filepath.Join(cfgDir, "recognizers.json"), []byte(custom), 0600); err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{".my-agent", "private/deep/.my-agent", "unknown"} {
		if err := os.MkdirAll(filepath.Join(home, rel), 0700); err != nil {
			t.Fatal(err)
		}
	}
	scan, err := s.ScanAgents()
	if err != nil {
		t.Fatal(err)
	}
	if len(scan.Candidates) != 1 || scan.Candidates[0].Name != "Custom Agent" || scan.Candidates[0].Path != filepath.Join(home, ".my-agent") {
		t.Fatalf("custom shallow discovery: %+v", scan.Candidates)
	}
}

func TestAgentMCPRespectsConfiguredTransform(t *testing.T) {
	s, home := setupAgents(t)
	cfgDir := filepath.Join(home, "agentsync-config")
	if err := os.Mkdir(cfgDir, 0700); err != nil {
		t.Fatal(err)
	}
	custom := `{"version":1,"profiles":[{"id":"custom-agent","label":"Custom Agent","detect":{"folderNames":[".my-agent"]},"placements":{"mcp":{"path":"native.json","transform":{"type":"json_merge","key":"servers"}}}}]}`
	if err := os.WriteFile(filepath.Join(cfgDir, "recognizers.json"), []byte(custom), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(home, ".my-agent"), 0700); err != nil {
		t.Fatal(err)
	}
	cli := filepath.Join(home, "agentsync-cli")
	if runtime.GOOS == "windows" {
		cli += ".exe"
	}
	if err := os.WriteFile(cli, []byte("fixture"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", home)
	scan, err := s.ScanAgents()
	if err != nil {
		t.Fatal(err)
	}
	c := scan.Candidates[0]
	if _, err := s.InstallAgentIntegrations(service.AgentSetupRequest{AgentIDs: []string{c.ID}, ConnectMCP: true, Confirm: true}); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(c.MCPPath)
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	if _, ok := doc["servers"]; !ok {
		t.Fatal("ignored configured transform key")
	}
}

func TestAgentScanReadOnly(t *testing.T) {
	s, home := setupAgents(t)
	scan, err := s.ScanAgents()
	if err != nil {
		t.Fatal(err)
	}
	if scan.Completed || len(scan.Candidates) != 0 {
		t.Fatalf("unexpected scan: %+v", scan)
	}
	entries, err := os.ReadDir(home)
	if err != nil || len(entries) != 0 {
		t.Fatal("scan wrote files", err)
	}
}
