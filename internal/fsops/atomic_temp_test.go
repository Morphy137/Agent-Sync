package fsops_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"agentsync/internal/fsops"
)

func writeAged(t *testing.T, path string, age time.Duration) {
	t.Helper()
	if err := os.WriteFile(path, []byte("partial"), 0o600); err != nil {
		t.Fatal(err)
	}
	when := time.Now().Add(-age)
	if err := os.Chtimes(path, when, when); err != nil {
		t.Fatal(err)
	}
}

func TestAtomicWriteSurvivesCrashedTemp(t *testing.T) {
	dst := filepath.Join(t.TempDir(), "a.md")
	writeAged(t, dst+fsops.TempFileSuffix, 0)
	if err := fsops.AtomicWrite(dst, []byte("new"), 0o600); err != nil {
		t.Fatalf("a leftover temp blocked the write: %v", err)
	}
	if got, _ := os.ReadFile(dst); string(got) != "new" {
		t.Fatalf("content = %q", got)
	}
}

func TestAtomicWriteRemovesOnlyStaleTemps(t *testing.T) {
	dir := t.TempDir()
	dst := filepath.Join(dir, "a.md")
	const unique = ".0123456789abcdef" + fsops.TempFileSuffix
	stale := []string{dst + fsops.TempFileSuffix, filepath.Join(dir, "other.md"+unique)}
	kept := []string{
		filepath.Join(dir, "fresh.md"+unique),
		filepath.Join(dir, "user.txt"+fsops.TempFileSuffix),
		filepath.Join(dir, "notes.md"),
	}
	for _, p := range stale {
		writeAged(t, p, 2*fsops.StaleTempAge)
	}
	writeAged(t, kept[0], 0)
	writeAged(t, kept[1], 2*fsops.StaleTempAge)
	writeAged(t, kept[2], 2*fsops.StaleTempAge)

	if err := fsops.AtomicWrite(dst, []byte("new"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, p := range stale {
		if _, err := os.Lstat(p); !os.IsNotExist(err) {
			t.Errorf("stale temp kept: %s", p)
		}
	}
	for _, p := range kept {
		if _, err := os.Lstat(p); err != nil {
			t.Errorf("unrelated file removed: %s", p)
		}
	}
}

func TestPreparedTempsAreUniqueAndIgnored(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"a.md", strings.Repeat("é", 110) + ".md"} {
		dst := filepath.Join(dir, name)
		for range 2 {
			w, err := fsops.PrepareAtomicWrite(dst, []byte("x"), 0o600)
			if err != nil {
				t.Fatal(err)
			}
			defer w.Close()
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 4 {
		t.Fatalf("want 4 temps, got %v (%v)", entries, err)
	}
	for _, e := range entries {
		if !fsops.ShouldIgnore(e.Name()) {
			t.Errorf("temp %q is not ignored", e.Name())
		}
	}
}
