package fsops_test

import (
	"agentsync/internal/fsops"
	"os"
	"path/filepath"
	"testing"
)

func TestAtomicOperationsNeverWriteThroughTempHardlink(t *testing.T) {
	for _, copyFile := range []bool{false, true} {
		t.Run(map[bool]string{false: "write", true: "copy"}[copyFile], func(t *testing.T) {
			dir := t.TempDir()
			victim := filepath.Join(dir, "victim")
			dst := filepath.Join(dir, "dst")
			src := filepath.Join(dir, "src")
			for p, data := range map[string]string{victim: "untouched", dst: "original", src: "replacement"} {
				if err := os.WriteFile(p, []byte(data), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.Link(victim, dst+fsops.TempFileSuffix); err != nil {
				t.Fatal(err)
			}
			var err error
			if copyFile {
				err = fsops.AtomicCopy(src, dst)
			} else {
				err = fsops.AtomicWrite(dst, []byte("replacement"), 0600)
			}
			if err != nil {
				t.Errorf("existing temp hardlink blocked the write: %v", err)
			}
			for p, want := range map[string]string{victim: "untouched", dst: "replacement"} {
				got, e := os.ReadFile(p)
				if e != nil || string(got) != want {
					t.Errorf("%s changed: %q (%v)", p, got, e)
				}
			}
		})
	}
}
