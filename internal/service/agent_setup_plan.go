package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"agentsync/internal/backup"
	"agentsync/internal/config"
	"agentsync/internal/fsops"
	"agentsync/internal/state"
	"agentsync/internal/transform"
)

type agentFilePlan struct {
	candidate AgentCandidate
	path      string
	data      []byte
	expected  []byte
	exists    bool
	noop      bool
	file      *fsops.PreparedWrite
}

func readAgentFile(path string) ([]byte, bool, error) {
	root, err := fsops.OpenSafeDir(filepath.Dir(path), true)
	if err != nil {
		return nil, false, agentSetupError("unsafe_path")
	}
	defer root.Close()
	fi, err := root.Lstat(filepath.Base(path))
	if os.IsNotExist(err) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, agentSetupError("integration_unreadable")
	}
	if !fi.Mode().IsRegular() || fi.Mode().Perm()&0222 == 0 {
		return nil, false, agentSetupError("unsafe_path")
	}
	f, err := root.Open(filepath.Base(path))
	if err != nil {
		return nil, false, agentSetupError("integration_unreadable")
	}
	defer f.Close()
	actual, err := f.Stat()
	if err != nil || !os.SameFile(fi, actual) {
		return nil, false, agentSetupError("concurrent_change")
	}
	data, err := io.ReadAll(f)
	if err != nil {
		return nil, false, agentSetupError("integration_unreadable")
	}
	return data, true, nil
}

type agentManagedSnapshot struct {
	entries  []string
	viewHash string
}

func prepareAgentFile(c AgentCandidate, path string, data []byte, managed ...*agentManagedSnapshot) (*agentFilePlan, error) {
	if err := validateAgentAtomicWrite(path); err != nil {
		return nil, err
	}
	old, exists, err := readAgentFile(path)
	if err != nil {
		return nil, err
	}
	if path == c.MCPPath {
		spec := agentMCPSpec(c)
		entry, err := transform.TargetView(spec, data, []string{"agentsync"})
		if err != nil {
			return nil, agentSetupError("config_invalid")
		}
		current, err := transform.TargetView(spec, old, []string{"agentsync"})
		if err != nil {
			return nil, agentSetupError("concurrent_change")
		}
		if bytes.Equal(entry, current) {
			data = old
		} else {
			var previous []string
			if len(managed) > 0 && managed[0] != nil {
				if agentHash(current) != managed[0].viewHash {
					return nil, agentSetupError("concurrent_change")
				}
				previous = managed[0].entries
			}
			source, err := json.Marshal(map[string]json.RawMessage{spec.Key: entry})
			if err != nil {
				return nil, agentSetupError("config_invalid")
			}
			merged, err := transform.Render(spec, source, old, previous)
			if err != nil {
				return nil, agentSetupError("concurrent_change")
			}
			data = merged.Output
		}
	}
	p := &agentFilePlan{candidate: c, path: path, data: data, expected: old, exists: exists}
	p.noop = exists && bytes.Equal(old, data)
	p.file, err = fsops.PrepareAtomicWrite(path, data, 0600)
	if err != nil {
		return nil, agentSetupError("integration_unreadable")
	}
	return p, nil
}

// Existing canonical sources are snapshots, not write proposals. The bytes
// selected for rendering must still be current at staging and at commit.
func prepareAgentSource(path string, selected []byte, exists bool) (*agentFilePlan, error) {
	p, err := prepareAgentFile(AgentCandidate{}, path, selected)
	if err != nil {
		return nil, err
	}
	if p.exists != exists || (exists && !bytes.Equal(p.expected, selected)) {
		closeAgentPlans([]*agentFilePlan{p})
		return nil, agentSetupError("concurrent_change").WithParam("path", path)
	}
	return p, nil
}

func (p *agentFilePlan) unchanged() error {
	if p.file == nil {
		return nil
	}
	current, exists, err := p.file.ReadCurrent()
	if err != nil || exists != p.exists || !bytes.Equal(current, p.expected) {
		return agentSetupError("concurrent_change").WithParam("path", p.path)
	}
	return nil
}

func closeAgentPlans(plans []*agentFilePlan) {
	for _, p := range plans {
		if p.file != nil {
			_ = p.file.Close()
		}
	}
}

