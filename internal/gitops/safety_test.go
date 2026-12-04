package gitops_test

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"agentsync/internal/apperr"
	"agentsync/internal/gitops"
)

// newSafetyRepo creates a repository with m.md and o.md committed.
func newSafetyRepo(t *testing.T) (string, *gitops.GitRunner) {
	t.Helper()
	if !gitops.IsInstalled() {
		t.Skip("git is not installed")
	}
	isolateGitConfig(t, true)
	dir := t.TempDir()
	runGit(t, dir, "init", "-b", "main")
	writeFiles(t, dir, map[string]string{"m.md": "1", "o.md": "1"})
	runGit(t, dir, "add", ".")
	runGit(t, dir, "commit", "-m", "init")
	return dir, gitops.NewRunner(dir)
}

// newClonedPair creates a repository tracking a bare remote and a second clone that pushes to it.
func newClonedPair(t *testing.T) (dir string, runner *gitops.GitRunner, other string) {
	t.Helper()
	dir, runner = newSafetyRepo(t)
	bare := newBareRemote(t)
	runGit(t, dir, "remote", "add", "origin", bare)
	runGit(t, dir, "push", "-u", "origin", "main")
	other = filepath.Join(t.TempDir(), "other")
	runGit(t, "", "clone", bare, other)
	return dir, runner, other
}

func lockIndex(t *testing.T, dir string) {
	t.Helper()
	writeFiles(t, dir, map[string]string{".git/index.lock": ""})
}

func exists(dir, rel string) bool {
	_, err := os.Lstat(filepath.Join(dir, filepath.FromSlash(rel)))
	return err == nil
}

func committedFiles(t *testing.T, dir string) []string {
	t.Helper()
	return strings.Fields(runGit(t, dir, "show", "--name-only", "--no-renames", "--format="))
}

func TestDiscardPathKeepsFilesWhenGitFails(t *testing.T) {
	dir, runner := newSafetyRepo(t)
	writeFiles(t, dir, map[string]string{"m.md": "edited", "new.md": "new"})
	lockIndex(t, dir)
	for _, rel := range []string{"m.md", "new.md"} {
		if _, err := runner.DiscardPath(rel); err == nil {
			t.Errorf("DiscardPath(%s) must report the locked index", rel)
		}
	}
	if readFile(t, dir, "m.md") != "edited" || readFile(t, dir, "new.md") != "new" {
		t.Error("a failed discard must not change files")
	}
}

func TestDiscardPathRestoresFromHead(t *testing.T) {
	dir, runner := newSafetyRepo(t)
	writeFiles(t, dir, map[string]string{"m.md": "staged", "new.md": "new", "untracked.md": "u", "[a].md": "glob", "a.md": "keep"})
	runGit(t, dir, "add", "m.md", "new.md")
	runGit(t, dir, "rm", "-q", "o.md")
	for _, rel := range []string{"m.md", "new.md", "untracked.md", "o.md", "[a].md"} {
		if _, err := runner.DiscardPath(rel); err != nil {
			t.Fatalf("DiscardPath(%s): %v", rel, err)
		}
	}
	if readFile(t, dir, "m.md") != "1" || readFile(t, dir, "o.md") != "1" {
		t.Error("tracked files must be restored from HEAD")
	}
	if exists(dir, "new.md") || exists(dir, "untracked.md") || exists(dir, "[a].md") {
		t.Error("files that are not in HEAD must be removed")
	}
	if status := runGit(t, dir, "status", "--porcelain"); status != "?? a.md" {
		t.Errorf("status = %q", status)
	}
}

func TestDiscardPathInUnbornRepository(t *testing.T) {
	isolateGitConfig(t, true)
	dir := t.TempDir()
	runGit(t, dir, "init", "-b", "main")
	writeFiles(t, dir, map[string]string{"new.md": "new"})
	runGit(t, dir, "add", "new.md")
	if _, err := gitops.NewRunner(dir).DiscardPath("new.md"); err != nil {
		t.Fatal(err)
	}
	if exists(dir, "new.md") || runGit(t, dir, "status", "--porcelain") != "" {
		t.Error("a staged new file must be discarded")
	}
}

func TestDiscardPathRefusesDirectoryInPlaceOfFile(t *testing.T) {
	dir, runner := newSafetyRepo(t)
	if err := os.Remove(filepath.Join(dir, "m.md")); err != nil {
		t.Fatal(err)
	}
	writeFiles(t, dir, map[string]string{"m.md/inner.md": "mine"})
	if _, err := runner.DiscardPath("m.md"); err == nil {
		t.Error("expected an error")
	}
	if !exists(dir, "m.md/inner.md") {
		t.Error("files inside the directory must survive")
	}
}

