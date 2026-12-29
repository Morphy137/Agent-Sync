package service

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"agentsync/internal/apperr"
)

func TestAgentSourceSnapshotNeverWritesStaleSelectedBytes(t *testing.T) {
	for _, when := range []string{"before-staging", "after-staging", "concurrent-creation", "unchanged"} {
		t.Run(when, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "source.json")
			selected := []byte("selected source bytes")
			exists := when != "concurrent-creation"
			if exists {
				if err := os.WriteFile(path, selected, 0600); err != nil {
					t.Fatal(err)
				}
			}
			edited := []byte("concurrent user's source edit")
			writeEdit := func() {
				t.Helper()
				if err := os.WriteFile(path, edited, 0600); err != nil {
					t.Fatal(err)
				}
			}
			// selected/exists are the exact initial read consumed by registry.add or
			// existing. Reproduce a mutation between that read and safe staging.
			if when == "before-staging" || when == "concurrent-creation" {
				writeEdit()
			}
			p, err := prepareAgentSource(path, selected, exists)
			if p != nil {
				defer closeAgentPlans([]*agentFilePlan{p})
			}
			if when == "after-staging" {
				if err != nil {
					t.Fatal(err)
				}
				writeEdit()
			}
			if err == nil {
				_, err = commitAgentPlans([]*agentFilePlan{p})
			}
			actual, readErr := os.ReadFile(path)
			if readErr != nil {
				t.Fatal(readErr)
			}
			if when == "unchanged" {
				if err != nil || !p.noop || !bytes.Equal(actual, selected) {
					t.Fatalf("existing source must be a guarded no-op: %+v %v", p, err)
				}
				return
			}
			var app *apperr.Error
			if !errors.As(err, &app) || app.Params["reason"] != "concurrent_change" {
				t.Errorf("stale source snapshot accepted: %v", err)
			}
			if !bytes.Equal(actual, edited) {
				t.Fatalf("source edit overwritten: %q", actual)
			}
		})
	}
}
