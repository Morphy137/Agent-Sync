package fsops

import (
	"crypto/rand"
	"encoding/hex"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
)

const (
	// StaleTempAge is how old a leftover temp must be before it is removed, so a write in progress
	// in another process is never disturbed.
	StaleTempAge = time.Hour

	tempIDBytes = 8
	// maxTempNameStem keeps the temp name within the file name limit of every supported system.
	maxTempNameStem = 200
)

var uniqueTempName = regexp.MustCompile(`\.[0-9a-f]{16}` + regexp.QuoteMeta(TempFileSuffix) + `$`)

// sweptDirs remembers the directories already cleaned by this process: temps left by a crash
// always belong to an earlier one.
var sweptDirs sync.Map

// newTempName returns a fresh "<name>.<id>.agentsync.tmp" name.
func newTempName(name string) (string, error) {
	id := make([]byte, tempIDBytes)
	if _, err := rand.Read(id); err != nil {
		return "", err
	}
	if len(name) > maxTempNameStem {
		name = strings.ToValidUTF8(name[:maxTempNameStem], "")
	}
	return name + "." + hex.EncodeToString(id) + TempFileSuffix, nil
}

// removeStaleTemps deletes temps left in the pinned directory by a crashed write: the fixed name
// that earlier versions used for this file and, once per process and directory, unique names.
// Cleanup is best effort and never fails the write.
func removeStaleTemps(root *os.Root, dir, name string) {
	removeIfStale(root, name+TempFileSuffix)
	if _, done := sweptDirs.LoadOrStore(dir, struct{}{}); done {
		return
	}
	handle, err := root.Open(".")
	if err != nil {
		return
	}
	names, _ := handle.Readdirnames(-1)
	_ = handle.Close()
	for _, candidate := range names {
		if uniqueTempName.MatchString(candidate) {
			removeIfStale(root, candidate)
		}
	}
}

func removeIfStale(root *os.Root, name string) {
	fi, err := root.Lstat(name)
	if err == nil && fi.Mode().IsRegular() && time.Since(fi.ModTime()) > StaleTempAge {
		_ = root.Remove(name)
	}
}
