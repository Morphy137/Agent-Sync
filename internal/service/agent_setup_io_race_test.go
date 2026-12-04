package service

import (
	"agentsync/internal/fsops"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

func TestAgentJunctionAppearingAfterValidation(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows junction regression")
	}
	home := t.TempDir()
	dir := filepath.Join(home, "client")
	moved := filepath.Join(home, "original")
	outside := t.TempDir()
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "integration")
	if err := os.WriteFile(path, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(outside, "integration"), []byte("untouched"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := validateAgentAtomicWrite(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(dir, moved); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("cmd", "/c", "mklink", "/J", dir, outside).CombinedOutput(); err != nil {
		t.Fatalf("junction: %v: %s", err, out)
	}
	defer os.Remove(dir)
	if w, err := fsops.PrepareAtomicWrite(path, []byte("replacement"), 0600); err == nil {
		_ = w.Close()
		t.Fatal("junction substituted after validation accepted")
	}
	for p, want := range map[string]string{filepath.Join(moved, "integration"): "original", filepath.Join(outside, "integration"): "untouched"} {
		got, err := os.ReadFile(p)
		if err != nil || string(got) != want {
			t.Errorf("%s changed: %q (%v)", p, got, err)
		}
	}
}

func TestAgentTempHardlinkAppearingAfterValidation(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "integration")
	victim := filepath.Join(dir, "unrelated")
	for p, data := range map[string]string{path: "original", victim: "untouched"} {
		if err := os.WriteFile(p, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := validateAgentAtomicWrite(path); err != nil {
		t.Fatal(err)
	}
	// Deterministically occupy the temp only after the service's precheck passed.
	if err := os.Link(victim, path+fsops.TempFileSuffix); err != nil {
		t.Fatal(err)
	}
	w, err := fsops.PrepareAtomicWrite(path, []byte("replacement"), 0600)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	if err := w.Commit(); err != nil {
		t.Fatal(err)
	}
	for p, want := range map[string]string{path: "replacement", victim: "untouched"} {
		got, err := os.ReadFile(p)
		if err != nil || string(got) != want {
			t.Errorf("%s changed: %q (%v)", p, got, err)
		}
	}
}
