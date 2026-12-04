//go:build windows

package fsops_test

import (
	"agentsync/internal/fsops"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestAtomicOperationsRejectJunctionAncestry(t *testing.T) {
	for _, copyFile := range []bool{false, true} {
		t.Run(map[bool]string{false: "write", true: "copy"}[copyFile], func(t *testing.T) {
			dir := t.TempDir()
			outside := t.TempDir()
			link := filepath.Join(dir, "junction")
			if out, err := exec.Command("cmd", "/c", "mklink", "/J", link, outside).CombinedOutput(); err != nil {
				t.Fatalf("junction: %v: %s", err, out)
			}
			t.Cleanup(func() { _ = os.Remove(link) })
			src := filepath.Join(dir, "src")
			if err := os.WriteFile(src, []byte("replacement"), 0600); err != nil {
				t.Fatal(err)
			}
			var err error
			dst := filepath.Join(link, "dst")
			if copyFile {
				err = fsops.AtomicCopy(src, dst)
			} else {
				err = fsops.AtomicWrite(dst, []byte("replacement"), 0600)
			}
			if err == nil {
				t.Error("junction ancestry accepted")
			}
			if _, err := os.Stat(filepath.Join(outside, "dst")); !os.IsNotExist(err) {
				t.Error("write escaped into junction target")
			}
		})
	}
}
