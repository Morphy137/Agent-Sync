package service_test

import (
	"os"
	"path/filepath"
	"testing"

	"agentsync/internal/config"
	"agentsync/internal/rules"
	"agentsync/internal/rulesync"
	"agentsync/internal/service"
	"agentsync/internal/state"
)

func TestAgentSetupDoesNotUseShadowedBuiltinHomeMapping(t *testing.T) {
	s, home := setupAgents(t)
	client := filepath.Join(home, ".claude")
	if err := os.Mkdir(client, 0700); err != nil {
		t.Fatal(err)
	}
	cfg, _ := s.GetConfig()
	cfg.Locations = []config.Location{{Alias: rules.BuiltinHomeAlias, Path: client}}
	s = service.NewWithInstances(cfg, state.NewState(), nil, nil)
	scan, err := s.ScanAgents()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.InstallAgentIntegrations(service.AgentSetupRequest{AgentIDs: []string{scan.Candidates[0].ID}, InstallSkill: true, Confirm: true}); err != nil {
		t.Fatal(err)
	}
	report, err := s.GetRulesReport()
	if err != nil {
		t.Fatal(err)
	}
	dest := report.Rules[0].Destinations[0]
	if len(dest.Files) != 1 || dest.Files[0].TargetAbs != filepath.Join(client, "skills", "agentsync", "SKILL.md") || dest.Files[0].Status != rulesync.StatusInSync {
		t.Fatalf("builtin home resolved against shadow config mapping: %+v", dest)
	}
	loaded, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Locations[0].Alias != "home" || loaded.Locations[0].Path != client {
		t.Fatal("setup overwrote existing alias")
	}
}
