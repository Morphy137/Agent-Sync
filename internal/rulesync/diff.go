package rulesync

import (
	"bytes"
	"os"
	"time"
	"unicode/utf8"

	"agentsync/internal/apperr"
	"agentsync/internal/fsops"
	"agentsync/internal/rules"
)

const (
	// binarySniffBytes is how many leading bytes are scanned for NUL when detecting binary content.
	binarySniffBytes = 8000
	diffLeftLabel    = "source"
	diffRightLabel   = "destination"
)

// isBinary reports a NUL byte in the first binarySniffBytes bytes or invalid UTF-8.
func isBinary(data []byte) bool {
	sniff := data
	if len(sniff) > binarySniffBytes {
		sniff = sniff[:binarySniffBytes]
	}
	return bytes.IndexByte(sniff, 0) >= 0 || !utf8.Valid(data)
}

// readForDiff reads a file for the diff view. Missing files read as empty; files larger
// than MaxDiffBytes are reported as too large.
func readForDiff(p string) (data []byte, tooLarge bool, err error) {
	info, err := os.Stat(p)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, false, nil
		}
		return nil, false, apperr.Wrap(apperr.WriteFailed, err).WithParam("path", p)
	}
	if info.IsDir() {
		return nil, false, apperr.New(apperr.TargetNotFound).WithParam("path", p)
	}
	if info.Size() > MaxDiffBytes {
		return nil, true, nil
	}
	data, err = os.ReadFile(p)
	if err != nil {
		return nil, false, apperr.Wrap(apperr.WriteFailed, err).WithParam("path", p)
	}
	return data, false, nil
}

// Diff returns both sides of one file. For transformed destinations Left is the output a
// use_source resolution would write and Right is the current destination file.
func (e *Engine) Diff(all []rules.Rule, ruleID, destID, relPath string) (Diff, error) {
	out := Diff{LeftLabel: diffLeftLabel, RightLabel: diffRightLabel, Changed: ChangedUnknown}
	de, pair, err := e.locate(all, ruleID, destID, relPath)
	if err != nil {
		return out, err
	}
	if err := e.describeSides(&out, de, pair); err != nil {
		return out, err
	}

	right, rightTooLarge, err := readForDiff(pair.TargetAbs)
	if err != nil {
		return out, err
	}

	var left []byte
	leftTooLarge := false
	if de.isTransform() {
		out.Transform = true
		left, err = e.renderPreview(de, pair, right, rightTooLarge)
		if err != nil {
			return out, err
		}
		leftTooLarge = len(left) > MaxDiffBytes
	} else {
		left, leftTooLarge, err = readForDiff(pair.SourceAbs)
		if err != nil {
			return out, err
		}
	}

	if leftTooLarge || rightTooLarge || isBinary(left) || isBinary(right) {
		out.Binary = true
		return out, nil
	}
	out.Left, out.Right = string(left), string(right)
	return out, nil
}

// describeSides fills names, paths, dates and hashes, and which side changed since the last sync.
func (e *Engine) describeSides(out *Diff, de *destEval, pair rules.Pair) error {
	left, err := DescribeFile(sourceRole(de.rule), de.rule.Source.Subscription, pair.SourceAbs)
	if err != nil {
		return err
	}
	right, err := DescribeFile(RoleThisPC, de.dest.Location, pair.TargetAbs)
	if err != nil {
		return err
	}
	out.LeftSide, out.RightSide = left, right
	out.Changed = e.changedSide(de, pair, left, right)
	return nil
}

func sourceRole(r rules.Rule) string {
	if r.Source.Origin == rules.OriginLocal {
		return RoleThisPC
	}
	return RoleRepository
}

// changedSide compares both sides with the last synced version.
func (e *Engine) changedSide(de *destEval, pair rules.Pair, left, right DiffSide) string {
	if !de.isTransform() {
		base := e.baseline(de.key(), pair.RelPath)
		if base == "" {
			return ChangedUnknown
		}
		return ChangedSide(left.Hash != base, right.Hash != base)
	}
	// Transforms only own part of the target, so their views are compared instead of the files.
	fe := e.evalTransformPair(de, pair)
	targetBase := e.baseline(ManagedKey(de.rule.ID, de.dest.ID), TargetViewRel)
	if fe.Status == StatusUnreadable || fe.baseline == "" || targetBase == "" {
		return ChangedUnknown
	}
	return ChangedSide(fe.sourceHash != fe.baseline, fe.targetHash != targetBase)
}

// ChangedSide maps what changed on each side to a Changed value.
func ChangedSide(left, right bool) string {
	switch {
	case left && right:
		return ChangedBoth
	case left:
		return ChangedLeft
	case right:
		return ChangedRight
	}
	return ChangedNone
}

// DescribeFile builds the DiffSide of a file on disk.
func DescribeFile(role, name, abs string) (DiffSide, error) {
	side := DiffSide{Role: role, Name: name, Path: abs}
	info, err := os.Stat(abs)
	if os.IsNotExist(err) {
		return side, nil
	}
	if err != nil {
		return side, apperr.Wrap(apperr.WriteFailed, err).WithParam("path", abs)
	}
	if info.IsDir() {
		return side, apperr.New(apperr.TargetNotFound).WithParam("path", abs)
	}
	hash, err := fsops.HashFile(abs)
	if err != nil {
		return side, apperr.Wrap(apperr.WriteFailed, err).WithParam("path", abs)
	}
	side.Exists, side.Hash = true, hash
	side.ModTime = info.ModTime().UTC().Format(time.RFC3339)
	return side, nil
}

func (e *Engine) renderPreview(de *destEval, pair rules.Pair, existing []byte, existingTooLarge bool) ([]byte, error) {
	if existingTooLarge {
		data, err := os.ReadFile(pair.TargetAbs)
		if err != nil {
			return nil, apperr.Wrap(apperr.WriteFailed, err)
		}
		existing = data
	}
	src, err := os.ReadFile(pair.SourceAbs)
	if err != nil {
		return nil, apperr.Wrap(apperr.SourceNotFound, err).WithParam("path", pair.SourceAbs)
	}
	prev := e.managedEntries(de.rule.ID, de.dest.ID)
	rendered, _, err := e.render(*de.dest.Transform, src, existing, prev, true)
	return rendered, err
}
