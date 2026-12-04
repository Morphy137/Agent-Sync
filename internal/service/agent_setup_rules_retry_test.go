package service

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"agentsync/internal/apperr"
	"agentsync/internal/config"
	"agentsync/internal/fsops"
	"agentsync/internal/rules"
	"agentsync/internal/rulesync"
	"agentsync/internal/state"
	"agentsync/internal/transform"
)

func TestAgentSetupRestartRetriesInterruptedMCPUpdate(t *testing.T) {
	for _, stop := range []string{"native-failure", "state-failure", "native-user-edit", "unrelated-native-edit"} {
		t.Run(stop, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv(config.ConfigEnvVar, filepath.Join(home, "config"))
			t.Setenv(rules.HomeOverrideEnvVar, home)
			t.Setenv("HERMES_HOME", filepath.Join(home, ".hermes"))
			t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
			mustWrite := func(path string, data []byte) {
				t.Helper()
				if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, data, 0600); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.Mkdir(filepath.Join(home, ".claude"), 0700); err != nil {
				t.Fatal(err)
			}
			cli := "agentsync-cli"
			if runtime.GOOS == "windows" {
				cli += ".exe"
			}
			mustWrite(filepath.Join(home, cli), []byte("not executed"))
			t.Setenv("PATH", home)
			cfg := config.DefaultConfig()
			cfg.BackupPath = filepath.Join(home, "backups")
			s := NewWithInstances(cfg, state.NewState(), nil, nil)
			scan, err := s.ScanAgents()
			if err != nil || len(scan.Candidates) != 1 {
				t.Fatalf("scan: %+v %v", scan, err)
			}
			c := scan.Candidates[0]
			req := AgentSetupRequest{AgentIDs: []string{c.ID}, ConnectMCP: true, Confirm: true}
			if _, err := s.InstallAgentIntegrations(req); err != nil {
				t.Fatal(err)
			}
			report, err := s.GetRulesReport()
			if err != nil {
				t.Fatal(err)
			}
			rule := report.Rules[0].Rule
			changed, _ := json.Marshal(map[string]any{"mcpServers": map[string]any{"agentsync": map[string]any{"command": "changed-owned-command", "args": []string{"mcp"}}}})
			mustWrite(rule.Source.Path, changed)
			// Exercise the same fully staged commit path as installation, cutting a
			// durable prefix deterministically without timing hooks or process globals.
			registry, err := s.newAgentSetupRegistry()
			if err != nil {
				t.Fatal(err)
			}
			spec := agentMCPSpec(c)
			source, err := registry.add(c, c.MCPPath, changed, rules.KindMCP, &spec)
			if err != nil {
				t.Fatal(err)
			}
			oldNative, _ := os.ReadFile(c.MCPPath)
			current, _ := transform.TargetView(spec, oldNative, []string{"agentsync"})
			managed := registry.previousEntries(s, c.MCPPath, current)
			if managed == nil {
				t.Fatal("missing original ownership")
			}
			rendered, err := transform.Render(spec, source, oldNative, managed.entries)
			if err != nil {
				t.Fatal(err)
			}
			native, err := prepareAgentFile(c, c.MCPPath, rendered.Output, managed)
			if err != nil {
				t.Fatal(err)
			}
			next, err := registry.prepareState(s, []*agentFilePlan{native})
			if err != nil {
				t.Fatal(err)
			}
			if err := registry.stageLocalRules(); err != nil {
				t.Fatal(err)
			}
			statePath := filepath.Join(config.GetConfigDir(), state.StateFileName)
			if err := registry.stageJSON(statePath, next); err != nil {
				t.Fatal(err)
			}
			oldState, _ := os.ReadFile(statePath)
			failedTarget := c.MCPPath
			if stop == "state-failure" {
				failedTarget = statePath
			}
			temps, err := filepath.Glob(failedTarget + ".*" + fsops.TempFileSuffix)
			if err != nil || len(temps) != 1 {
				t.Fatalf("prepared temps: %v (%v)", temps, err)
			}
			if err := os.Remove(temps[0]); err != nil {
				t.Fatal(err)
			}
			_, err = commitAgentPlans(append(registry.plans, native))
			closeAgentPlans(registry.plans)
			closeAgentPlans([]*agentFilePlan{native})
			if err == nil {
				t.Fatal("injected durable-prefix failure was not exercised")
			}
			actualState, _ := os.ReadFile(statePath)
			if !bytes.Equal(actualState, oldState) {
				t.Fatal("new baselines published before verified native update")
			}
			actualNative, _ := os.ReadFile(c.MCPPath)
			if stop == "state-failure" {
				if !bytes.Equal(actualNative, rendered.Output) {
					t.Fatal("native must commit before failed state publication")
				}
			} else if !bytes.Equal(actualNative, oldNative) {
				t.Fatal("failed native commit changed target")
			}
			if stop == "native-user-edit" {
				actualNative = []byte(`{"mcpServers":{"agentsync":{"command":"user-native-edit"}}}`)
				mustWrite(c.MCPPath, actualNative)
			}
			if stop == "unrelated-native-edit" {
				var doc map[string]any
				if err := json.Unmarshal(actualNative, &doc); err != nil {
					t.Fatal(err)
				}
				doc["userSetting"] = "keep native edit"
				actualNative, _ = json.Marshal(doc)
				mustWrite(c.MCPPath, actualNative)
			}
			// No in-memory state from the interrupted service is used on retry.
			loaded, err := config.Load()
			if err != nil {
				t.Fatal(err)
			}
			diskState, err := state.Load()
			if err != nil {
				t.Fatal(err)
			}
			fresh := NewWithInstances(loaded, diskState, nil, nil)
			result, err := fresh.InstallAgentIntegrations(req)
			if stop == "native-user-edit" {
				var app *apperr.Error
				if !errors.As(err, &app) || app.Params["reason"] != "mcp_conflict" {
					t.Fatalf("native user edit must refuse: %v", err)
				}
				after, _ := os.ReadFile(c.MCPPath)
				if !bytes.Equal(after, actualNative) {
					t.Fatal("retry overwrote user's owned-entry edit")
				}
				return
			}
			if err != nil {
				t.Fatalf("restart retry failed: %v", err)
			}
			if len(result.RuleIDs) != 1 || result.RuleIDs[0] != rule.ID {
				t.Fatalf("retry changed IDs: %+v", result)
			}
			after, _ := os.ReadFile(c.MCPPath)
			if stop == "unrelated-native-edit" && !strings.Contains(string(after), "keep native edit") {
				t.Fatal("retry discarded unrelated native edit")
			}
			report, err = fresh.GetRulesReport()
			if err != nil || report.Rules[0].Destinations[0].Files[0].Status != rulesync.StatusInSync {
				t.Fatalf("retry not in sync: %+v %v", report, err)
			}
		})
	}
}
