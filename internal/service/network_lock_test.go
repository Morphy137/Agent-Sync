package service_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"agentsync/internal/apperr"
	"agentsync/internal/gitops"
	"agentsync/internal/subscriptions"
)

// assertServiceFree fails when a plain read has to wait for the service lock.
func assertServiceFree(t *testing.T, f gitRootFixture) {
	t.Helper()
	finished := make(chan error, 1)
	go func() {
		_, err := f.svc.GetConfig()
		finished <- err
	}()
	select {
	case err := <-finished:
		if err != nil {
			t.Error(err)
		}
	case <-time.After(readDeadline):
		t.Error("the service is blocked while git waits for the network")
	}
}

func awaitError(t *testing.T, done <-chan error) error {
	t.Helper()
	select {
	case err := <-done:
		return err
	case <-time.After(checkDeadline):
		t.Fatal("the operation did not finish")
		return nil
	}
}

func TestNetworkReadsDoNotHoldTheServiceLock(t *testing.T) {
	if !gitops.IsInstalled() {
		t.Skip("git is not installed")
	}
	f := newGitRootFixture(t, "")
	bare, _ := publishedRepo(t, map[string]string{"skills/a.md": "a"})
	sub, err := f.svc.AddSubscription(fileURL(bare), "")
	if err != nil {
		t.Fatal(err)
	}
	status, err := f.svc.GetStatus()
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name string
		repo string
		call func() error
	}{
		{"PlanSync", f.root, func() error { _, err := f.svc.PlanSync(); return err }},
		{"ExecuteSync", f.root, func() error { _, err := f.svc.ExecuteSync(status.Fingerprint, nil); return err }},
		{"CheckSubscription", subscriptions.Root(sub.ID), func() error { _, err := f.svc.CheckSubscription(sub.ID); return err }},
		{"UpdateSubscription", subscriptions.Root(sub.ID), func() error { _, err := f.svc.UpdateSubscription(sub.ID); return err }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gate := newFetchGate(t, tc.repo)
			done := make(chan error, 1)
			go func() { done <- tc.call() }()
			gate.waitStarted(t)
			assertServiceFree(t, f)
			gate.open()
			if err := awaitError(t, done); err != nil {
				t.Error(err)
			}
		})
	}
}

// What the user changes while the fetch is running makes the confirmed plan stale.
func TestExecuteSyncRevalidatesThePlanAfterFetching(t *testing.T) {
	if !gitops.IsInstalled() {
		t.Skip("git is not installed")
	}
	f := newGitRootFixture(t, "")
	plan, err := f.svc.PlanSync()
	if err != nil {
		t.Fatal(err)
	}
	gate := newFetchGate(t, f.root)
	done := make(chan error, 1)
	go func() {
		_, err := f.svc.ExecuteSync(plan.Fingerprint, nil)
		done <- err
	}()
	gate.waitStarted(t)
	writeFile(t, filepath.Join(f.root, ".gitignore"), "*.log\n")
	gate.open()
	if err := awaitError(t, done); !apperr.HasCode(err, apperr.PlanChanged) {
		t.Errorf("err = %v", err)
	}
	if status := runGit(t, f.root, "status", "--porcelain"); status != "?? .gitignore" {
		t.Errorf("nothing must be committed: %q", status)
	}
}

func TestExecuteSyncStopsWhenTheRootChangesDuringTheFetch(t *testing.T) {
	if !gitops.IsInstalled() {
		t.Skip("git is not installed")
	}
	f := newGitRootFixture(t, "")
	gate := newFetchGate(t, f.root)
	done := make(chan error, 1)
	go func() {
		_, err := f.svc.ExecuteSync("", nil)
		done <- err
	}()
	gate.waitStarted(t)
	if _, err := f.svc.SetRootPath(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	gate.open()
	if err := awaitError(t, done); !apperr.HasCode(err, apperr.PlanChanged) {
		t.Errorf("err = %v", err)
	}
}

func TestDiscardRepoFileDiscardsStagedChangesAndKeepsFilesOnFailure(t *testing.T) {
	if !gitops.IsInstalled() {
		t.Skip("git is not installed")
	}
	f := newGitRootFixture(t, "*.log\n")
	writeFile(t, filepath.Join(f.root, ".gitignore"), "staged\n")
	writeFile(t, filepath.Join(f.root, "new.md"), "new")
	runGit(t, f.root, "add", "-A")

	lock := filepath.Join(f.root, ".git", "index.lock")
	writeFile(t, lock, "")
	for _, rel := range []string{".gitignore", "new.md"} {
		if err := f.svc.DiscardRepoFile(rel); err == nil {
			t.Errorf("discarding %s must fail while git is locked", rel)
		}
		if _, err := os.Stat(filepath.Join(f.root, rel)); err != nil {
			t.Errorf("%s was deleted: %v", rel, err)
		}
	}
	if err := os.Remove(lock); err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{".gitignore", "new.md"} {
		if err := f.svc.DiscardRepoFile(rel); err != nil {
			t.Fatal(err)
		}
	}
	if status := strings.TrimSpace(runGit(t, f.root, "status", "--porcelain")); status != "" {
		t.Errorf("status = %q", status)
	}
}
