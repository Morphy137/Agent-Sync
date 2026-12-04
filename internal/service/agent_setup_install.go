package service

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"agentsync/internal/apperr"
	"agentsync/internal/config"
	"agentsync/internal/fsops"
	"agentsync/internal/rules"
	"agentsync/internal/state"
	"agentsync/internal/transform"
	"agentsync/skills"
)

type AgentSetupRequest struct {
	AgentIDs     []string `json:"agentIds"`
	InstallSkill bool     `json:"installSkill"`
	ConnectMCP   bool     `json:"connectMCP"`
	Confirm      bool     `json:"confirm"`
}

type AgentSetupResult struct {
	Installed []string `json:"installed"`
	Warnings  []string `json:"warnings"`
	RuleIDs   []string `json:"ruleIds"`
}

func agentSetupError(reason string) *apperr.Error {
	return apperr.New(apperr.AgentSetupFailed).WithParam("reason", reason)
}

func (s *Service) InstallAgentIntegrations(req AgentSetupRequest) (*AgentSetupResult, error) {
	result := &AgentSetupResult{Installed: []string{}, Warnings: []string{}, RuleIDs: []string{}}
	if !req.Confirm {
		return result, agentSetupError("confirmation_required")
	}
	if len(req.AgentIDs) == 0 || (!req.InstallSkill && !req.ConnectMCP) {
		return result, agentSetupError("invalid_selection")
	}
	if err := validateAgentConfigWrite(); err != nil {
		return result, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	scan, err := s.scanAgentsLocked()
	if err != nil {
		return result, err
	}
	selected := []AgentCandidate{}
	seen := map[string]bool{}
	for _, id := range req.AgentIDs {
		if seen[id] {
			continue
		}
		seen[id] = true
		found := false
		for _, c := range scan.Candidates {
			if c.ID == id {
				selected = append(selected, c)
				found = true
				break
			}
		}
		if !found {
			return result, agentSetupError("agent_unavailable")
		}
	}
	// Preflight every selected target before any integration is written.
	type pending struct {
		candidate AgentCandidate
		path      string
		data      []byte
		managed   *agentManagedSnapshot
	}
	writes := []pending{}
	if req.ConnectMCP && !scan.CLIFound {
		return result, agentSetupError("cli_missing").WithParam("executable", "agentsync-cli")
	}
	registry, err := s.newAgentSetupRegistry()
	if err != nil {
		return result, err
	}
	defer func() { closeAgentPlans(registry.plans) }()
	for _, c := range selected {
		if req.InstallSkill {
			if !c.CanInstallSkill {
				return result, agentSetupError("skill_unsupported").WithParam("agent", c.Name)
			}
			path := filepath.Join(c.SkillPath, "SKILL.md")
			if err := validateAgentWritePath(path); err != nil {
				return result, err
			}
			source, err := registry.add(c, path, []byte(skills.AgentSync), rules.KindSkill, nil)
			if err != nil {
				return result, err
			}
			writes = append(writes, pending{c, path, source, nil})
		}
		if req.ConnectMCP {
			if !c.CanConnectMCP {
				return result, agentSetupError("mcp_unsupported").WithParam("agent", c.Name)
			}
			if err := validateAgentWritePath(c.MCPPath); err != nil {
				return result, err
			}
			existing, _, err := readAgentFile(c.MCPPath)
			if err != nil {
				return result, agentSetupError("config_unreadable").WithParam("agent", c.Name)
			}
			spec := agentMCPSpec(c)
			source, _ := json.Marshal(map[string]any{spec.Key: map[string]any{"agentsync": map[string]any{"command": scan.CLIPath, "args": []string{"mcp"}}}})
			source, err = registry.add(c, c.MCPPath, source, rules.KindMCP, &spec)
			if err != nil {
				return result, err
			}
			wanted, _ := transform.SourceView(spec, source)
			current, viewErr := transform.TargetView(spec, existing, []string{"agentsync"})
			if viewErr != nil {
				return result, agentSetupError("config_invalid").WithParam("agent", c.Name)
			}
			if bytes.Equal(wanted, current) {
				writes = append(writes, pending{c, c.MCPPath, existing, nil})
				continue
			}
			managed := registry.previousEntries(s, c.MCPPath, current)
			var previous []string
			if managed != nil {
				previous = managed.entries
			}
			merged, err := transform.Render(spec, source, existing, previous)
			if err != nil {
				return result, agentSetupError("mcp_conflict").WithParam("agent", c.Name)
			}
			writes = append(writes, pending{c, c.MCPPath, merged.Output, managed})
		}
	}
	plans := []*agentFilePlan{}
	defer func() { closeAgentPlans(plans) }()
	preparedPaths := map[string][]byte{}
	for _, w := range writes {
		key := agentPathKey(w.path)
		if data, ok := preparedPaths[key]; ok {
			if !bytes.Equal(data, w.data) {
				return result, agentSetupError("invalid_selection").WithParam("path", w.path)
			}
			continue
		}
		preparedPaths[key] = w.data
		p, err := prepareAgentFile(w.candidate, w.path, w.data, w.managed)
		if err != nil {
			return result, err
		}
		plans = append(plans, p)
	}
	// Reserve and serialize the completion config before the first integration
	// mutation. A blocked config or backup must not leave a half-installed client.
	next := registry.cfg
	next.AgentSetupCompleted = true
	nextState, err := registry.prepareState(s, plans)
	if err != nil {
		return result, err
	}
	if err := registry.stageLocalRules(); err != nil {
		return result, err
	}
	if err := registry.stageJSON(filepath.Join(config.GetConfigDir(), state.StateFileName), nextState); err != nil {
		return result, err
	}
	configPath := filepath.Join(config.GetConfigDir(), config.ConfigFileName)
	configOld, configExists, err := readAgentFile(configPath)
	if err != nil {
		return result, err
	}
	if snap := registry.expected[configPath]; snap.exists != configExists || !bytes.Equal(snap.data, configOld) {
		return result, agentSetupError("concurrent_change")
	}
	configData, err := json.MarshalIndent(next, "", "  ")
	if err != nil {
		return result, err
	}
	completion, err := fsops.PrepareAtomicWrite(configPath, configData, fsops.DefaultFilePerms)
	if err != nil {
		return result, agentSetupError("integration_unreadable")
	}
	defer completion.Close()
	for _, p := range plans {
		if err := s.backupAgentPlan(p); err != nil {
			return result, err
		}
	}
	completionPlan := &agentFilePlan{path: configPath, expected: configOld, exists: configExists, file: completion}
	if err := completionPlan.unchanged(); err != nil {
		return result, err
	}
	if err := registry.checkRepoSnapshot(); err != nil {
		return result, err
	}
	committed, err := commitAgentPlans(append(registry.plans, plans...))
	if err != nil {
		return result, err
	}
	if err := registry.verifyInstallation(s, nextState, plans); err != nil {
		return result, agentPartialError(err, committed)
	}
	if err := completionPlan.unchanged(); err != nil {
		return result, agentPartialError(err, committed)
	}
	if err := completion.Commit(); err != nil {
		return result, agentPartialError(agentSetupError("verification_failed"), committed)
	}
	actual, exists, err := completion.ReadCurrent()
	if err != nil || !exists || !bytes.Equal(actual, configData) {
		return result, agentPartialError(agentSetupError("verification_failed"), append(committed, configPath))
	}
	s.cfg = next
	s.st = nextState
	if s.orch != nil {
		s.syncOrchestratorRulesLocked()
	}
	s.emitRulesChangedLocked()
	ruleIDs := map[string]bool{}
	for _, entry := range registry.registrations {
		if !ruleIDs[entry.rule.ID] {
			result.RuleIDs = append(result.RuleIDs, entry.rule.ID)
			ruleIDs[entry.rule.ID] = true
		}
	}
	for _, c := range selected {
		result.Installed = append(result.Installed, c.ID)
	}
	return result, nil
}

func agentMCPSpec(c AgentCandidate) transform.Spec {
	if c.mcpSpec.Type != "" {
		return c.mcpSpec
	}
	if filepath.Ext(c.MCPPath) == ".toml" {
		return transform.Spec{Type: transform.TypeTOMLMerge, Key: "mcp_servers"}
	}
	return transform.Spec{Type: transform.TypeJSONMerge, Key: "mcpServers"}
}

func (s *Service) DismissAgentSetup() (*config.Config, error) {
	if err := validateAgentConfigWrite(); err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.completeAgentSetupLocked()
}

func (s *Service) completeAgentSetupLocked() (*config.Config, error) {
	if err := validateAgentConfigWrite(); err != nil {
		return nil, err
	}
	next := cloneConfig(s.cfg)
	next.AgentSetupCompleted = true
	if err := config.SaveStrict(next); err != nil {
		return nil, err
	}
	s.cfg = next
	return cloneConfig(s.cfg), nil
}

// Reject links (including Windows junctions), device/UNC paths, ADS, and unsafe
// components before reading or writing. Do not resolve a link and trust its target.
func validateAgentWritePath(path string) error {
	if !filepath.IsAbs(path) || strings.HasPrefix(path, `\\`) || strings.HasPrefix(path, "//") {
		return agentSetupError("unsafe_path")
	}
	rest := strings.TrimPrefix(path, filepath.VolumeName(path))
	for _, part := range strings.FieldsFunc(rest, func(r rune) bool { return r == '/' || r == '\\' }) {
		if !isValidWindowsFolderName(part) {
			return agentSetupError("unsafe_path")
		}
	}
	for p := filepath.Clean(path); ; p = filepath.Dir(p) {
		fi, err := os.Lstat(p)
		if err != nil && !os.IsNotExist(err) {
			return agentSetupError("path_unreadable")
		}
		if err == nil && fi.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0 {
			return agentSetupError("linked_path")
		}
		if filepath.Dir(p) == p {
			break
		}
	}
	return nil
}

// Preflight the reserved temp name so known blockers fail before any target
// commit. This is not the security boundary: fsops reserves it with O_EXCL
// relative to a pinned directory, including when this precheck is raced.
func validateAgentAtomicWrite(path string) error {
	if err := validateAgentWritePath(path); err != nil {
		return err
	}
	temp := path + fsops.TempFileSuffix
	if err := validateAgentWritePath(temp); err != nil {
		return err
	}
	if _, err := os.Lstat(temp); !os.IsNotExist(err) {
		return agentSetupError("temp_exists")
	}
	return nil
}

func validateAgentConfigWrite() error {
	if err := validateAgentWritePath(filepath.Join(config.GetConfigDir(), LockFileName)); err != nil {
		return err
	}
	return validateAgentAtomicWrite(filepath.Join(config.GetConfigDir(), config.ConfigFileName))
}

func (s *Service) writeAgentFile(c AgentCandidate, path string, data []byte) error {
	p, err := prepareAgentFile(c, path, data)
	if err != nil {
		return err
	}
	defer closeAgentPlans([]*agentFilePlan{p})
	if err := s.backupAgentPlan(p); err != nil {
		return err
	}
	_, err = commitAgentPlans([]*agentFilePlan{p})
	return err
}
