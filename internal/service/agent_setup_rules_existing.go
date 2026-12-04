package service

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"agentsync/internal/rules"
	"agentsync/internal/rulesync"
	"agentsync/internal/transform"
)

func (r *agentSetupRegistry) env() rules.Env {
	locations := map[string]string{}
	for _, loc := range r.cfg.Locations {
		locations[loc.Alias] = expandPath(loc.Path)
	}
	home := rules.DefaultHomeDir()
	if r.cfg.HomeLocationDisabled {
		home = locations[rules.BuiltinHomeAlias]
	}
	subs := map[string]string{}
	for _, sub := range r.cfg.Subscriptions {
		subs[sub.ID] = subscriptionsRoot(sub.ID)
	}
	return rules.Env{RepoRoot: r.cfg.RootPath, Locations: locations, HomeDir: home, SubscriptionRoots: subs}
}

// Existing destinations are authoritative: reuse an identical relevant rule,
// allow disjoint managed MCP entries, otherwise refuse before native writes.
func (r *agentSetupRegistry) existing(target string, initial []byte, kind string, spec *transform.Spec, managedID string) (bool, []byte, error) {
	env := r.env()
	var match *agentRuleRegistration
	for _, rule := range r.all {
		sourcePath, sourceErr := rules.SourcePath(env, rule)
		if sourceErr == nil {
			// A destination must not replace any existing rule's source.
			if _, ok := agentRelativePath(target, sourcePath); ok {
				return false, nil, agentSetupError("rule_conflict")
			}
			if _, ok := agentRelativePath(sourcePath, target); ok {
				return false, nil, agentSetupError("rule_conflict")
			}
		}
		for _, d := range rule.Destinations {
			root, ok := rules.LocationRoot(env, d.Location)
			if !ok {
				continue
			}
			rel, err := rules.NormalizeRelPath(d.Path)
			if err != nil {
				return false, nil, err
			}
			dest := filepath.Join(root, filepath.FromSlash(rel))
			folder := rule.Kind == rules.KindFolder || rule.Kind == rules.KindSkill
			if sourceErr == nil {
				if fi, err := os.Stat(sourcePath); err == nil {
					folder = fi.IsDir()
				}
			}
			fileTarget := dest
			if folder {
				fileTarget = filepath.Join(dest, "SKILL.md")
			}
			same := agentPathKey(fileTarget) == agentPathKey(target)
			// Use the engine's collision planner: source selections, ignores,
			// orphan baselines and file/folder overlaps must agree with sync.
			// A disabled owner is inspected, never silently enabled or reused.
			owner := rule
			owner.Enabled = true
			owner.Destinations = []rules.Destination{d}
			owner.Destinations[0].Enabled = true
			probeEnv := r.env()
			probeAlias := agentManagedID("setup-probe-", target)
			for _, exists := probeEnv.Locations[probeAlias]; exists; _, exists = probeEnv.Locations[probeAlias] {
				probeAlias += "_"
			}
			probeEnv.Locations[probeAlias] = filepath.Dir(target)
			// The registry snapshot is an existing regular file; its content
			// is irrelevant to the probe's plain-file destination ownership.
			probeSource := rules.LocalRulesPath()
			if !r.expected[probeSource].exists {
				probeSource = filepath.Join(r.cfg.RootPath, rules.RulesFileName)
			}
			probeID := agentManagedID("setup-probe-", rule.ID+":"+d.ID)
			if probeID == rule.ID {
				probeID += "_"
			}
			probe := rules.Rule{ID: probeID, Enabled: true, Kind: rules.KindFile,
				Source:       rules.Source{Origin: rules.OriginLocal, Path: probeSource},
				Destinations: []rules.Destination{{ID: probeID, Enabled: true, Location: probeAlias, Path: filepath.Base(target), Mode: rules.ModeOneWay}}}
			r.engine.Env = probeEnv
			report := r.engine.Status([]rules.Rule{owner, probe})
			owns := false
			for _, collision := range report.Collisions {
				for _, ref := range collision.Refs {
					owns = owns || ref.RuleID == probeID
				}
			}
			if !owns {
				continue
			}
			if sourceErr != nil {
				return false, nil, agentSetupError("rule_conflict")
			}
			readPath := sourcePath
			if folder {
				readPath = filepath.Join(sourcePath, "SKILL.md")
			}
			data, exists, err := readAgentFile(readPath)
			if err != nil || !exists {
				return false, nil, agentSetupError("rule_conflict")
			}
			if spec != nil && same && d.Transform != nil && *d.Transform == (rules.Transform{Type: spec.Type, Key: spec.Key}) {
				view, err := transform.SourceView(*spec, data)
				var entries map[string]json.RawMessage
				if err != nil || json.Unmarshal(view, &entries) != nil {
					return false, nil, agentSetupError("rule_conflict")
				}
				_, ownsEntry := entries["agentsync"]
				// The engine also reserves entries retained for pending deletion.
				if r.engine.State != nil {
					managed := r.engine.State.GetBaseline(rulesync.ManagedKey(rule.ID, d.ID), rulesync.ManagedEntriesRel)
					for _, name := range strings.Split(managed, ",") {
						ownsEntry = ownsEntry || name == "agentsync"
					}
				}
				if !ownsEntry {
					continue
				}
			}
			if !rule.Enabled || !d.Enabled {
				return false, nil, agentSetupError("rule_conflict")
			}
			compatible := same && rule.Kind == kind && d.Mode == rules.ModeOneWay && len(d.Ignore) == 0 && len(rule.Exclude) == 0 && !rule.Source.HasSelection()
			if spec == nil {
				compatible = compatible && d.Transform == nil
			} else {
				compatible = compatible && !folder && d.Transform != nil && *d.Transform == (rules.Transform{Type: spec.Type, Key: spec.Key}) && rule.Scope == rules.ScopeLocal && rule.Source.Origin == rules.OriginLocal
			}
			identical := bytes.Equal(data, initial)
			if spec != nil {
				view, e1 := transform.SourceView(*spec, data)
				want, e2 := transform.SourceView(*spec, initial)
				identical = e1 == nil && e2 == nil && bytes.Equal(view, want)
			}
			if !compatible || (!identical && rule.ID != managedID) || match != nil {
				return false, nil, agentSetupError("rule_conflict")
			}
			if folder {
				files, err := rules.WalkSource(sourcePath)
				if err != nil || len(files) != 1 {
					return false, nil, agentSetupError("rule_conflict")
				}
			}
			if staged, ok := r.sources[readPath]; ok {
				if !bytes.Equal(staged, data) {
					return false, nil, agentSetupError("concurrent_change")
				}
			} else {
				p, err := prepareAgentSource(readPath, data, exists)
				if err != nil {
					return false, nil, err
				}
				r.plans = append(r.plans, p)
				r.sources[readPath] = data
			}
			entry := agentRuleRegistration{rule: rule, dest: d, target: target, source: data}
			match = &entry
		}
	}
	if match == nil {
		return false, nil, nil
	}
	r.registrations = append(r.registrations, *match)
	return true, match.source, nil
}
