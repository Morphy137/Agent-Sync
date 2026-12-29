package service_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"agentsync/internal/apperr"
	"agentsync/internal/rules"
	"agentsync/internal/rulesync"
	"agentsync/internal/service"
	"agentsync/internal/state"
)

func TestAgentSetupFolderOwnershipIsFileScoped(t *testing.T) {
	for _, scenario := range []string{"disjoint", "include", "exclude", "ignore", "disabled-disjoint", "owned", "disabled-owned", "orphan", "ignored-orphan", "excluded-present-baseline"} {
		t.Run(scenario, func(t *testing.T) {
			s, home := setupAgents(t)
			if err := os.Mkdir(filepath.Join(home, ".claude"), 0700); err != nil {
				t.Fatal(err)
			}
			scan, err := s.ScanAgents()
			if err != nil {
				t.Fatal(err)
			}
			c := scan.Candidates[0]
			source := filepath.Join(home, "other-skills")
			write := func(rel string) {
				p := filepath.Join(source, filepath.FromSlash(rel))
				if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(p, []byte("other skill"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			write("other/SKILL.md")
			owned := "agentsync/SKILL.md"
			r := rules.Rule{ID: "other", Name: "Other skills", Enabled: true, Kind: rules.KindFolder, Source: rules.Source{Origin: rules.OriginLocal, Path: source}, Destinations: []rules.Destination{{ID: "dest", Location: "home", Path: ".claude/skills", Mode: rules.ModeOneWay, Enabled: true}}}
			if scenario != "disjoint" && scenario != "disabled-disjoint" && scenario != "orphan" && scenario != "ignored-orphan" {
				write(owned)
			}
			switch scenario {
			case "include":
				r.Source.Include = []string{"other/SKILL.md"}
			case "exclude", "excluded-present-baseline":
				r.Exclude = []string{"agentsync"}
			case "ignore", "ignored-orphan":
				r.Destinations[0].Ignore = []string{"agentsync"}
			case "disabled-disjoint", "disabled-owned":
				r.Enabled = false
			}
			st := state.NewState()
			if scenario == "orphan" || scenario == "ignored-orphan" || scenario == "excluded-present-baseline" {
				target := filepath.Join(c.SkillPath, "SKILL.md")
				if err := os.MkdirAll(filepath.Dir(target), 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(target, []byte("old owned skill"), 0600); err != nil {
					t.Fatal(err)
				}
				st.SetBaseline(rulesync.BaselineKey(r.ID, "dest"), owned, "old-hash")
			}
			cfg, _ := s.GetConfig()
			cfg.BackupPath = filepath.Join(home, "backups")
			s = service.NewWithInstances(cfg, st, nil, nil)
			if err := rules.SaveLocalRules(&rules.File{Version: 1, Rules: []rules.Rule{r}}); err != nil {
				t.Fatal(err)
			}
			target := filepath.Join(c.SkillPath, "SKILL.md")
			before, beforeErr := os.ReadFile(target)
			_, err = s.InstallAgentIntegrations(service.AgentSetupRequest{AgentIDs: []string{c.ID}, InstallSkill: true, Confirm: true})
			conflict := scenario == "owned" || scenario == "disabled-owned" || scenario == "orphan" || scenario == "excluded-present-baseline"
			if conflict {
				var app *apperr.Error
				if !errors.As(err, &app) || app.Params["reason"] != "rule_conflict" {
					t.Fatalf("actual owner must block before writes: %v", err)
				}
				after, afterErr := os.ReadFile(target)
				if !bytes.Equal(before, after) || os.IsNotExist(beforeErr) != os.IsNotExist(afterErr) {
					t.Fatal("conflict changed native skill")
				}
				cfg, _ := s.GetConfig()
				if cfg.AgentSetupCompleted {
					t.Fatal("ownership conflict completed setup")
				}
			}
			if !conflict && err != nil {
				t.Fatalf("disjoint or unowned file blocked setup: %v", err)
			}
		})
	}
}
