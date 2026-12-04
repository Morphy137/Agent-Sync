package service_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"

	"agentsync/internal/config"
	"agentsync/internal/rules"
	"agentsync/internal/rulesync"
	"agentsync/internal/service"
	"agentsync/internal/state"
	"agentsync/skills"
)

func setupRuleCLI(t *testing.T, home string) string {
	t.Helper()
	name := "agentsync-cli"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	p := filepath.Join(home, name)
	if err := os.WriteFile(p, []byte("fixture never executed"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", home)
	return p
}

func setupResultRuleIDs(t *testing.T, result *service.AgentSetupResult) []string {
	t.Helper()
	data, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	var payload struct {
		RuleIDs []string `json:"ruleIds"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		t.Fatal(err)
	}
	return payload.RuleIDs
}

func TestAgentSetupExistingDestinationConflictPreflight(t *testing.T) {
	s, home := setupAgents(t)
	if err := os.Mkdir(filepath.Join(home, ".claude"), 0700); err != nil {
		t.Fatal(err)
	}
	scan, err := s.ScanAgents()
	if err != nil {
		t.Fatal(err)
	}
	c := scan.Candidates[0]
	source := filepath.Join(home, "unrelated-source.md")
	if err := os.WriteFile(source, []byte("not AgentSync"), 0600); err != nil {
		t.Fatal(err)
	}
	existing := rules.Rule{ID: "existing", Name: "Existing owner", Enabled: true, Kind: rules.KindFile, Source: rules.Source{Origin: rules.OriginLocal, Path: source}, Destinations: []rules.Destination{{ID: "original-id", Location: "home", Path: filepath.ToSlash(filepath.Join(".claude", "skills", "agentsync", "SKILL.md")), Mode: rules.ModeOneWay, Enabled: true}}}
	if err := rules.SaveLocalRules(&rules.File{Version: 1, Rules: []rules.Rule{existing}}); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(rules.LocalRulesPath())
	result, err := s.InstallAgentIntegrations(service.AgentSetupRequest{AgentIDs: []string{c.ID}, InstallSkill: true, Confirm: true})
	if err == nil {
		t.Fatalf("existing destination owner must fail before writes: %+v", result)
	}
	after, _ := os.ReadFile(rules.LocalRulesPath())
	if string(before) != string(after) {
		t.Fatal("existing rules modified on conflict")
	}
	if _, err := os.Stat(filepath.Join(c.SkillPath, "SKILL.md")); !os.IsNotExist(err) {
		t.Fatal("native skill written on registration conflict")
	}
	cfg, _ := s.GetConfig()
	if cfg.AgentSetupCompleted {
		t.Fatal("failed registration marked completed")
	}
}

func TestAgentSetupReusesExistingRelevantRuleIDs(t *testing.T) {
	s, home := setupAgents(t)
	if err := os.Mkdir(filepath.Join(home, ".claude"), 0700); err != nil {
		t.Fatal(err)
	}
	scan, err := s.ScanAgents()
	if err != nil {
		t.Fatal(err)
	}
	c := scan.Candidates[0]
	source := filepath.Join(home, "existing-agentsync", "SKILL.md")
	if err := os.MkdirAll(filepath.Dir(source), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(source, []byte(skills.AgentSync), 0600); err != nil {
		t.Fatal(err)
	}
	existing := rules.Rule{ID: "keep-rule-id", Name: "My AgentSync", Enabled: true, Kind: rules.KindSkill, Source: rules.Source{Origin: rules.OriginLocal, Path: source}, Destinations: []rules.Destination{{ID: "keep-destination-id", Location: "home", Path: filepath.ToSlash(filepath.Join(".claude", "skills", "agentsync", "SKILL.md")), Mode: rules.ModeOneWay, Enabled: true}}}
	if err := rules.SaveLocalRules(&rules.File{Version: 1, Rules: []rules.Rule{existing}}); err != nil {
		t.Fatal(err)
	}
	result, err := s.InstallAgentIntegrations(service.AgentSetupRequest{AgentIDs: []string{c.ID}, InstallSkill: true, Confirm: true})
	if err != nil {
		t.Fatal(err)
	}
	if ids := setupResultRuleIDs(t, result); !reflect.DeepEqual(ids, []string{existing.ID}) {
		t.Fatalf("existing relevant rule not reused: %v", ids)
	}
	stored, err := rules.LoadLocalRules()
	if err != nil || len(stored.Rules) != 1 || !reflect.DeepEqual(stored.Rules[0].Destinations, existing.Destinations) {
		t.Fatalf("existing IDs/mapping changed: %+v %v", stored, err)
	}
}

func TestAgentSetupRegistersDurableSelectedRules(t *testing.T) {
	s, home := setupAgents(t)
	for _, name := range []string{".claude", ".codex"} {
		if err := os.Mkdir(filepath.Join(home, name), 0700); err != nil {
			t.Fatal(err)
		}
	}
	setupRuleCLI(t, home)
	cfg, _ := s.GetConfig()
	cfg.BackupPath = filepath.Join(home, "backups")
	cfg.Locations = []config.Location{{Alias: "my-claude", Path: filepath.Join(home, ".claude")}}
	s = service.NewWithInstances(cfg, state.NewState(), nil, nil)
	pendingSource := filepath.Join(home, "pending.md")
	if err := os.WriteFile(pendingSource, []byte("pending unrelated work"), 0600); err != nil {
		t.Fatal(err)
	}
	unrelated := rules.Rule{ID: "unrelated", Name: "Pending work", Enabled: true, Kind: rules.KindFile, Source: rules.Source{Origin: rules.OriginLocal, Path: pendingSource}, Destinations: []rules.Destination{{ID: "pending", Location: "home", Path: "untouched.md", Mode: rules.ModeOneWay, Enabled: true}}}
	if err := rules.SaveLocalRules(&rules.File{Version: rules.CurrentVersion, Rules: []rules.Rule{unrelated}}); err != nil {
		t.Fatal(err)
	}
	scan, err := s.ScanAgents()
	if err != nil {
		t.Fatal(err)
	}
	var selected service.AgentCandidate
	for _, c := range scan.Candidates {
		if c.Path == filepath.Join(home, ".claude") {
			selected = c
		}
	}
	req := service.AgentSetupRequest{AgentIDs: []string{selected.ID}, InstallSkill: true, ConnectMCP: true, Confirm: true}
	result, err := s.InstallAgentIntegrations(req)
	if err != nil {
		t.Fatal(err)
	}
	ids := setupResultRuleIDs(t, result)
	if len(ids) != 2 {
		t.Fatalf("setup must return two durable sync rule IDs, got %v", ids)
	}
	loaded, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	st, err := state.Load()
	if err != nil {
		t.Fatal(err)
	}
	fresh := service.NewWithInstances(loaded, st, nil, nil)
	report, err := fresh.GetRulesReport()
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Rules) != 3 {
		t.Fatalf("want unrelated + selected skill/MCP only: %+v", report.Rules)
	}
	seen := map[string]bool{}
	for _, rs := range report.Rules {
		r := rs.Rule
		if r.ID == "unrelated" {
			continue
		}
		seen[r.ID] = true
		if r.Scope != rules.ScopeLocal || r.Source.Origin != rules.OriginLocal || !r.Enabled {
			t.Fatalf("not an actionable local rule: %+v", r)
		}
		if _, err := os.Stat(r.Source.Path); err != nil {
			t.Fatalf("source missing: %v", err)
		}
		if len(r.Destinations) != 1 || r.Destinations[0].Mode != rules.ModeOneWay {
			t.Fatalf("wrong destinations: %+v", r)
		}
		d := r.Destinations[0]
		want := filepath.Join(selected.SkillPath, "SKILL.md")
		if r.Kind == rules.KindMCP {
			want = selected.MCPPath
			if d.Transform == nil {
				t.Fatal("MCP needs merge transform")
			}
		} else if d.Location != "my-claude" {
			t.Fatalf("existing detected-client alias not reused: %+v", d)
		}
		if len(rs.Destinations) != 1 || rs.Destinations[0].State != rulesync.DestReady || len(rs.Destinations[0].Files) != 1 {
			t.Fatalf("rule not ready: %+v", rs)
		}
		f := rs.Destinations[0].Files[0]
		if filepath.Clean(f.TargetAbs) != filepath.Clean(want) || f.Status != rulesync.StatusInSync {
			t.Fatalf("mapping/status wrong: %+v; want %s", f, want)
		}
	}
	for _, id := range ids {
		if !seen[id] {
			t.Fatalf("unknown returned ID %s", id)
		}
	}
	if _, err := os.Stat(filepath.Join(home, "untouched.md")); !os.IsNotExist(err) {
		t.Fatal("setup applied unrelated pending work")
	}
	again, err := fresh.InstallAgentIntegrations(req)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(ids, setupResultRuleIDs(t, again)) {
		t.Fatal("repeat setup changed managed rule IDs")
	}
	final, err := fresh.GetRulesReport()
	if err != nil || len(final.Rules) != 3 {
		t.Fatalf("duplicate rules on rerun: %+v %v", final, err)
	}
}

func TestAgentSetupMultipleClientsRerunKeepsSharedSource(t *testing.T) {
	s, home := setupAgents(t)
	for _, name := range []string{".claude", ".gemini", ".codex", ".agents"} {
		if err := os.Mkdir(filepath.Join(home, name), 0700); err != nil {
			t.Fatal(err)
		}
	}
	scan, err := s.ScanAgents()
	if err != nil {
		t.Fatal(err)
	}
	ids := []string{}
	for _, c := range scan.Candidates {
		ids = append(ids, c.ID)
	}
	req := service.AgentSetupRequest{AgentIDs: ids, InstallSkill: true, Confirm: true}
	first, err := s.InstallAgentIntegrations(req)
	if err != nil {
		t.Fatal(err)
	}
	if len(first.RuleIDs) != 3 {
		t.Fatalf("Codex/.agents shared path must have one rule, got %v", first.RuleIDs)
	}
	second, err := s.InstallAgentIntegrations(req)
	if err != nil {
		t.Fatalf("shared canonical source rerun failed: %v", err)
	}
	if !reflect.DeepEqual(first.RuleIDs, second.RuleIDs) {
		t.Fatalf("IDs changed: %v / %v", first.RuleIDs, second.RuleIDs)
	}
	report, err := s.GetRulesReport()
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range report.Rules {
		for _, d := range r.Destinations {
			if d.State != rulesync.DestReady || len(d.Files) != 1 || d.Files[0].Status != rulesync.StatusInSync {
				t.Fatalf("not in_sync: %+v", d)
			}
		}
	}
}
