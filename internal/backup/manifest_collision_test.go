package backup_test

import (
	"os"
	"path/filepath"
	"testing"

	"agentsync/internal/backup"
)

func TestUserManifestFileIsBackedUpAndRestored(t *testing.T) {
	for _, rel := range []string{"manifest.json", "Manifest.JSON", "manifest.json/inner.md"} {
		t.Run(rel, func(t *testing.T) {
			tmp := t.TempDir()
			root := filepath.Join(tmp, "backups")
			dir := filepath.Join(tmp, "target")
			owner := backup.Owner{ID: "rule:r1:d1", Name: "Instructions", Dir: dir}
			user := filepath.Join(dir, filepath.FromSlash(rel))
			other := filepath.Join(dir, "files", "a.md")
			writeTestFile(t, user, "user data")
			writeTestFile(t, other, "other data")
			info, err := backup.CreateSnapshot(filepath.Join(root, "rules", "r1__d1"), owner, []string{rel, "files/a.md"}, backup.ReasonSync, 0)
			if err != nil || info == nil {
				t.Fatalf("CreateSnapshot: %v", err)
			}
			writeTestFile(t, user, "overwritten")
			writeTestFile(t, other, "overwritten")

			entry, err := backup.Open(root, "rules/r1__d1/target/"+info.ID)
			if err != nil || len(entry.Files) != 2 {
				t.Fatalf("Open: %+v %v", entry, err)
			}
			files, err := backup.PrepareRestore(entry, dir, entry.Files)
			if err != nil {
				t.Fatal(err)
			}
			if err := backup.ApplyRestore(files); err != nil {
				t.Fatal(err)
			}
			for path, want := range map[string]string{user: "user data", other: "other data"} {
				if got, _ := os.ReadFile(path); string(got) != want {
					t.Errorf("%s restored as %q", path, got)
				}
			}
		})
	}
}

// Earlier versions overwrote a backed-up manifest.json with the snapshot manifest: the user's
// content is gone, and restoring the snapshot manifest in its place would do more damage.
func TestOldSnapshotNeverRestoresItsOwnManifest(t *testing.T) {
	root := t.TempDir()
	snapshot := filepath.Join(root, "rules", "r1__d1", "target", "010125-010101PM")
	writeTestFile(t, filepath.Join(snapshot, "a.md"), "old")
	writeTestFile(t, filepath.Join(snapshot, backup.ManifestFileName),
		`{"ownerId":"rule:r1:d1","name":"x","targetPath":"C:/x","createdAt":"2025-01-01T00:00:00Z","files":["manifest.json","a.md"]}`)
	entry, err := backup.Open(root, "rules/r1__d1/target/010125-010101PM")
	if err != nil || len(entry.Files) != 1 || entry.Files[0] != "a.md" {
		t.Fatalf("Open: %+v %v", entry, err)
	}
}

func TestUnknownFilesDirIsRejected(t *testing.T) {
	root := t.TempDir()
	snapshot := filepath.Join(root, "rules", "r1__d1", "target", "010125-010101PM")
	writeTestFile(t, filepath.Join(snapshot, backup.ManifestFileName),
		`{"ownerId":"rule:r1:d1","targetPath":"C:/x","createdAt":"2025-01-01T00:00:00Z","files":["a.md"],"filesDir":".."}`)
	writeTestFile(t, filepath.Join(filepath.Dir(snapshot), "a.md"), "outside")
	if entry, err := backup.Open(root, "rules/r1__d1/target/010125-010101PM"); err == nil {
		t.Fatalf("tampered files folder accepted: %+v", entry)
	}
}
