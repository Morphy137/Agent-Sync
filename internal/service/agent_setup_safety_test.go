package service_test

import (
	"os"
	"path/filepath"
	"testing"

	"agentsync/internal/service"
)

func TestAgentRejectsPreexistingAtomicTempFiles(t *testing.T) {
	for _, target := range []string{"skill", "config"} {
		t.Run(target, func(t *testing.T) {
			s, home := setupAgents(t)
			if err := os.Mkdir(filepath.Join(home, ".claude"), 0700); err != nil {
				t.Fatal(err)
			}
			scan, _ := s.ScanAgents()
			c := scan.Candidates[0]
			path := filepath.Join(c.SkillPath, "SKILL.md.agentsync.tmp")
			if target == "config" {
				path = filepath.Join(home, "agentsync-config/config.json.agentsync.tmp")
			}
			if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
				t.Fatal(err)
			}
			victim := filepath.Join(home, "unrelated.txt")
			if err := os.WriteFile(victim, []byte("untouched"), 0600); err != nil {
				t.Fatal(err)
			}
			if err := os.Link(victim, path); err != nil {
				t.Fatal(err)
			}
			_, err := s.InstallAgentIntegrations(service.AgentSetupRequest{AgentIDs: []string{c.ID}, InstallSkill: true, Confirm: true})
			if err == nil {
				t.Fatal("preexisting atomic temp accepted")
			}
			actual, _ := os.ReadFile(victim)
			if string(actual) != "untouched" {
				t.Fatal("overwrote unrelated hardlinked file")
			}
		})
	}
}

func TestAgentSelectedOnlyAndStaleIDs(t *testing.T) {
	s, home := setupAgents(t)
	for _, name := range []string{".claude", ".gemini"} {
		if err := os.Mkdir(filepath.Join(home, name), 0700); err != nil {
			t.Fatal(err)
		}
	}
	scan, _ := s.ScanAgents()
	c := scan.Candidates[0]
	other := scan.Candidates[1]
	if _, err := s.InstallAgentIntegrations(service.AgentSetupRequest{AgentIDs: []string{c.ID, "unknown"}, InstallSkill: true, Confirm: true}); err == nil {
		t.Fatal("unknown id accepted")
	}
	if _, err := os.Stat(c.SkillPath); !os.IsNotExist(err) {
		t.Fatal("partial write for invalid selection")
	}
	if _, err := s.InstallAgentIntegrations(service.AgentSetupRequest{AgentIDs: []string{c.ID, c.ID}, InstallSkill: true, Confirm: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(other.SkillPath); !os.IsNotExist(err) {
		t.Fatal("unselected client modified")
	}
	if err := os.RemoveAll(c.Path); err != nil {
		t.Fatal(err)
	}
	if _, err := s.InstallAgentIntegrations(service.AgentSetupRequest{AgentIDs: []string{c.ID}, InstallSkill: true, Confirm: true}); err == nil {
		t.Fatal("stale id accepted")
	}
}

func TestAgentRejectsUnsafeWindowsAliasPaths(t *testing.T) {
	for _, component := range []string{"NUL", "bad:stream", "trailing.", "trailing "} {
		t.Run(component, func(t *testing.T) {
			s, home := setupAgents(t)
			// These names cannot be created on Windows. On all OSes a malicious MCP
			// placement must fail validation before any file is created.
			if err := os.Mkdir(filepath.Join(home, ".claude"), 0700); err != nil {
				t.Fatal(err)
			}
			cfgDir := filepath.Join(home, "agentsync-config")
			if err := os.Mkdir(cfgDir, 0700); err != nil {
				t.Fatal(err)
			}
			content := `{"version":1,"profiles":[{"id":"claude-code","label":"Claude Code","detect":{"folderNames":[".claude"]},"placements":{"skill":{"path":"` + component + `/agentsync"}}}]}`
			if err := os.WriteFile(filepath.Join(cfgDir, "recognizers.json"), []byte(content), 0600); err != nil {
				t.Fatal(err)
			}
			scan, err := s.ScanAgents()
			if err != nil {
				return
			} // recognizer validation is also a safe rejection
			_, err = s.InstallAgentIntegrations(service.AgentSetupRequest{AgentIDs: []string{scan.Candidates[0].ID}, InstallSkill: true, Confirm: true})
			if err == nil {
				t.Fatal("unsafe path accepted")
			}
		})
	}
}

func TestAgentMCPDoesNotReplaceConflictingOrInvalidConfig(t *testing.T) {
	for _, original := range []string{`{"mcpServers":{"agentsync":{"command":"unrelated"}}}`, `{"mcpServers":`, `{"mcpServers":false}`} {
		t.Run(original, func(t *testing.T) {
			s, home := setupAgents(t)
			if err := os.Mkdir(filepath.Join(home, ".claude"), 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(home, "agentsync-cli.exe"), []byte("fixture"), 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(home, "agentsync-cli"), []byte("fixture"), 0700); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", home)
			scan, _ := s.ScanAgents()
			c := scan.Candidates[0]
			if err := os.WriteFile(c.MCPPath, []byte(original), 0600); err != nil {
				t.Fatal(err)
			}
			if _, err := s.InstallAgentIntegrations(service.AgentSetupRequest{AgentIDs: []string{c.ID}, InstallSkill: true, ConnectMCP: true, Confirm: true}); err == nil {
				t.Fatal("unsafe merge succeeded")
			}
			actual, _ := os.ReadFile(c.MCPPath)
			if string(actual) != original {
				t.Fatal("original changed")
			}
			if _, err := os.Stat(c.SkillPath); !os.IsNotExist(err) {
				t.Fatal("partial write on merge error")
			}
		})
	}
}

func TestAgentMCPBootstrapsAbsentNativeConfig(t *testing.T) {
	s, home := setupAgents(t)
	if err := os.Mkdir(filepath.Join(home, ".claude"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "agentsync-cli.exe"), []byte("fixture"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "agentsync-cli"), []byte("fixture"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", home)
	scan, _ := s.ScanAgents()
	c := scan.Candidates[0]
	if _, err := s.InstallAgentIntegrations(service.AgentSetupRequest{AgentIDs: []string{c.ID}, ConnectMCP: true, Confirm: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(c.MCPPath); err != nil {
		t.Fatal(err)
	}
}
