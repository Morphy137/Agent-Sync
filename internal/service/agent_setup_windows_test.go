//go:build windows

package service_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"agentsync/internal/service"
)

func makeAgentJunction(t *testing.T, link, target string) {
	t.Helper()
	if output, err := exec.Command("cmd.exe", "/c", "mklink", "/J", link, target).CombinedOutput(); err != nil {
		t.Fatalf("create junction: %v %s", err, output)
	}
}

func TestAgentWindowsDiscoversNativeHermesHomeWithoutEnteringOtherProfiles(t *testing.T) {
	s, home := setupAgents(t)
	t.Setenv("HERMES_HOME", "")
	local := filepath.Join(home, "AppData", "Local")
	t.Setenv("LOCALAPPDATA", local)
	native := filepath.Join(local, "hermes")
	if err := os.MkdirAll(filepath.Join(native, "profiles", "other"), 0700); err != nil {
		t.Fatal(err)
	}
	scan, err := s.ScanAgents()
	if err != nil {
		t.Fatal(err)
	}
	if len(scan.Candidates) != 1 || scan.Candidates[0].Name != "Hermes" || scan.Candidates[0].Path != native {
		t.Fatalf("want native default Hermes home only, got %+v", scan.Candidates)
	}
	if _, err := os.Stat(filepath.Join(native, "skills")); !os.IsNotExist(err) {
		t.Fatal("discovery wrote into Hermes home")
	}
}

func TestAgentWindowsRejectsJunctionDestinations(t *testing.T) {
	for _, at := range []string{"skills", "backup-group", "temp", "config"} {
		t.Run(at, func(t *testing.T) {
			s, home := setupAgents(t)
			outside := t.TempDir()
			dir := filepath.Join(home, ".claude")
			if err := os.Mkdir(dir, 0700); err != nil {
				t.Fatal(err)
			}
			scan, _ := s.ScanAgents()
			c := scan.Candidates[0]
			if at == "skills" {
				makeAgentJunction(t, filepath.Join(dir, "skills"), outside)
			}
			if at == "backup-group" {
				if err := os.MkdirAll(c.SkillPath, 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(c.SkillPath, "SKILL.md"), []byte("previous"), 0600); err != nil {
					t.Fatal(err)
				}
				cfg, _ := s.GetConfig()
				if err := os.MkdirAll(cfg.BackupPath, 0700); err != nil {
					t.Fatal(err)
				}
				makeAgentJunction(t, filepath.Join(cfg.BackupPath, filepath.Base(c.SkillPath)), outside)
			}
			if at == "temp" {
				if err := os.MkdirAll(c.SkillPath, 0700); err != nil {
					t.Fatal(err)
				}
				makeAgentJunction(t, filepath.Join(c.SkillPath, "SKILL.md.agentsync.tmp"), outside)
			}
			if at == "config" {
				makeAgentJunction(t, filepath.Join(home, "agentsync-config"), outside)
			}
			_, err := s.InstallAgentIntegrations(service.AgentSetupRequest{AgentIDs: []string{c.ID}, InstallSkill: true, Confirm: true})
			if err == nil {
				t.Fatal("junction setup accepted")
			}
			entries, _ := os.ReadDir(outside)
			if len(entries) != 0 {
				t.Fatal("junction escaped target")
			}
		})
	}
}
