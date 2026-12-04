package fsops

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// maxLinkHops bounds how many links one path may go through, so link loops end.
const maxLinkHops = 40

// resolveLinks replaces every symlink or Windows junction in path with its target. Components that
// do not exist are kept. filepath.EvalSymlinks is not used because it leaves junctions unresolved.
func resolveLinks(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	current, pending := splitVolume(abs)
	for hops := 0; len(pending) > 0; {
		part := pending[0]
		pending = pending[1:]
		next := filepath.Join(current, part)
		fi, err := os.Lstat(next)
		if os.IsNotExist(err) {
			return filepath.Join(append([]string{next}, pending...)...), nil
		}
		if err != nil {
			return "", err
		}
		if fi.Mode()&(os.ModeSymlink|os.ModeIrregular) == 0 {
			current = next
			continue
		}
		if hops++; hops > maxLinkHops {
			return "", fmt.Errorf("too many links: %s", path)
		}
		target, err := linkTarget(current, next)
		if err != nil {
			return "", err
		}
		volume, parts := splitVolume(target)
		current, pending = volume, append(parts, pending...)
	}
	return current, nil
}

// linkTarget returns the absolute target of link, which must be an existing directory: creating
// the missing target of a broken link would write somewhere the user no longer has.
func linkTarget(parent, link string) (string, error) {
	target, err := os.Readlink(link)
	if err != nil {
		return "", err
	}
	switch {
	case filepath.IsAbs(target):
	case strings.HasPrefix(target, string(filepath.Separator)):
		target = filepath.VolumeName(parent) + target
	default:
		target = filepath.Join(parent, target)
	}
	fi, err := os.Stat(target)
	if err != nil {
		return "", err
	}
	if !fi.IsDir() {
		return "", errors.New("link target is not a directory: " + link)
	}
	return filepath.Clean(target), nil
}

// splitVolume splits an absolute path into its volume root and its components.
func splitVolume(abs string) (root string, parts []string) {
	volume := filepath.VolumeName(abs)
	separator := string(filepath.Separator)
	parts = strings.FieldsFunc(strings.TrimPrefix(abs, volume), func(r rune) bool { return r == filepath.Separator })
	return volume + separator, parts
}

// openResolvedDir follows the links the user has in path once and pins the real directory. A link
// placed on the resolved path afterwards is rejected by OpenSafeDir.
func openResolvedDir(path string, create bool) (*os.Root, error) {
	resolved, err := resolveLinks(path)
	if err != nil {
		return nil, err
	}
	return OpenSafeDir(resolved, create)
}
