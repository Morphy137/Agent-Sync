package service_test

import (
	"os"
	"path/filepath"
	"testing"

	"agentsync/internal/config"
	"agentsync/internal/gitops"
	"agentsync/internal/rulesync"
	"agentsync/internal/service"
)

func TestRepoFileDiffDescribesSides(t *testing.T) {
	if !gitops.IsInstalled() {
		t.Skip("git is not installed")
	}
	base := t.TempDir()
	t.Setenv(config.ConfigEnvVar, filepath.Join(base, "config"))
	remote, root := filepath.Join(base, "remote.git"), filepath.Join(base, "root")
	runGit(t, base, "init", "--bare", "-b", "main", remote)
	runGit(t, base, "clone", remote, root)
	runGit(t, root, "checkout", "-B", "main")
	runGit(t, root, "config", "user.email", "test@example.com")
	runGit(t, root, "config", "user.name", "Test")
	runGit(t, root, "config", "core.autocrlf", "false")
	write := func(name, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("a.md", "one\n")
	runGit(t, root, "add", "-A")
	runGit(t, root, "commit", "-m", "base")
	runGit(t, root, "push", "-u", "origin", "main")
	write("a.md", "server\n")
	runGit(t, root, "commit", "-am", "server edit")
	runGit(t, root, "push")
	runGit(t, root, "reset", "--hard", "HEAD~1")
	write("new.md", "")

	svc := service.New(func(string, any) {})
	if _, err := svc.SetRootPath(root); err != nil {
		t.Fatal(err)
	}

	incoming, err := svc.GetRepoFileDiff("a.md", "incoming")
	if err != nil {
		t.Fatal(err)
	}
	if incoming.LeftSide.Role != rulesync.RoleRepository || incoming.RightSide.Role != rulesync.RoleServer ||
		incoming.Changed != rulesync.ChangedRight || incoming.RightSide.ModTime == "" {
		t.Fatalf("unexpected incoming diff %+v", incoming)
	}

	working, err := svc.GetRepoFileDiff("new.md", "working")
	if err != nil {
		t.Fatal(err)
	}
	if working.LeftSide.Exists || !working.RightSide.Exists || working.RightSide.Role != rulesync.RoleThisPC ||
		working.Changed != rulesync.ChangedRight {
		t.Fatalf("a new empty file must differ from a missing one: %+v", working)
	}

	write("a.md", "local\n")
	conflict, err := svc.GetRepoFileDiff("a.md", "conflict")
	if err != nil {
		t.Fatal(err)
	}
	if conflict.Left != "local\n" || conflict.Right != "server\n" ||
		conflict.LeftSide.Role != rulesync.RoleThisPC || conflict.RightSide.Role != rulesync.RoleRepository ||
		conflict.Changed != rulesync.ChangedBoth || conflict.LeftSide.Hash == "" || conflict.RightSide.Hash == "" {
		t.Fatalf("a conflict compares this PC with the incoming repository version: %+v", conflict)
	}
}
