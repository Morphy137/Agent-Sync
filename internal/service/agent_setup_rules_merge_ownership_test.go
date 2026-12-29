package service_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"agentsync/internal/apperr"
	"agentsync/internal/rules"
	"agentsync/internal/rulesync"
	"agentsync/internal/service"
	"agentsync/internal/state"
	"agentsync/internal/transform"
)

func TestAgentSetupMCPMergeOwnership(t *testing.T) {
	for _, client := range []string{".claude", ".codex"} {
		for _, disabled := range []string{"neither", "rule", "destination"} {
			for _, ownership := range []string{"disjoint", "owned", "orphan"} {
				t.Run(client+"/"+disabled+"/"+ownership, func(t *testing.T) {
					s, home := setupAgents(t)
					if err := os.Mkdir(filepath.Join(home, client), 0700); err != nil {
						t.Fatal(err)
					}
					setupRuleCLI(t, home)
					scan, err := s.ScanAgents()
					if err != nil || len(scan.Candidates) != 1 {
						t.Fatalf("scan: %+v %v", scan, err)
					}
					c := scan.Candidates[0]
					spec := transform.Spec{Type: transform.TypeJSONMerge, Key: "mcpServers"}
					native := []byte(`{"theme":"keep","mcpServers":{"other":{"command":"keep"}}}`)
					if client == ".codex" {
						spec = transform.Spec{Type: transform.TypeTOMLMerge, Key: "mcp_servers"}
						native = []byte("theme = \"keep\"\n[mcp_servers.other]\ncommand = \"keep\"\n")
					}
					if err := os.WriteFile(c.MCPPath, native, 0600); err != nil {
						t.Fatal(err)
					}
					entries := map[string]any{"other": map[string]any{"command": "keep"}}
					if ownership == "owned" {
						entries["agentsync"] = map[string]any{"command": "existing-owner"}
					}
					// Merge sources are canonical JSON even for TOML targets.
					sourceData, _ := json.Marshal(map[string]any{spec.Key: entries})
					source := filepath.Join(home, "existing-mcp.json")
					if err := os.WriteFile(source, sourceData, 0600); err != nil {
						t.Fatal(err)
					}
					rel, err := filepath.Rel(home, c.MCPPath)
					if err != nil {
						t.Fatal(err)
					}
					r := rules.Rule{ID: "existing-mcp", Name: "Existing MCP", Enabled: disabled != "rule", Kind: rules.KindFile,
						Source:       rules.Source{Origin: rules.OriginLocal, Path: source},
						Destinations: []rules.Destination{{ID: "dest", Enabled: disabled != "destination", Location: "home", Path: filepath.ToSlash(rel), Mode: rules.ModeOneWay, Transform: &rules.Transform{Type: spec.Type, Key: spec.Key}}}}
					if err := rules.SaveLocalRules(&rules.File{Version: 1, Rules: []rules.Rule{r}}); err != nil {
						t.Fatal(err)
					}
					// Unknown fields and disabled flags must survive registration untouched.
					before, err := os.ReadFile(rules.LocalRulesPath())
					if err != nil {
						t.Fatal(err)
					}
					var doc map[string]any
					if err := json.Unmarshal(before, &doc); err != nil {
						t.Fatal(err)
					}
					originalRule := doc["rules"].([]any)[0].(map[string]any)
					originalRule["futureField"] = "preserve"
					doc["registryMetadata"] = "preserve"
					before, _ = json.Marshal(doc)
					if err := os.WriteFile(rules.LocalRulesPath(), before, 0600); err != nil {
						t.Fatal(err)
					}
					st := state.NewState()
					if ownership == "orphan" {
						st.SetBaseline(rulesync.ManagedKey(r.ID, "dest"), rulesync.ManagedEntriesRel, "other,agentsync")
					}
					cfg, _ := s.GetConfig()
					cfg.BackupPath = filepath.Join(home, "backups")
					s = service.NewWithInstances(cfg, st, nil, nil)
					_, err = s.InstallAgentIntegrations(service.AgentSetupRequest{AgentIDs: []string{c.ID}, ConnectMCP: true, Confirm: true})
					after, readErr := os.ReadFile(rules.LocalRulesPath())
					if readErr != nil {
						t.Fatal(readErr)
					}
					gotNative, readErr := os.ReadFile(c.MCPPath)
					if readErr != nil {
						t.Fatal(readErr)
					}
					if ownership != "disjoint" {
						var app *apperr.Error
						if !errors.As(err, &app) || app.Params["reason"] != "rule_conflict" {
							t.Fatalf("actual or retained owner must block setup: %v", err)
						}
						if !bytes.Equal(before, after) || !bytes.Equal(native, gotNative) {
							t.Fatal("conflict changed registry or native config")
						}
						cfg, _ = s.GetConfig()
						if cfg.AgentSetupCompleted {
							t.Fatal("conflict marked setup complete")
						}
					} else {
						if err != nil {
							t.Fatalf("disjoint merge rule blocked setup: %v", err)
						}
						var stored map[string]any
						if err := json.Unmarshal(after, &stored); err != nil {
							t.Fatal(err)
						}
						storedRules := stored["rules"].([]any)
						if len(storedRules) != 2 || !reflect.DeepEqual(storedRules[0], originalRule) || stored["registryMetadata"] != "preserve" {
							t.Fatalf("registration rewrote existing raw config: %s", after)
						}
						view, err := transform.TargetView(spec, gotNative, []string{"other", "agentsync"})
						var got map[string]json.RawMessage
						if err != nil || json.Unmarshal(view, &got) != nil || got["agentsync"] == nil || string(got["other"]) != `{"command":"keep"}` {
							t.Fatalf("setup lost merge entries: %s (%v)", view, err)
						}
					}
					gotSource, readErr := os.ReadFile(source)
					if readErr != nil || !bytes.Equal(sourceData, gotSource) {
						t.Fatalf("setup changed existing source: %v", readErr)
					}
				})
			}
		}
	}
}
