package fsops

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// OpenSafeDir pins each directory from the volume root down, rejecting links.
// Comparing the opened handle's identity closes the Lstat/OpenRoot race; later
// I/O is relative to the pinned handle, never the original absolute pathname.
func OpenSafeDir(path string, create bool) (*os.Root, error) {
	if runtime.GOOS == "js" || runtime.GOOS == "plan9" {
		return nil, errors.New("rooted filesystem operations unavailable")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	volume := filepath.VolumeName(abs)
	root, err := os.OpenRoot(volume + string(filepath.Separator))
	if err != nil {
		return nil, err
	}
	rest := strings.TrimPrefix(abs, volume+string(filepath.Separator))
	for _, part := range strings.Split(rest, string(filepath.Separator)) {
		if part == "" || part == "." {
			continue
		}
		fi, err := root.Lstat(part)
		if os.IsNotExist(err) && create {
			err = root.Mkdir(part, DefaultDirPerms)
			if err == nil || os.IsExist(err) {
				fi, err = root.Lstat(part)
			}
		}
		if err != nil {
			root.Close()
			return nil, err
		}
		if !fi.IsDir() || fi.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0 {
			root.Close()
			return nil, fmt.Errorf("unsafe directory component: %s", part)
		}
		next, err := root.OpenRoot(part)
		if err != nil {
			root.Close()
			return nil, err
		}
		opened, err := next.Stat(".")
		root.Close()
		if err != nil || !os.SameFile(fi, opened) {
			next.Close()
			return nil, fmt.Errorf("directory changed while opening: %s", part)
		}
		root = next
	}
	return root, nil
}

// PreparedWrite reserves a fresh temporary file with O_EXCL in a pinned parent.
// Call Close on all paths, including after Commit. It never removes dst on error.
type PreparedWrite struct {
	root      *os.Root
	name      string
	temp      string
	info      os.FileInfo
	committed bool
}

//
// It is the strict variant: a link anywhere in the path is rejected. Agent setup relies on it.
func PrepareAtomicWrite(dst string, data []byte, perm os.FileMode) (*PreparedWrite, error) {
	root, err := OpenSafeDir(filepath.Dir(dst), true)
	if err != nil {
		return nil, err
	}
	return prepareIn(root, dst, data, perm)
}

// PrepareResolvedWrite is PrepareAtomicWrite for folders the user may keep behind links: the links
// are followed once and the real directory is pinned.
func PrepareResolvedWrite(dst string, data []byte, perm os.FileMode) (*PreparedWrite, error) {
	root, err := openResolvedDir(filepath.Dir(dst), true)
	if err != nil {
		return nil, err
	}
	return prepareIn(root, dst, data, perm)
}

func prepareIn(root *os.Root, dst string, data []byte, perm os.FileMode) (*PreparedWrite, error) {
	w, err := prepareAtomicWrite(root, dst, bytes.NewReader(data), perm)
	if err != nil {
		root.Close()
		return nil, err
	}
	return w, nil
}

func prepareAtomicWrite(root *os.Root, dst string, src io.Reader, perm os.FileMode) (*PreparedWrite, error) {
	name := filepath.Base(dst)
	removeStaleTemps(root, filepath.Dir(dst), name)
	temp, err := newTempName(name)
	if err != nil {
		return nil, err
	}
	f, err := root.OpenFile(temp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, perm)
	if err != nil {
		return nil, err
	}
	w := &PreparedWrite{root: root, name: name, temp: temp}
	w.info, err = f.Stat()
	if err == nil {
		_, err = io.Copy(f, src)
	}
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		_ = root.Remove(temp)
		return nil, err
	}
	return w, nil
}

// ReadCurrent reads through the same pinned parent used for the commit.
func (w *PreparedWrite) ReadCurrent() ([]byte, bool, error) {
	fi, err := w.root.Lstat(w.name)
	if os.IsNotExist(err) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	if !fi.Mode().IsRegular() {
		return nil, false, errors.New("integration is not a regular file")
	}
	f, err := w.root.Open(w.name)
	if err != nil {
		return nil, false, err
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil {
		return nil, false, err
	}
	if !os.SameFile(fi, opened) {
		return nil, false, errors.New("integration changed while opening")
	}
	data, err := io.ReadAll(f)
	return data, true, err
}

func (w *PreparedWrite) Commit() error {
	fi, err := w.root.Lstat(w.temp)
	if err != nil {
		return err
	}
	if !os.SameFile(w.info, fi) {
		return errors.New("temporary file changed")
	}
	if err = w.root.Rename(w.temp, w.name); err != nil {
		return err
	}
	w.committed = true
	return nil
}
func (w *PreparedWrite) Close() error {
	if !w.committed {
		if fi, err := w.root.Lstat(w.temp); err == nil && os.SameFile(w.info, fi) {
			_ = w.root.Remove(w.temp)
		}
	}
	return w.root.Close()
}