// commitAgentPlans does not promise a rollback: failed later writes explicitly
// report exactly the integration paths whose rename has already succeeded.
func commitAgentPlans(plans []*agentFilePlan) ([]string, error) {
	// Publish baselines only after every native write has committed and been
	// read back. On interruption, old native bytes still match the old baseline;
	// already-updated native entries can be adopted by the equal-desired retry.
	// Keep every plan in the initial snapshot preflight, including state.
	ordered := make([]*agentFilePlan, 0, len(plans))
	var baselines []*agentFilePlan
	statePath := agentPathKey(filepath.Join(config.GetConfigDir(), state.StateFileName))
	for _, p := range plans {
		if agentPathKey(p.path) == statePath {
			baselines = append(baselines, p)
		} else {
			ordered = append(ordered, p)
		}
	}
	plans = append(ordered, baselines...)
	for _, p := range plans {
		if err := p.unchanged(); err != nil {
			return nil, err
		}
	}
	committed := []string{}
	for _, p := range plans {
		if p.file == nil || p.noop {
			continue
		}
		if err := p.unchanged(); err != nil {
			return committed, agentPartialError(err, committed)
		}
		if err := p.file.Commit(); err != nil {
			return committed, agentPartialError(agentSetupError("verification_failed"), committed)
		}
		committed = append(committed, p.path)
		actual, exists, err := p.file.ReadCurrent()
		if err != nil || !exists || !bytes.Equal(actual, p.data) {
			return committed, agentPartialError(agentSetupError("verification_failed"), committed)
		}
	}
	return committed, nil
}

func agentPartialError(err error, paths []string) error {
	if len(paths) == 0 {
		return err
	}
	return agentSetupError("partial_installation").WithParam("paths", strings.Join(paths, "\n"))
}

// Snapshot the exact preflight bytes, using pinned rooted handles throughout.
// Do not re-read a mutable native config merely for the backup.
func (s *Service) backupAgentPlan(p *agentFilePlan) error {
	if !p.exists || p.file == nil || p.noop {
		return nil
	}
	group := filepath.Join(s.cfg.BackupPath, filepath.Base(filepath.Dir(p.path)))
	if err := validateAgentWritePath(group); err != nil {
		return err
	}
	root, err := fsops.OpenSafeDir(group, true)
	if err != nil {
		return agentSetupError("unsafe_path")
	}
	defer root.Close()
	now := time.Now()
	base := now.Format(backup.BackupTimestampLayout)
	id := base
	for i := 1; ; i++ {
		err = root.Mkdir(id, 0700)
		if err == nil {
			break
		}
		if !os.IsExist(err) {
			return agentSetupError("integration_unreadable")
		}
		id = fmt.Sprintf("%s-%d", base, i+1)
	}
	dir, err := root.OpenRoot(id)
	if err != nil {
		return agentSetupError("integration_unreadable")
	}
	defer dir.Close()
	name := filepath.Base(p.path)
	manifest := backup.Manifest{OwnerID: p.candidate.ID, Name: p.candidate.Name, TargetPath: filepath.Dir(p.path), CreatedAt: config.FormatRFC3339(now), Reason: "agent_setup", Files: []string{name}}
	meta, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}
	for _, item := range []struct {
		name string
		data []byte
	}{{name, p.expected}, {backup.ManifestFileName, meta}} {
		f, err := dir.OpenFile(item.name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return agentSetupError("integration_unreadable")
		}
		_, err = f.Write(item.data)
		if err == nil {
			err = f.Sync()
		}
		closeErr := f.Close()
		if err == nil {
			err = closeErr
		}
		if err != nil {
			return agentSetupError("integration_unreadable")
		}
	}
	_ = dir.Close()
	pruneAgentBackups(root, s.cfg.BackupRetention)
	return nil
}

// Match snapshot retention without returning to mutable absolute paths.
func pruneAgentBackups(root *os.Root, retention int) {
	if retention <= 0 {
		return
	}
	dir, err := root.Open(".")
	if err != nil {
		return
	}
	entries, err := dir.ReadDir(-1)
	_ = dir.Close()
	if err != nil {
		return
	}
	type snapshot struct{ id, created string }
	var snapshots []snapshot
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		data, err := root.ReadFile(filepath.Join(entry.Name(), backup.ManifestFileName))
		if err != nil {
			continue
		}
		var manifest backup.Manifest
		if json.Unmarshal(data, &manifest) != nil {
			continue
		}
		snapshots = append(snapshots, snapshot{entry.Name(), manifest.CreatedAt})
	}
	sort.Slice(snapshots, func(i, j int) bool {
		if snapshots[i].created == snapshots[j].created {
			return snapshots[i].id > snapshots[j].id
		}
		return snapshots[i].created > snapshots[j].created
	})
	if len(snapshots) > retention {
		for _, snapshot := range snapshots[retention:] {
			_ = root.RemoveAll(snapshot.id)
		}
	}
}
