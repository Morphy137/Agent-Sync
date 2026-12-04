package service

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"path/filepath"
	"strings"

	"agentsync/internal/config"
	"agentsync/internal/rules"
	"agentsync/internal/rulesync"
	"agentsync/internal/state"
	"agentsync/internal/transform"
)

type agentRuleRegistration struct {
	rule   rules.Rule
	dest   rules.Destination
	target string
	source []byte
}

type agentSetupRegistry struct {
	cfg           *config.Config
	local         *rules.File
	all           []rules.Rule
	plans         []*agentFilePlan
	registrations []agentRuleRegistration
	sources       map[string][]byte
	expected      map[string]agentSetupSnapshot
	engine        *rulesync.Engine
}

type agentSetupSnapshot struct {
	data   []byte
	exists bool
}

func (s *Service) newAgentSetupRegistry() (*agentSetupRegistry, error) {
	expected := map[string]agentSetupSnapshot{}
	paths := []string{rules.LocalRulesPath(), filepath.Join(config.GetConfigDir(), state.StateFileName), filepath.Join(config.GetConfigDir(), config.ConfigFileName)}
	if s.cfg.RootPath != "" {
		paths = append(paths, filepath.Join(s.cfg.RootPath, rules.RulesFileName))
	}
	for _, path := range paths {
		data, exists, err := readAgentFile(path)
		if err != nil {
			return nil, err
		}
		expected[path] = agentSetupSnapshot{data: data, exists: exists}
	}
	_, local, err := s.loadRuleFilesLocked()
	if err != nil {
		return nil, err
	}
	all, err := s.allRulesLocked()
	if err != nil {
		return nil, err
	}
	return &agentSetupRegistry{cfg: cloneConfig(s.cfg), local: local, all: all, sources: map[string][]byte{}, expected: expected, engine: s.engineLocked()}, nil
}

func agentManagedID(prefix, value string) string {
	h := sha256.Sum256([]byte(value))
	return prefix + hex.EncodeToString(h[:16])
}

func agentRelativePath(root, target string) (string, bool) {
	rel, err := filepath.Rel(root, target)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return "", false
	}
	return filepath.ToSlash(rel), true
}

// Prefer the actual detected client mapping. Home-based and shared placements
// must never be expressed as parent traversals out of that client location.
func (r *agentSetupRegistry) destination(c AgentCandidate, target string) (string, string, error) {
	if rel, ok := agentRelativePath(c.Path, target); ok {
		for _, loc := range r.cfg.Locations {
			if loc.Alias == rules.BuiltinHomeAlias && !r.cfg.HomeLocationDisabled {
				continue
			}
			if agentPathKey(expandPath(loc.Path)) == agentPathKey(c.Path) {
				return loc.Alias, rel, nil
			}
		}
		alias := agentManagedID("agent-", agentPathKey(c.Path))
		for _, loc := range r.cfg.Locations {
			if loc.Alias == alias && agentPathKey(expandPath(loc.Path)) != agentPathKey(c.Path) {
				return "", "", agentSetupError("rule_conflict")
			}
		}
		exists := false
		for _, loc := range r.cfg.Locations {
			if loc.Alias == alias {
				exists = true
			}
		}
		if !exists {
			r.cfg.Locations = append(r.cfg.Locations, config.Location{Alias: alias, Path: c.Path})
		}
		return alias, rel, nil
	}
	// An explicit shared location takes precedence over the builtin home alias.
	bestAlias, bestRel, bestLen := "", "", 0
	for _, loc := range r.cfg.Locations {
		if loc.Alias == rules.BuiltinHomeAlias && !r.cfg.HomeLocationDisabled {
			continue
		}
		root := expandPath(loc.Path)
		if rel, ok := agentRelativePath(root, target); ok && len(root) > bestLen {
			bestAlias, bestRel, bestLen = loc.Alias, rel, len(root)
		}
	}
	if bestAlias != "" {
		return bestAlias, bestRel, nil
	}
	if !r.cfg.HomeLocationDisabled {
		if rel, ok := agentRelativePath(rules.DefaultHomeDir(), target); ok {
			return rules.BuiltinHomeAlias, rel, nil
		}
	}
	root := filepath.Dir(target)
	alias := agentManagedID("agent-", agentPathKey(root))
	for _, loc := range r.cfg.Locations {
		if loc.Alias == alias {
			return "", "", agentSetupError("rule_conflict")
		}
	}
	r.cfg.Locations = append(r.cfg.Locations, config.Location{Alias: alias, Path: root})
	return alias, filepath.Base(target), nil
}

