package service

import (
	"agentsync/internal/apperr"
	"agentsync/internal/backup"
	"agentsync/internal/config"
	"agentsync/internal/state"
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestAgentWritePreservesConcurrentNativeEdits(t *testing.T) {
	home := t.TempDir()
	t.Setenv(config.ConfigEnvVar, filepath.Join(home, "config"))
	cfg := config.DefaultConfig()
	cfg.BackupPath = filepath.Join(home, "backups")
	s := NewWithInstances(cfg, state.NewState(), nil, nil)
	path := filepath.Join(home, "client", "mcp.json")
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	c := AgentCandidate{ID: "client", Name: "client", MCPPath: path}
	// The proposed output was merged before the native client added unrelated data.
	stale := []byte(`{"mcpServers":{"agentsync":{"command":"agentsync-cli","args":["mcp"]}},"theme":"old"}`)
	current := []byte(`{"mcpServers":{"other":{"command":"native"}},"theme":"native edit"}`)
	if err := os.WriteFile(path, current, 0600); err != nil {
		t.Fatal(err)
	}
	err := s.writeAgentFile(c, path, stale)
	actual, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	if err != nil {
		if !bytes.Equal(actual, current) {
			t.Fatalf("rejected write changed native bytes: %s", actual)
		}
	} else if !bytes.Contains(actual, []byte("native edit")) || !bytes.Contains(actual, []byte(`"other"`)) {
		t.Fatalf("stale MCP output overwrote native edits: %s", actual)
	}
}

func TestAgentCommitRejectsConcurrentEdits(t *testing.T) {
	for _, kind := range []string{"existing", "absent", "noop"} {
		t.Run(kind, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "SKILL.md")
			old := []byte("old")
			if kind != "absent" {
				if err := os.WriteFile(path, old, 0600); err != nil {
					t.Fatal(err)
				}
			}
			desired := []byte("new")
			if kind == "noop" {
				desired = old
			}
			p, err := prepareAgentFile(AgentCandidate{}, path, desired)
			if err != nil {
				t.Fatal(err)
			}
			defer closeAgentPlans([]*agentFilePlan{p})
			native := []byte("concurrent unrelated edit")
			if err := os.WriteFile(path, native, 0600); err != nil {
				t.Fatal(err)
			}
			paths, err := commitAgentPlans([]*agentFilePlan{p})
			var app *apperr.Error
			if !errors.As(err, &app) || app.Params["reason"] != "concurrent_change" {
				t.Errorf("want concurrent_change, got %v", err)
			}
			if len(paths) != 0 {
				t.Error("committed stale plan")
			}
			actual, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(actual, native) {
				t.Fatalf("native edit lost: %q (%v)", actual, err)
			}
		})
	}
}

func TestAgentLateFailureReportsExactCommittedPaths(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows readonly replacement semantics")
	}
	dir := t.TempDir()
	paths := []string{filepath.Join(dir, "first"), filepath.Join(dir, "second")}
	plans := []*agentFilePlan{}
	defer func() { closeAgentPlans(plans) }()
	for _, path := range paths {
		if err := os.WriteFile(path, []byte("old"), 0600); err != nil {
			t.Fatal(err)
		}
		p, err := prepareAgentFile(AgentCandidate{}, path, []byte("new"))
		if err != nil {
			t.Fatal(err)
		}
		plans = append(plans, p)
	}
	// The native file becomes readonly after staging. Reads still succeed, but
	// Windows refuses replacing it, after the first rename has succeeded.
	if err := os.Chmod(paths[1], 0400); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(paths[1], 0600)
	committed, err := commitAgentPlans(plans)
	var app *apperr.Error
	if !errors.As(err, &app) || app.Params["reason"] != "partial_installation" || app.Params["paths"] != paths[0] {
		t.Fatalf("missing exact committed path: %v", err)
	}
	if len(committed) != 1 || committed[0] != paths[0] {
		t.Fatalf("wrong committed paths: %v", committed)
	}
	for path, want := range map[string]string{paths[0]: "new", paths[1]: "old"} {
		actual, err := os.ReadFile(path)
		if err != nil || string(actual) != want {
			t.Fatalf("unexpected file: %q (%v)", actual, err)
		}
	}
}

func TestAgentBackupsKeepRetention(t *testing.T) {
	home := t.TempDir()
	t.Setenv(config.ConfigEnvVar, filepath.Join(home, "config"))
	cfg := config.DefaultConfig()
	cfg.BackupPath = filepath.Join(home, "backups")
	cfg.BackupRetention = 1
	s := NewWithInstances(cfg, state.NewState(), nil, nil)
	path := filepath.Join(home, "client", "SKILL.md")
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, data := range []string{"first", "second"} {
		if err := s.writeAgentFile(AgentCandidate{}, path, []byte(data)); err != nil {
			t.Fatal(err)
		}
	}
	snapshots, err := backup.ListSnapshots(cfg.BackupPath, backup.Owner{Dir: filepath.Dir(path)})
	if err != nil || len(snapshots) != 1 {
		t.Fatalf("retention not preserved: %d snapshots (%v)", len(snapshots), err)
	}
}
