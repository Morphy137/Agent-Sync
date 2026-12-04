package service_test

import (
	"agentsync/internal/config"
	"agentsync/internal/service"
	"agentsync/internal/state"
	"os"
	"path/filepath"
	"testing"
)

func TestAgentPreflightsAllTargetsBeforeMutation(t *testing.T) {
	for _, blocked := range []string{"second_temp", "backup_group", "config_directory", "readonly_second"} {
		t.Run(blocked, func(t *testing.T) {
			s, home := setupAgents(t)
			if err := os.Mkdir(filepath.Join(home, ".claude"), 0700); err != nil {
				t.Fatal(err)
			}
			for _, name := range []string{"agentsync-cli", "agentsync-cli.exe"} {
				if err := os.WriteFile(filepath.Join(home, name), []byte("fixture"), 0700); err != nil {
					t.Fatal(err)
				}
			}
			t.Setenv("PATH", home)
			cfg := config.DefaultConfig()
			cfg.BackupPath = filepath.Join(home, "backups")
			s = service.NewWithInstances(cfg, state.NewState(), nil, nil)
			scan, err := s.ScanAgents()
			if err != nil {
				t.Fatal(err)
			}
			c := scan.Candidates[0]
			skill := filepath.Join(c.SkillPath, "SKILL.md")
			for p, data := range map[string]string{skill: "old skill", c.MCPPath: `{"unrelated":true}`} {
				if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(p, []byte(data), 0600); err != nil {
					t.Fatal(err)
				}
			}
			blockedPath := c.MCPPath + ".agentsync.tmp"
			if blocked == "backup_group" {
				blockedPath = filepath.Join(cfg.BackupPath, filepath.Base(filepath.Dir(c.MCPPath)))
			}
			if blocked == "readonly_second" {
				if err := os.Chmod(c.MCPPath, 0400); err != nil {
					t.Fatal(err)
				}
				defer os.Chmod(c.MCPPath, 0600)
			} else if blocked == "config_directory" {
				blockedPath = filepath.Join(home, "agentsync-config", config.ConfigFileName)
				if err := os.MkdirAll(blockedPath, 0700); err != nil {
					t.Fatal(err)
				}
			} else {
				if err := os.MkdirAll(filepath.Dir(blockedPath), 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(blockedPath, []byte("blocked"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			res, err := s.InstallAgentIntegrations(service.AgentSetupRequest{AgentIDs: []string{c.ID}, InstallSkill: true, ConnectMCP: true, Confirm: true})
			if err == nil {
				t.Fatal("blocked prerequisite accepted")
			}
			if len(res.Installed) != 0 {
				t.Error("reported completed installation")
			}
			for p, want := range map[string]string{skill: "old skill", c.MCPPath: `{"unrelated":true}`} {
				got, e := os.ReadFile(p)
				if e != nil || string(got) != want {
					t.Errorf("target changed before preflight completed: %s = %q (%v)", p, got, e)
				}
			}
			got, err := s.GetConfig()
			if err != nil {
				t.Fatal(err)
			}
			if got.AgentSetupCompleted {
				t.Error("completion flag set")
			}
		})
	}
}
