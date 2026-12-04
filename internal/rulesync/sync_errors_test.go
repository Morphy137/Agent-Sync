package rulesync_test

import (
	"path/filepath"
	"testing"

	"agentsync/internal/rules"
)

func TestSyncContinuesAfterFailedDestination(t *testing.T) {
	e := newEnv(t)
	e.write(filepath.Join(e.repo, "AGENTS.md"), "v1")
	e.write(filepath.Join(e.locA, "blocked"), "a file where a folder is needed")
	all := []rules.Rule{
		repoRule("r1", "AGENTS.md",
			dest("d1", aliasA, "blocked/AGENTS.md", rules.ModeTwoWay),
			dest("d2", aliasB, "AGENTS.md", rules.ModeTwoWay)),
		repoRule("r2", "AGENTS.md", dest("d1", aliasB, "OTHER.md", rules.ModeTwoWay)),
	}
	res, err := e.engine.Sync(all)
	if err != nil {
		t.Fatal(err)
	}
	if res.Written != 2 || e.read(filepath.Join(e.locB, "AGENTS.md")) != "v1" || e.read(filepath.Join(e.locB, "OTHER.md")) != "v1" {
		t.Fatalf("the other destinations were not written: %+v", res)
	}
	if len(res.Errors) != 1 {
		t.Fatalf("errors = %+v", res.Errors)
	}
	got := res.Errors[0]
	if got.RuleID != "r1" || got.RuleName != "rule r1" || got.DestID != "d1" || got.Path == "" || got.Code == "" || got.Message == "" {
		t.Fatalf("error = %+v", got)
	}
}

func TestSyncContinuesAfterFailedCapture(t *testing.T) {
	e := newEnv(t)
	all := make([]rules.Rule, 0, 2)
	for _, id := range []string{"r1", "r2"} {
		e.write(filepath.Join(e.repo, id+".md"), "v1")
		all = append(all, repoRule(id, id+".md", dest("d1", aliasA, id+".md", rules.ModeTwoWay)))
	}
	e.sync(all)
	for _, id := range []string{"r1", "r2"} {
		e.write(filepath.Join(e.locA, id+".md"), "edited")
	}
	// A file where the backup folder of r1 should be makes its capture fail before any change.
	e.write(filepath.Join(e.backups, "rules", "r1___source"), "blocked")
	res, err := e.engine.Sync(all)
	if err != nil {
		t.Fatal(err)
	}
	if res.Captured != 1 || e.read(filepath.Join(e.repo, "r2.md")) != "edited" || e.read(filepath.Join(e.repo, "r1.md")) != "v1" {
		t.Fatalf("result = %+v", res)
	}
	if len(res.Errors) != 1 || res.Errors[0].RuleID != "r1" {
		t.Fatalf("errors = %+v", res.Errors)
	}
}
