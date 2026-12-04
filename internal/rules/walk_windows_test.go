//go:build windows

package rules

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// An empty listing here would look like every source file was deleted and remove the copies.
func TestWalkSourceListsFilesBehindJunctionRoot(t *testing.T) {
	real := t.TempDir()
	if err := os.WriteFile(filepath.Join(real, "a.md"), []byte("a"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "junction")
	if out, err := exec.Command("cmd", "/c", "mklink", "/J", link, real).CombinedOutput(); err != nil {
		t.Fatalf("junction: %v: %s", err, out)
	}
	t.Cleanup(func() { _ = os.Remove(link) })
	files, err := WalkSource(link)
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(link, "a.md"); files["a.md"] != want || len(files) != 1 {
		t.Fatalf("files = %v", files)
	}
}
