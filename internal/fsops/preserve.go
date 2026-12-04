package fsops

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

const (
	corruptCopyMark   = ".corrupt-"
	corruptTimeLayout = "20060102-150405"
	privateFilePerms  = 0o600
)

// KeepCorruptCopy stores data, the current content of path, next to it under a timestamped name and
// returns that name. Content that was already kept is not stored again.
func KeepCorruptCopy(path string, data []byte) (string, error) {
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		return "", err
	}
	prefix := filepath.Base(path) + corruptCopyMark
	for _, entry := range entries {
		kept := filepath.Join(filepath.Dir(path), entry.Name())
		if len(entry.Name()) <= len(prefix) || entry.Name()[:len(prefix)] != prefix {
			continue
		}
		if existing, err := os.ReadFile(kept); err == nil && bytes.Equal(existing, data) {
			return kept, nil
		}
	}

	base := path + corruptCopyMark + time.Now().Format(corruptTimeLayout)
	target := base
	for n := 2; ; n++ {
		err := writeNewFile(target, data)
		if err == nil {
			return target, nil
		}
		if !errors.Is(err, fs.ErrExist) {
			return "", err
		}
		target = fmt.Sprintf("%s-%d", base, n)
	}
}

func writeNewFile(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, privateFilePerms)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(path)
	}
	return err
}
