package service_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"agentsync/internal/config"
	"agentsync/internal/rules"
	"agentsync/internal/service"
	"agentsync/internal/state"
	"agentsync/skills"
)

func TestAgentSetupPreservesUnrelatedRegistryFields(t *testing.T) {
	s, home := setupAgents(t)
	if err := os.Mkdir(filepath.Join(home, ".claude"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(config.GetConfigDir(), 0700); err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(home, "pending.md")
	if err := os.WriteFile(source, []byte("pending"), 0600); err != nil {
		t.Fatal(err)
	}
	r := rules.Rule{ID: "pending", Name: "Pending", Enabled: true, Kind: rules.KindFile, Source: rules.Source{Origin: rules.OriginLocal, Path: source}, Destinations: []rules.Destination{{ID: "pending-dest", Location: "home", Path: "pending-target.md", Mode: rules.ModeOneWay, Enabled: true}}}
	raw, _ := json.Marshal(r)
	var entry map[string]any
	if err := json.Unmarshal(raw, &entry); err != nil {
		t.Fatal(err)
	}
	entry["futureField"] = map[string]any{"preserve": true}
	doc := map[string]any{"version": 1, "rules": []any{entry}, "registryMetadata": map[string]any{"preserve": true}}
	before, _ := json.Marshal(doc)
	if err := os.WriteFile(rules.LocalRulesPath(), before, 0600); err != nil {
		t.Fatal(err)
	}
	scan, err := s.ScanAgents()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.InstallAgentIntegrations(service.AgentSetupRequest{AgentIDs: []string{scan.Candidates[0].ID}, InstallSkill: true, Confirm: true}); err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile(rules.LocalRulesPath())
	if err != nil {
		t.Fatal(err)
	}
	var stored map[string]any
	if err := json.Unmarshal(after, &stored); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(stored["registryMetadata"], doc["registryMetadata"]) {
		t.Fatal("registration dropped unrelated registry metadata")
	}
	entries := stored["rules"].([]any)
	if !reflect.DeepEqual(entries[0], entry) {
		t.Fatalf("registration rewrote unrelated rule: %+v", entries[0])
	}
}

func TestAgentSetupReusedMultiDestinationRuleReturnsUniqueID(t *testing.T) {
	s, home := setupAgents(t)
	for _, dir := range []string{".claude", ".gemini"} {
		if err := os.Mkdir(filepath.Join(home, dir), 0700); err != nil {
			t.Fatal(err)
		}
	}
	source := filepath.Join(config.GetConfigDir(), "existing", "SKILL.md")
	if err := os.MkdirAll(filepath.Dir(source), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(source, []byte(skills.AgentSync), 0600); err != nil {
		t.Fatal(err)
	}
	r := rules.Rule{ID: "existing-skill", Name: "Existing AgentSync", Enabled: true, Kind: rules.KindSkill, Source: rules.Source{Origin: rules.OriginLocal, Path: source}}
	for _, dir := range []string{".claude", ".gemini"} {
		r.Destinations = append(r.Destinations, rules.Destination{ID: dir, Location: "home", Path: dir + "/skills/agentsync/SKILL.md", Mode: rules.ModeOneWay, Enabled: true})
	}
	if err := rules.SaveLocalRules(&rules.File{Version: 1, Rules: []rules.Rule{r}}); err != nil {
		t.Fatal(err)
	}
	scan, err := s.ScanAgents()
	if err != nil {
		t.Fatal(err)
	}
	ids := []string{}
	for _, c := range scan.Candidates {
		ids = append(ids, c.ID)
	}
	result, err := s.InstallAgentIntegrations(service.AgentSetupRequest{AgentIDs: ids, InstallSkill: true, Confirm: true})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(result.RuleIDs, []string{r.ID}) {
		t.Fatalf("returned rule IDs must be unique: %v", result.RuleIDs)
	}
}

func TestAgentSetupRetriesPartialRegistrationWithoutDuplicateIDs(t *testing.T) {
	s, home := setupAgents(t)
	if err := os.Mkdir(filepath.Join(home, ".claude"), 0700); err != nil {
		t.Fatal(err)
	}
	scan, err := s.ScanAgents()
	if err != nil {
		t.Fatal(err)
	}
	c := scan.Candidates[0]
	req := service.AgentSetupRequest{AgentIDs: []string{c.ID}, InstallSkill: true, Confirm: true}
	first, err := s.InstallAgentIntegrations(req)
	if err != nil {
		t.Fatal(err)
	}
	// Reproduce a late state/native write failure: canonical source and rule
	// persisted, but the final config containing the new alias never committed.
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	cfg.Locations = nil
	cfg.AgentSetupCompleted = false
	if err := config.Save(cfg); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(c.SkillPath, "SKILL.md")); err != nil {
		t.Fatal(err)
	}
	s = service.NewWithInstances(cfg, state.NewState(), nil, nil)
	retry, err := s.InstallAgentIntegrations(req)
	if err != nil {
		t.Fatalf("safe partial setup must be retryable: %v", err)
	}
	if !reflect.DeepEqual(first.RuleIDs, retry.RuleIDs) {
		t.Fatalf("retry duplicated/replaced IDs: %v / %v", first.RuleIDs, retry.RuleIDs)
	}
	report, err := s.GetRulesReport()
	if err != nil || len(report.Rules) != 1 || report.Rules[0].Destinations[0].Files[0].Status != "in_sync" {
		t.Fatalf("retry did not restore actionable registration: %+v %v", report, err)
	}
}

func TestAgentSetupRefusesBlockedRuleBeforeNativeWrites(t *testing.T) {
	for _, mode := range []string{"inside-repo", "inside-existing-source"} {
		t.Run(mode, func(t *testing.T) {
			s, home := setupAgents(t)
			client := filepath.Join(home, ".claude")
			if err := os.Mkdir(client, 0700); err != nil {
				t.Fatal(err)
			}
			cfg, _ := s.GetConfig()
			if mode == "inside-repo" {
				cfg.RootPath = client
			} else {
				r := rules.Rule{ID: "folder-source", Name: "Existing source folder", Enabled: true, Kind: rules.KindFolder, Source: rules.Source{Origin: rules.OriginLocal, Path: client}, Destinations: []rules.Destination{{ID: "other", Location: "home", Path: "other-client", Mode: rules.ModeOneWay, Enabled: true}}}
				if err := rules.SaveLocalRules(&rules.File{Version: 1, Rules: []rules.Rule{r}}); err != nil {
					t.Fatal(err)
				}
			}
			s = service.NewWithInstances(cfg, state.NewState(), nil, nil)
			scan, err := s.ScanAgents()
			if err != nil {
				t.Fatal(err)
			}
			before, _ := os.ReadFile(rules.LocalRulesPath())
			_, err = s.InstallAgentIntegrations(service.AgentSetupRequest{AgentIDs: []string{scan.Candidates[0].ID}, InstallSkill: true, Confirm: true})
			if err == nil {
				t.Fatal("setup reported success for a blocked rule")
			}
			if _, err := os.Stat(filepath.Join(client, "skills", "agentsync", "SKILL.md")); !os.IsNotExist(err) {
				t.Fatal("native target written before collision preflight")
			}
			after, _ := os.ReadFile(rules.LocalRulesPath())
			if string(before) != string(after) {
				t.Fatal("registry modified before collision preflight")
			}
			got, _ := s.GetConfig()
			if got.AgentSetupCompleted {
				t.Fatal("blocked registration marked completed")
			}
		})
	}
}