func TestCommitPathsLeavesOtherStagedContent(t *testing.T) {
	dir, runner := newSafetyRepo(t)
	writeFiles(t, dir, map[string]string{"private.txt": "p", "o.md": "staged"})
	runGit(t, dir, "add", "private.txt", "o.md")
	writeFiles(t, dir, map[string]string{"m.md": "2", "o.md": "worktree"})
	if err := runner.CommitPaths([]string{"m.md"}, "x"); err != nil {
		t.Fatal(err)
	}
	if got := committedFiles(t, dir); !slices.Equal(got, []string{"m.md"}) {
		t.Errorf("committed %v", got)
	}
	if got := runGit(t, dir, "status", "--porcelain"); got != "MM o.md\nA  private.txt" {
		t.Errorf("status = %q", got)
	}
	if got := runGit(t, dir, "show", ":o.md"); got != "staged" {
		t.Errorf("staged o.md = %q", got)
	}
}

func TestCommitPathsHandlesAddsDeletesAndRenames(t *testing.T) {
	dir, runner := newSafetyRepo(t)
	writeFiles(t, dir, map[string]string{"gone.md": "gone", "staged-gone.md": "x", "untrack.md": "y", "tree/a.md": "a"})
	runGit(t, dir, "add", ".")
	runGit(t, dir, "commit", "-m", "more")

	runGit(t, dir, "mv", "m.md", "renamed.md")
	runGit(t, dir, "rm", "-q", "staged-gone.md")
	runGit(t, dir, "rm", "-q", "--cached", "untrack.md")
	if err := os.Remove(filepath.Join(dir, "gone.md")); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(dir, "tree")); err != nil {
		t.Fatal(err)
	}
	// "tree" turns from a folder into a file, and the untracked file is now ignored.
	writeFiles(t, dir, map[string]string{"added.md": "new", "tree": "file", ".gitignore": "untrack.md\n"})

	pending, err := runner.PendingPaths()
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(pending, "m.md") || !slices.Contains(pending, "renamed.md") {
		t.Errorf("a rename must report both paths: %v", pending)
	}
	if err := runner.CommitPaths(append(pending, "missing.md"), "x"); err != nil {
		t.Fatal(err)
	}
	if status := runGit(t, dir, "status", "--porcelain"); status != "" {
		t.Errorf("status = %q", status)
	}
	if got := strings.Fields(runGit(t, dir, "ls-files")); !slices.Equal(got, []string{".gitignore", "added.md", "o.md", "renamed.md", "tree"}) {
		t.Errorf("tracked = %v", got)
	}
	if !exists(dir, "untrack.md") {
		t.Error("untracking must keep the file on disk")
	}
}

func TestCommitPathsInUnbornRepository(t *testing.T) {
	isolateGitConfig(t, true)
	dir := t.TempDir()
	runGit(t, dir, "init", "-b", "main")
	writeFiles(t, dir, map[string]string{"a.md": "a", "staged.md": "s"})
	runGit(t, dir, "add", "staged.md")
	if err := gitops.NewRunner(dir).CommitPaths([]string{"a.md"}, "x"); err != nil {
		t.Fatal(err)
	}
	if got := committedFiles(t, dir); !slices.Equal(got, []string{"a.md"}) {
		t.Errorf("committed %v", got)
	}
}

func TestCommitPathsAcceptsVeryLongPathLists(t *testing.T) {
	const fileCount = 700
	dir, runner := newSafetyRepo(t)
	files := make(map[string]string, fileCount)
	paths := make([]string, 0, fileCount)
	for i := range fileCount {
		// Together the names exceed the 32 KiB Windows command line limit.
		name := fmt.Sprintf("%s-%04d.md", strings.Repeat("n", 60), i)
		files[name] = name
		paths = append(paths, name)
	}
	writeFiles(t, dir, files)
	if err := runner.CommitPaths(paths, "many"); err != nil {
		t.Fatal(err)
	}
	if got := committedFiles(t, dir); len(got) != fileCount {
		t.Errorf("committed %d files", len(got))
	}
}

func TestCommitPathsRefusesUnfinishedMerge(t *testing.T) {
	dir, runner := newSafetyRepo(t)
	runGit(t, dir, "switch", "-q", "-c", "side")
	writeFiles(t, dir, map[string]string{"side.md": "s"})
	runGit(t, dir, "add", ".")
	runGit(t, dir, "commit", "-m", "side")
	runGit(t, dir, "switch", "-q", "main")
	runGit(t, dir, "merge", "--no-ff", "--no-commit", "side")
	head := runGit(t, dir, "rev-parse", "HEAD")
	writeFiles(t, dir, map[string]string{"m.md": "2"})
	if err := runner.CommitPaths([]string{"m.md"}, "x"); !apperr.HasCode(err, apperr.GitRebaseConflict) {
		t.Errorf("err = %v", err)
	}
	if runGit(t, dir, "rev-parse", "HEAD") != head {
		t.Error("nothing must be committed during a merge")
	}
}

func assertNoLeftovers(t *testing.T, dir string) {
	t.Helper()
	if stash := runGit(t, dir, "stash", "list"); stash != "" {
		t.Errorf("stash left behind: %s", stash)
	}
	if list := runGit(t, dir, "worktree", "list"); strings.Contains(list, "\n") {
		t.Errorf("worktree left behind: %s", list)
	}
	if branch := runGit(t, dir, "branch", "--show-current"); branch != "main" {
		t.Errorf("branch = %q", branch)
	}
}

