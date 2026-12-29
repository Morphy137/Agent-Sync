package service

import (
	"bytes"
	"encoding/json"
	"path/filepath"

	"agentsync/internal/rules"
	"agentsync/internal/rulesync"
	"agentsync/internal/state"
)

// Append new local registrations without decoding and rewriting unrelated rules
// or extension fields. Existing relevant registrations remain byte-for-byte values.
func (r *agentSetupRegistry) stageLocalRules() error {
	snapshot := r.expected[rules.LocalRulesPath()]
	document := map[string]json.RawMessage{}
	if len(bytes.TrimSpace(snapshot.data)) > 0 {
		if err := json.Unmarshal(snapshot.data, &document); err != nil {
			return err
		}
	}
	entries := []json.RawMessage{}
	if raw := document["rules"]; len(raw) > 0 {
		if err := json.Unmarshal(raw, &entries); err != nil {
			return err
		}
	}
	existing := map[string]bool{}
	for _, entry := range entries {
		var identity struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(entry, &identity); err != nil {
			return err
		}
		existing[identity.ID] = true
	}
	for _, rule := range r.local.Rules {
		if existing[rule.ID] {
			continue
		}
		rule.Scope = ""
		data, err := json.Marshal(rule)
		if err != nil {
			return err
		}
		entries = append(entries, data)
		existing[rule.ID] = true
	}
	var err error
	document["rules"], err = json.Marshal(entries)
	if err != nil {
		return err
	}
	document["version"], err = json.Marshal(rules.CurrentVersion)
	if err != nil {
		return err
	}
	return r.stageJSON(rules.LocalRulesPath(), document)
}

func (r *agentSetupRegistry) checkRepoSnapshot() error {
	if r.cfg.RootPath == "" {
		return nil
	}
	path := filepath.Join(r.cfg.RootPath, rules.RulesFileName)
	snapshot := r.expected[path]
	data, exists, err := readAgentFile(path)
	if err != nil || exists != snapshot.exists || !bytes.Equal(data, snapshot.data) {
		return agentSetupError("concurrent_change")
	}
	return nil
}

// Completion means durable, actionable registrations, not merely successful
// renames. Re-read exact staged targets and verify only the selected destinations.
func (r *agentSetupRegistry) verifyInstallation(s *Service, next *state.State, native []*agentFilePlan) error {
	for _, p := range append(append([]*agentFilePlan{}, r.plans...), native...) {
		data, exists, err := p.file.ReadCurrent()
		if err != nil || !exists || !bytes.Equal(data, p.data) {
			return agentSetupError("verification_failed")
		}
	}
	if err := r.checkRepoSnapshot(); err != nil {
		return err
	}
	all, err := s.allRulesLocked()
	if err != nil {
		return err
	}
	engine := s.engineLocked()
	engine.Env = r.env()
	engine.State = next
	report := engine.Status(all)
	wanted := map[rules.DestRef]bool{}
	for _, entry := range r.registrations {
		wanted[rules.DestRef{RuleID: entry.rule.ID, DestID: entry.dest.ID}] = true
	}
	for _, rule := range report.Rules {
		for _, dest := range rule.Destinations {
			ref := rules.DestRef{RuleID: rule.Rule.ID, DestID: dest.DestID}
			if !wanted[ref] {
				continue
			}
			if dest.State != rulesync.DestReady || len(dest.Files) == 0 {
				return agentSetupError("verification_failed")
			}
			for _, file := range dest.Files {
				if file.Status != rulesync.StatusInSync {
					return agentSetupError("verification_failed")
				}
			}
			delete(wanted, ref)
		}
	}
	if len(wanted) != 0 {
		return agentSetupError("verification_failed")
	}
	return nil
}
