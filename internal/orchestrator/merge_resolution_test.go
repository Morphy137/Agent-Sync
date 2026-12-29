package orchestrator_test

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"

	"agentsync/internal/apperr"
	"agentsync/internal/orchestrator"
)

func sha(content string) *string {
	sum := sha256.Sum256([]byte(content))
	hash := hex.EncodeToString(sum[:])
	return &hash
}

// merge keeps a text combined from both versions, on this PC and for the other computers.
func TestMergeResolutionWritesTheCombinedText(t *testing.T) {
	a, b := setupTwoClonesWithBareRemote(t)
	const remote = "# Title\nfrom B\n"
	const local = "# Title\nfrom A\n"
	const combined = "# Title\nfrom A\nfrom B\n"
	pushRemoteEdit(t, b, remote)
	a.write(t, managedFile, local)

	plan, err := a.orch.PlanSync(a.cfg, a.st)
	if err != nil {
		t.Fatal(err)
	}
	resolutions := []orchestrator.ConflictResolution{{
		Path: managedFile, Resolution: orchestrator.ResolutionMerge, Content: combined,
		ExpectedLocalHash: sha(local), ExpectedRepoHash: sha(remote),
	}}
	res, err := a.orch.ExecuteSync(a.cfg, a.st, plan.Fingerprint, resolutions)
	if err != nil {
		t.Fatalf("ExecuteSync with merge failed: %v", err)
	}
	if len(res.BackupSessions) != 1 {
		t.Errorf("expected the local version to be backed up once, got %v", res.BackupSessions)
	}
	if got := a.read(t, managedFile); got != combined {
		t.Errorf("expected the merged text on PC-A, got %q", got)
	}
	b.sync(t)
	if got := strings.ReplaceAll(b.read(t, managedFile), "\r\n", "\n"); got != combined {
		t.Errorf("expected PC-B to receive the merged text, got %q", got)
	}
}

// A decision made on versions that changed since is refused before anything is written.
func TestConflictDecisionOnStaleVersionsIsRefused(t *testing.T) {
	a, b := setupTwoClonesWithBareRemote(t)
	const remote = "# from B\n"
	pushRemoteEdit(t, b, remote)
	a.write(t, managedFile, "# from A\n")

	plan, err := a.orch.PlanSync(a.cfg, a.st)
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string]orchestrator.ConflictResolution{
		"local changed": {
			Path: managedFile, Resolution: orchestrator.ResolutionMerge, Content: "x\n",
			ExpectedLocalHash: sha("# older local text\n"), ExpectedRepoHash: sha(remote),
		},
		"incoming changed": {
			Path: managedFile, Resolution: orchestrator.ResolutionKeepRepo,
			ExpectedLocalHash: sha("# from A\n"), ExpectedRepoHash: sha("# older remote\n"),
		},
	}
	for name, resolution := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := a.orch.ExecuteSync(a.cfg, a.st, plan.Fingerprint, []orchestrator.ConflictResolution{resolution})
			if !apperr.HasCode(err, apperr.FileChanged) {
				t.Fatalf("expected %s, got %v", apperr.FileChanged, err)
			}
			if got := a.read(t, managedFile); got != "# from A\n" {
				t.Errorf("a refused sync must not touch the local edit, got %q", got)
			}
		})
	}
}