func TestPullRebaseKeepsUnrelatedUncommittedChanges(t *testing.T) {
	dir, runner, other := newClonedPair(t)
	commitAndPush(t, other, map[string]string{"n.md": "n"}, "incoming")
	writeFiles(t, dir, map[string]string{"m.md": "local"})
	runGit(t, dir, "commit", "-am", "local")
	writeFiles(t, dir, map[string]string{"o.md": "staged", "new.md": "new", "u.md": "u"})
	runGit(t, dir, "add", "o.md", "new.md")
	writeFiles(t, dir, map[string]string{"o.md": "unrelated"})

	if err := runner.PullRebase(); err != nil {
		t.Fatal(err)
	}
	if readFile(t, dir, "n.md") != "n" || readFile(t, dir, "m.md") != "local" || readFile(t, dir, "o.md") != "unrelated" {
		t.Error("unexpected content after the pull")
	}
	if got := runGit(t, dir, "status", "--porcelain"); got != "A  new.md\nMM o.md\n?? u.md" {
		t.Errorf("status = %q", got)
	}
	if ahead, behind, _ := runner.AheadBehind(); ahead != 1 || behind != 0 {
		t.Errorf("ahead=%d behind=%d", ahead, behind)
	}
	assertNoLeftovers(t, dir)
}

func TestPullRebaseStopsOnOverlap(t *testing.T) {
	cases := map[string]struct {
		incoming map[string]string
		setup    func(t *testing.T, dir string)
		path     string
	}{
		"modified": {map[string]string{"o.md": "theirs"}, func(t *testing.T, dir string) {
			writeFiles(t, dir, map[string]string{"o.md": "mine"})
		}, "o.md"},
		"staged": {map[string]string{"o.md": "theirs"}, func(t *testing.T, dir string) {
			writeFiles(t, dir, map[string]string{"o.md": "mine"})
			runGit(t, dir, "add", "o.md")
		}, "o.md"},
		"untracked": {map[string]string{"n.md": "theirs"}, func(t *testing.T, dir string) {
			writeFiles(t, dir, map[string]string{"n.md": "mine"})
		}, "n.md"},
		"ignored": {map[string]string{"n.md": "theirs"}, func(t *testing.T, dir string) {
			writeFiles(t, dir, map[string]string{"n.md": "mine", ".git/info/exclude": "n.md\n"})
		}, "n.md"},
		"untracked folder": {map[string]string{"n": "theirs"}, func(t *testing.T, dir string) {
			writeFiles(t, dir, map[string]string{"n/inner.md": "mine"})
		}, "n/inner.md"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			dir, runner, other := newClonedPair(t)
			commitAndPush(t, other, tc.incoming, "incoming")
			writeFiles(t, dir, map[string]string{"m.md": "local"})
			runGit(t, dir, "commit", "-am", "local")
			tc.setup(t, dir)
			head, status := runGit(t, dir, "rev-parse", "HEAD"), runGit(t, dir, "status", "--porcelain")

			if err := runner.PullRebase(); !apperr.HasCode(err, apperr.GitDirtyWorktree) {
				t.Fatalf("err = %v", err)
			}
			if readFile(t, dir, tc.path) != "mine" {
				t.Error("uncommitted content lost")
			}
			if runGit(t, dir, "rev-parse", "HEAD") != head || runGit(t, dir, "status", "--porcelain") != status {
				t.Error("a stopped pull must leave the repository as it was")
			}
			assertNoLeftovers(t, dir)
		})
	}
}

func TestPullRebaseConflictLeavesEverythingUntouched(t *testing.T) {
	dir, runner, other := newClonedPair(t)
	commitAndPush(t, other, map[string]string{"m.md": "theirs"}, "incoming")
	writeFiles(t, dir, map[string]string{"m.md": "local"})
	runGit(t, dir, "commit", "-am", "local")
	head := runGit(t, dir, "rev-parse", "HEAD")
	writeFiles(t, dir, map[string]string{"o.md": "unrelated"})

	if err := runner.PullRebase(); !apperr.HasCode(err, apperr.GitRebaseConflict) {
		t.Fatalf("err = %v", err)
	}
	if runGit(t, dir, "rev-parse", "HEAD") != head || readFile(t, dir, "o.md") != "unrelated" || readFile(t, dir, "m.md") != "local" {
		t.Error("a conflicting pull must leave the repository as it was")
	}
	assertNoLeftovers(t, dir)
}

// The path a file is renamed from counts as incoming, so a local edit to it is an overlap.
func TestIncomingChangedFilesReportsBothSidesOfARename(t *testing.T) {
	_, runner, other := newClonedPair(t)
	runGit(t, other, "mv", "o.md", "moved.md")
	commitAndPush(t, other, nil, "rename")
	if err := runner.Fetch(); err != nil {
		t.Fatal(err)
	}
	incoming, err := runner.IncomingChangedFiles()
	if err != nil || !slices.Contains(incoming, "o.md") || !slices.Contains(incoming, "moved.md") {
		t.Errorf("incoming = %v, %v", incoming, err)
	}
}