func (r *agentSetupRegistry) add(c AgentCandidate, target string, initial []byte, kind string, spec *transform.Spec) ([]byte, error) {
	if r.cfg.RootPath != "" {
		if _, inside := agentRelativePath(r.cfg.RootPath, target); inside {
			return nil, agentSetupError("rule_conflict")
		}
	}
	for _, entry := range r.registrations {
		if agentPathKey(entry.target) == agentPathKey(target) {
			return entry.source, nil
		}
	}
	id := agentManagedID("r_setup_", kind+":"+agentPathKey(target))
	sourcePath := filepath.Join(config.GetConfigDir(), "integrations", "agentsync", "SKILL.md")
	if spec != nil {
		sourcePath = filepath.Join(config.GetConfigDir(), "integrations", "mcp", id+".json")
	}
	// A late failure can persist a rule before the final config containing its
	// alias. Recover only our exact deterministic registration, never remapping
	// an alias the user has bound somewhere else.
	for _, existing := range r.all {
		if existing.ID != id || len(existing.Destinations) != 1 {
			continue
		}
		d := existing.Destinations[0]
		if _, mapped := rules.LocationRoot(r.env(), d.Location); mapped {
			continue
		}
		if existing.Scope != rules.ScopeLocal || existing.Source.Origin != rules.OriginLocal || agentPathKey(existing.Source.Path) != agentPathKey(sourcePath) || d.ID != agentManagedID("d_setup_", agentPathKey(target)) {
			return nil, agentSetupError("rule_conflict")
		}
		alias, rel, err := r.destination(c, target)
		if err != nil {
			return nil, err
		}
		if alias != d.Location || rel != d.Path {
			return nil, agentSetupError("rule_conflict")
		}
	}
	if reused, data, err := r.existing(target, initial, kind, spec, id); err != nil {
		return nil, err
	} else if reused {
		return data, nil
	}
	data, ok := r.sources[sourcePath]
	if !ok {
		current, exists, err := readAgentFile(sourcePath)
		if err != nil {
			return nil, err
		}
		data = initial
		if exists {
			data = current
		}
		p, err := prepareAgentSource(sourcePath, data, exists)
		if err != nil {
			return nil, err
		}
		r.plans = append(r.plans, p)
		r.sources[sourcePath] = data
	}
	alias, rel, err := r.destination(c, target)
	if err != nil {
		return nil, err
	}
	d := rules.Destination{ID: agentManagedID("d_setup_", agentPathKey(target)), Location: alias, Path: rel, Mode: rules.ModeOneWay, Enabled: true}
	if spec != nil {
		d.Transform = &rules.Transform{Type: spec.Type, Key: spec.Key}
	}
	rule := rules.Rule{ID: id, Name: "AgentSync · " + c.Name + " · " + kind, Enabled: true, Kind: kind, Source: rules.Source{Origin: rules.OriginLocal, Path: sourcePath}, Destinations: []rules.Destination{d}}
	if err := rules.Validate(rule, rules.ScopeLocal); err != nil {
		return nil, err
	}
	for _, existing := range r.all {
		if existing.ID == id {
			return nil, agentSetupError("rule_conflict")
		}
	}
	r.local.Rules = append(r.local.Rules, rule)
	r.registrations = append(r.registrations, agentRuleRegistration{rule: rule, dest: d, target: target, source: data})
	return data, nil
}

// Seed exactly the safely-written views, without globally applying pending rules
// or rewriting the native config a second time through the general sync engine.
func (r *agentSetupRegistry) prepareState(s *Service, native []*agentFilePlan) (*state.State, error) {
	next := state.NewState()
	data, err := json.Marshal(s.st)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, next); err != nil {
		return nil, err
	}
	for _, entry := range r.registrations {
		var p *agentFilePlan
		for _, candidate := range native {
			if agentPathKey(candidate.path) == agentPathKey(entry.target) {
				p = candidate
				break
			}
		}
		if p == nil {
			return nil, agentSetupError("verification_failed")
		}
		d := entry.dest
		view := entry.source
		if d.Transform != nil {
			spec := toTransformSpec(*d.Transform)
			view, err = transform.SourceView(spec, entry.source)
			if err != nil {
				return nil, err
			}
			targetView, e := transform.TargetView(spec, p.data, []string{"agentsync"})
			if e != nil {
				return nil, e
			}
			if !bytes.Equal(view, targetView) {
				return nil, agentSetupError("verification_failed")
			}
			mk := rulesync.ManagedKey(entry.rule.ID, d.ID)
			next.SetBaseline(mk, rulesync.ManagedEntriesRel, "agentsync")
			next.SetBaseline(mk, rulesync.TargetViewRel, agentHash(targetView))
		} else if !bytes.Equal(view, p.data) {
			return nil, agentSetupError("verification_failed")
		}
		next.SetBaseline(rulesync.BaselineKey(entry.rule.ID, d.ID), filepath.Base(entry.target), agentHash(view))
	}
	return next, nil
}

func agentHash(data []byte) string { h := sha256.Sum256(data); return hex.EncodeToString(h[:]) }

func (r *agentSetupRegistry) previousEntries(s *Service, target string, current []byte) *agentManagedSnapshot {
	if s.st == nil {
		return nil
	}
	for _, entry := range r.registrations {
		if agentPathKey(entry.target) != agentPathKey(target) || entry.dest.Transform == nil {
			continue
		}
		key := rulesync.ManagedKey(entry.rule.ID, entry.dest.ID)
		hash := s.st.GetBaseline(key, rulesync.TargetViewRel)
		if s.st.GetBaseline(key, rulesync.ManagedEntriesRel) == "agentsync" && hash != "" && hash == agentHash(current) {
			return &agentManagedSnapshot{entries: []string{"agentsync"}, viewHash: hash}
		}
	}
	return nil
}

func (r *agentSetupRegistry) stageJSON(path string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	p, err := prepareAgentFile(AgentCandidate{}, path, data)
	if err != nil {
		return err
	}
	if snap, ok := r.expected[path]; ok && (snap.exists != p.exists || !bytes.Equal(snap.data, p.expected)) {
		closeAgentPlans([]*agentFilePlan{p})
		return agentSetupError("concurrent_change")
	}
	r.plans = append(r.plans, p)
	return nil
}
