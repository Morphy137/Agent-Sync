package service_test

import (
	"os"
	"path/filepath"
	"testing"

	"agentsync/internal/service"
)

func TestAgentSetupDeduplicatesSharedSkillDestination(t *testing.T) {
	s, home := setupAgents(t)
	for _, rel := range []string{".codex", ".agents"} {
		if err := os.MkdirAll(filepath.Join(home, rel), 0700); err != nil {
			t.Fatal(err)
		}
	}
	scan, err := s.ScanAgents()
	if err != nil {
		t.Fatal(err)
	}
	ids := []string{}
	for _, candidate := range scan.Candidates {
		ids = append(ids, candidate.ID)
	}
	if len(ids) != 2 {
		t.Fatalf("expected Codex and shared skills, got %+v", scan.Candidates)
	}
	result, err := s.InstallAgentIntegrations(service.AgentSetupRequest{AgentIDs: ids, InstallSkill: true, Confirm: true})
	if err != nil {
		t.Fatal("identical shared skill must be written only once", err)
	}
	if len(result.Installed) != 2 {
		t.Fatalf("selected candidates missing from result: %+v", result)
	}
	data, err := os.ReadFile(filepath.Join(home, ".agents", "skills", "agentsync", "SKILL.md"))
	if err != nil || len(data) == 0 {
		t.Fatalf("shared skill missing: %v", err)
	}
}

func TestAgentAntigravityLegacyEvidenceUsesSharedGlobalSkill(t *testing.T) {
	s, home := setupAgents(t)
	legacy := filepath.Join(home, ".gemini", "antigravity")
	if err := os.MkdirAll(legacy, 0700); err != nil {
		t.Fatal(err)
	}
	found := antigravityCandidates(t, s)
	target := filepath.Join(home, ".gemini", "config", "skills", "agentsync")
	if len(found) != 1 || found[0].SkillPath != target {
		t.Fatalf("want skill shared by App, CLI and IDE at %s, got %+v", target, found)
	}
	if _, err := os.Stat(filepath.Join(home, ".gemini", "config")); !os.IsNotExist(err) {
		t.Fatal("discovery created shared configuration")
	}
}
