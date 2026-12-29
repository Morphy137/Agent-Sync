package service_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"agentsync/internal/config"
	"agentsync/internal/rulesync"
	"agentsync/internal/service"
	"agentsync/internal/state"
	"agentsync/internal/transform"
)

func TestAgentSetupManagedMCPSourceChangesResyncNativeClients(t *testing.T) {
	for _, kind := range []string{".claude", ".codex", ".gemini", ".gemini/antigravity", ".custom"} {
		t.Run(kind, func(t *testing.T) {
			s, home := setupAgents(t)
			if err := os.MkdirAll(filepath.Join(home, kind), 0700); err != nil {
				t.Fatal(err)
			}
			if kind == ".custom" {
				if err := os.MkdirAll(config.GetConfigDir(), 0700); err != nil {
					t.Fatal(err)
				}
				custom := `{"version":1,"profiles":[{"id":"custom-agent","label":"Custom","detect":{"folderNames":[".custom"]},"placements":{"mcp":{"path":"native.json","transform":{"type":"json_merge","key":"servers"}}}}]}`
				if err := os.WriteFile(filepath.Join(config.GetConfigDir(), "recognizers.json"), []byte(custom), 0600); err != nil {
					t.Fatal(err)
				}
			}
			cli := setupRuleCLI(t, home)
			cfg, _ := s.GetConfig()
			cfg.BackupPath = filepath.Join(home, "backups")
			s = service.NewWithInstances(cfg, state.NewState(), nil, nil)
			scan, err := s.ScanAgents()
			if err != nil {
				t.Fatal(err)
			}
			var c service.AgentCandidate
			for _, candidate := range scan.Candidates {
				if candidate.Path == filepath.Join(home, kind) {
					c = candidate
				}
			}
			spec := transform.Spec{Type: transform.TypeJSONMerge, Key: "mcpServers"}
			original := `{"unrelatedSecret":"fixture-secret","mcpServers":{"other":{"command":"keep"}}}`
			if kind == ".codex" {
				spec = transform.Spec{Type: transform.TypeTOMLMerge, Key: "mcp_servers"}
				original = "unrelatedSecret = \"fixture-secret\"\n[mcp_servers.other]\ncommand = \"keep\"\n"
			}
			if kind == ".custom" {
				spec.Key = "servers"
				original = `{"unrelatedSecret":"fixture-secret","servers":{"other":{"command":"keep"}}}`
			}
			if err := os.MkdirAll(filepath.Dir(c.MCPPath), 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(c.MCPPath, []byte(original), 0600); err != nil {
				t.Fatal(err)
			}
			req := service.AgentSetupRequest{AgentIDs: []string{c.ID}, ConnectMCP: true, Confirm: true}
			result, err := s.InstallAgentIntegrations(req)
			if err != nil {
				t.Fatal(err)
			}
			report, err := s.GetRulesReport()
			if err != nil || len(report.Rules) != 1 {
				t.Fatalf("report: %+v %v", report, err)
			}
			r := report.Rules[0].Rule
			d := r.Destinations[0]
			if len(result.RuleIDs) != 1 || d.Transform == nil || d.Transform.Key != spec.Key || d.Transform.Type != spec.Type {
				t.Fatalf("wrong managed transform: %+v", r)
			}
			source, err := os.ReadFile(r.Source.Path)
			if err != nil {
				t.Fatal(err)
			}
			var doc map[string]map[string]json.RawMessage
			if err := json.Unmarshal(source, &doc); err != nil || len(doc) != 1 || len(doc[spec.Key]) != 1 || doc[spec.Key]["agentsync"] == nil {
				t.Fatalf("source copied unrelated native configuration: %s (%v)", source, err)
			}
			changed, _ := json.Marshal(map[string]any{spec.Key: map[string]any{"agentsync": map[string]any{"command": cli, "args": []string{"mcp", "--fixture"}}}})
			if err := os.WriteFile(r.Source.Path, changed, 0600); err != nil {
				t.Fatal(err)
			}
			again, err := s.InstallAgentIntegrations(req)
			if err != nil {
				t.Fatalf("owned source update must apply safely: %v", err)
			}
			if !reflect.DeepEqual(result.RuleIDs, again.RuleIDs) {
				t.Fatal("source change replaced rule IDs")
			}
			native, _ := os.ReadFile(c.MCPPath)
			view, err := transform.TargetView(spec, native, []string{"agentsync"})
			if err != nil {
				t.Fatal(err)
			}
			want, _ := transform.SourceView(spec, changed)
			if string(view) != string(want) {
				t.Fatalf("source change not applied: %s", view)
			}
			report, err = s.GetRulesReport()
			if err != nil || report.Rules[0].Destinations[0].Files[0].Status != rulesync.StatusInSync {
				t.Fatalf("managed source did not reach in_sync: %+v %v", report, err)
			}
			// Exercise the ordinary rule engine after setup, not just the setup writer.
			changed, _ = json.Marshal(map[string]any{spec.Key: map[string]any{"agentsync": map[string]any{"command": cli, "args": []string{"mcp", "--next"}}}})
			if err := os.WriteFile(r.Source.Path, changed, 0600); err != nil {
				t.Fatal(err)
			}
			applied, err := s.SyncRules()
			if err != nil || applied.Written != 1 {
				t.Fatalf("rule is not actionable: %+v %v", applied, err)
			}
			native, _ = os.ReadFile(c.MCPPath)
			if !strings.Contains(string(native), "fixture-secret") || !strings.Contains(string(native), "keep") {
				t.Fatal("sync lost unrelated native entries")
			}
		})
	}
}
