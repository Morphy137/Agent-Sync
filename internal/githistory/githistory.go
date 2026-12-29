// Package githistory answers read-only questions about when and where a file was last committed.
package githistory

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	commandTimeout = 10 * time.Second
	rangeSeparator = ".."
)

// LastChange returns the commit date (RFC 3339) of the last commit in rev that touched relPath.
// It is empty when there is no such commit or git cannot answer: the date is only informative.
func LastChange(root, rev, relPath string) string {
	return log(root, "%cI", rev, relPath)
}

// ChangedBetween reports whether a commit reachable from "to" but not from "from" touched relPath.
func ChangedBetween(root, from, to, relPath string) bool {
	return log(root, "%H", from+rangeSeparator+to, relPath) != ""
}

func log(root, format, revision, relPath string) string {
	ctx, cancel := context.WithTimeout(context.Background(), commandTimeout)
	defer cancel()
	pathspec := ":(literal,top)" + strings.TrimPrefix(filepath.ToSlash(relPath), "./")
	cmd := exec.CommandContext(ctx, "git", "log", "-1", "--format="+format, "--end-of-options", revision, "--", pathspec)
	cmd.Dir = root
	cmd.SysProcAttr = hiddenProcess()
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "LC_ALL=C")
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
