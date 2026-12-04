//go:build windows

package fsops_test

import (
	"agentsync/internal/fsops"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func makeJunction(t *testing.T, link, target string) {
	t.Helper()
	if out, err := exec.Command("cmd", "/c", "mklink", "/J", link, target).CombinedOutput(); err != nil {
		t.Fatalf("junction: %v: %s", err, out)
	}
	t.Cleanup(func() { _ = os.Remove(link) })
}

func TestAtomicOperationsFollowUserJunctions(t *testing.T) {
	for _, copyFile := range []bool{false, true} {
		t.Run(map[bool]string{false: "write", true: "copy"}[copyFile], func(t *testing.T) {
			dir := t.TempDir()
			outside := t.TempDir()
			inner := filepath.Join(dir, "inner")
			makeJunction(t, inner, outside)
			link := filepath.Join(dir, "junction")
			makeJunction(t, link, inner)
			src := filepath.Join(dir, "src")
			if err := os.WriteFile(src, []byte("replacement"), 0600); err != nil {
				t.Fatal(err)
			}
			var err error
			dst := filepath.Join(link, "new", "dst")
			if copyFile {
				err = fsops.AtomicCopy(src, dst)
			} else {
				err = fsops.AtomicWrite(dst, []byte("replacement"), 0600)
			}
			if err != nil {
				t.Fatalf("write behind a junction failed: %v", err)
			}
			got, err := os.ReadFile(filepath.Join(outside, "new", "dst"))
			if err != nil || string(got) != "replacement" {
				t.Errorf("content = %q (%v)", got, err)
			}
		})
	}
}

func TestAtomicWriteRejectsBrokenAndLoopingJunctions(t *testing.T) {
	dir := t.TempDir()
	gone := filepath.Join(dir, "gone")
	broken := filepath.Join(dir, "broken")
	loop := filepath.Join(dir, "loop")
	makeJunction(t, broken, gone)
	makeJunction(t, loop, loop)
	for _, link := range []string{broken, loop} {
		if err := fsops.AtomicWrite(filepath.Join(link, "dst"), []byte("x"), 0600); err == nil {
			t.Errorf("%s accepted", link)
		}
	}
	if _, err := os.Stat(gone); !os.IsNotExist(err) {
		t.Error("the missing junction target was created")
	}
}

func TestPrepareAtomicWriteRejectsJunctionAncestry(t *testing.T) {
	outside := t.TempDir()
	link := filepath.Join(t.TempDir(), "junction")
	makeJunction(t, link, outside)
	if w, err := fsops.PrepareAtomicWrite(filepath.Join(link, "dst"), []byte("x"), 0600); err == nil {
		_ = w.Close()
		t.Error("strict write accepted a junction")
	}
	if err := fsops.AtomicWriteStrict(filepath.Join(link, "dst"), []byte("x"), 0600); err == nil {
		t.Error("strict atomic write accepted a junction")
	}
	if entries, _ := os.ReadDir(outside); len(entries) != 0 {
		t.Error("write escaped into junction target")
	}
}

// Swapping the directory once the write is prepared must not redirect it.
func TestResolvedWriteStaysInPinnedDirectory(t *testing.T) {
	dir := t.TempDir()
	first := t.TempDir()
	second := t.TempDir()
	link := filepath.Join(dir, "junction")
	makeJunction(t, link, first)
	w, err := fsops.PrepareResolvedWrite(filepath.Join(link, "dst"), []byte("x"), 0600)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	if err := os.Remove(link); err != nil {
		t.Fatal(err)
	}
	makeJunction(t, link, second)
	if err := w.Commit(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(first, "dst")); err != nil {
		t.Error("write left its pinned directory")
	}
	if entries, _ := os.ReadDir(second); len(entries) != 0 {
		t.Error("write followed the swapped junction")
	}
}
