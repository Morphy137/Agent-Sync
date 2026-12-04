package fsops

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"agentsync/internal/apperr"
)

const (
	TempFileSuffix   = ".agentsync.tmp"
	DefaultDirPerms  = 0o755
	DefaultFilePerms = 0o644
)

var ignoredFileNames = map[string]bool{
	".git":        true,
	".gitkeep":    true,
	".ds_store":   true,
	"thumbs.db":   true,
	"desktop.ini": true,
}

// ShouldIgnore returns true if a file or directory name should be ignored during synchronization.
func ShouldIgnore(name string) bool {
	lower := strings.ToLower(name)
	if ignoredFileNames[lower] {
		return true
	}
	if strings.HasPrefix(lower, ".") {
		return true
	}
	if strings.HasSuffix(lower, TempFileSuffix) {
		return true
	}
	return false
}

// WalkRoot returns the form of dir that filepath.Walk enters even when dir itself is a link. Without
// the trailing separator a linked folder is listed as empty, as if all its files had been deleted.
func WalkRoot(dir string) string {
	if strings.HasSuffix(dir, string(filepath.Separator)) {
		return dir
	}
	return dir + string(filepath.Separator)
}

// WalkManaged walks a folder recursively and returns a map of relPath (normalized to '/') -> absPath.
func WalkManaged(dirPath string) (map[string]string, error) {
	absDir, err := filepath.Abs(dirPath)
	if err != nil {
		return nil, apperr.Wrap(apperr.RootNotFound, err)
	}

	info, err := os.Stat(absDir)
	if err != nil {
		return nil, apperr.Wrap(apperr.RootNotFound, err)
	}
	if !info.IsDir() {
		return nil, apperr.Wrap(apperr.RootNotFound, fmt.Errorf("%s is not a directory", absDir))
	}

	walkRoot := WalkRoot(absDir)
	managed := make(map[string]string)

	err = filepath.Walk(walkRoot, func(path string, fi os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		if path == walkRoot {
			return nil
		}

		name := fi.Name()
		if ShouldIgnore(name) {
			if fi.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		// Handle symlinks safely: verify target is within dirPath
		if fi.Mode()&os.ModeSymlink != 0 {
			resolved, evalErr := filepath.EvalSymlinks(path)
			if evalErr != nil {
				return nil // Skip broken symlink
			}
			absResolved, err := filepath.Abs(resolved)
			if err != nil {
				return nil
			}
			relToDir, err := filepath.Rel(absDir, absResolved)
			if err != nil || strings.HasPrefix(relToDir, "..") {
				// Symlink escapes the folder: ignore for safety
				return nil
			}
			resInfo, err := os.Stat(absResolved)
			if err != nil {
				return nil
			}
			if resInfo.IsDir() {
				// We don't follow directory symlinks to avoid recursion loops
				return nil
			}
		}

		if fi.IsDir() {
			return nil
		}

		rel, err := filepath.Rel(absDir, path)
		if err != nil {
			return err
		}

		// Normalize relative path with forward slashes
		normalizedRel := filepath.ToSlash(rel)
		managed[normalizedRel] = path
		return nil
	})

	if err != nil {
		return nil, apperr.Wrap(apperr.WriteFailed, err)
	}

	return managed, nil
}

// HashFile calculates SHA-256 of the file content in streaming mode.
func HashFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	hasher := sha256.New()
	if _, err := io.Copy(hasher, f); err != nil {
		return "", err
	}

	return hex.EncodeToString(hasher.Sum(nil)), nil
}

// AtomicCopy copies src into a fresh temporary file in a pinned destination directory.
func AtomicCopy(src, dst string) error {
	f, err := os.Open(src)
	if err != nil {
		return apperr.Wrap(apperr.WriteFailed, err)
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return apperr.Wrap(apperr.WriteFailed, err)
	}
	root, err := openResolvedDir(filepath.Dir(dst), true)
	if err != nil {
		return apperr.Wrap(apperr.WriteFailed, err)
	}
	w, err := prepareAtomicWrite(root, dst, f, info.Mode())
	if err != nil {
		root.Close()
		return apperr.Wrap(apperr.WriteFailed, err)
	}
	defer w.Close()
	if err := w.Commit(); err != nil {
		return apperr.Wrap(apperr.WriteFailed, err)
	}
	return nil
}

// AtomicWrite writes data via an exclusively created temp in a pinned parent.
func AtomicWrite(dst string, data []byte, perm os.FileMode) error {
	return commitWrite(PrepareResolvedWrite(dst, data, perm))
}

// AtomicWriteStrict is AtomicWrite that rejects links anywhere in the path.
func AtomicWriteStrict(dst string, data []byte, perm os.FileMode) error {
	return commitWrite(PrepareAtomicWrite(dst, data, perm))
}

func commitWrite(w *PreparedWrite, err error) error {
	if err != nil {
		return apperr.Wrap(apperr.WriteFailed, err)
	}
	defer w.Close()
	if err := w.Commit(); err != nil {
		return apperr.Wrap(apperr.WriteFailed, err)
	}
	return nil
}
