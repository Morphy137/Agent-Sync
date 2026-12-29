package service

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"strings"

	"agentsync/internal/recognize"
	"agentsync/internal/transform"
)

// AgentCandidate identifies a configuration directory, not an installed executable.
type AgentCandidate struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Path            string `json:"path"`
	SkillPath       string `json:"skillPath"`
	MCPPath         string `json:"mcpPath"`
	CanInstallSkill bool   `json:"canInstallSkill"`
	CanConnectMCP   bool   `json:"canConnectMCP"`
	Configured      bool   `json:"configured"`
	mcpSpec         transform.Spec
}

type AgentScanResult struct {
	Candidates []AgentCandidate `json:"candidates"`
	Completed  bool             `json:"completed"`
	CLIPath    string           `json:"cliPath"`
	CLIFound   bool             `json:"cliFound"`
}

// ScanAgents deliberately takes only the in-process lock: the shared file lock
// creates a lock file. Discovery must not create anything, even on first use.
func (s *Service) ScanAgents() (*AgentScanResult, error) {
	s.mu.mu.Lock()
	defer s.mu.mu.Unlock()
	return s.scanAgentsLocked()
}

func (s *Service) scanAgentsLocked() (*AgentScanResult, error) {
	home := os.Getenv("AGENTSYNC_HOME_OVERRIDE")
	if home == "" {
		var err error
		home, err = os.UserHomeDir()
		if err != nil {
			return nil, err
		}
	}
	home = filepath.Clean(home)
	if !filepath.IsAbs(home) {
		return nil, agentSetupError("unsafe_home")
	}
	set, err := recognize.Load()
	if err != nil {
		return nil, err
	}
	result := &AgentScanResult{Candidates: []AgentCandidate{}, CLIPath: agentCLIPath(), Completed: s.cfg.AgentSetupCompleted}
	result.CLIFound = result.CLIPath != ""
	seen := map[string]bool{}
	add := func(profileID, path string) {
		path = filepath.Clean(path)
		if !filepath.IsAbs(path) {
			return
		}
		fi, err := os.Stat(path)
		if err != nil || !fi.IsDir() {
			return
		}
		key := agentPathKey(path)
		if seen[key] {
			return
		}
		c := AgentCandidate{Path: path}
		if profileID == "hermes" {
			c.Name = "Hermes"
			c.SkillPath = filepath.Join(path, "skills", "agentsync")
		} else {
			var p *recognize.Profile
			for i := range set.Profiles {
				if set.Profiles[i].ID == profileID && !set.Profiles[i].Disabled {
					p = &set.Profiles[i]
					break
				}
			}
			if p == nil {
				return
			}
			c.Name = p.Label
			for kind, placement := range p.Placements {
				base := path
				if placement.Base == recognize.BaseHome {
					base = home
				}
				target := filepath.Join(base, filepath.FromSlash(strings.ReplaceAll(placement.Path, "{name}", "agentsync")))
				if kind == "skill" {
					c.SkillPath = target
				}
				if kind == "mcp" && placement.Transform != nil {
					c.MCPPath = target
					c.mcpSpec = transform.Spec{Type: placement.Transform.Type, Key: placement.Transform.Key}
				}
			}
			if _, explicit := p.Placements["mcp"]; profileID == "antigravity" && !explicit {
				// Native App, IDE and CLI share the global MCP configuration.
				// Legacy directories are evidence only, not active MCP destinations.
				c.MCPPath = filepath.Join(home, ".gemini", "config", "mcp_config.json")
			}
			if skill, ok := p.Placements["skill"]; profileID == "antigravity" && ok && skill.Base == "" && skill.Path == "skills/{name}" {
				// The shared global skill directory is read by App, CLI and IDE;
				// a legacy evidence directory must not restrict setup to that client.
				c.SkillPath = filepath.Join(home, ".gemini", "config", "skills", "agentsync")
			}
		}
		// Antigravity layouts and aliases share one native MCP client. Key its
		// identity by the active target, not by whichever evidence was found first.
		identityKey := key
		if profileID == "antigravity" && c.MCPPath != "" {
			identityKey = agentPathKey(c.MCPPath)
			if seen[profileID+":"+identityKey] {
				return
			}
			seen[profileID+":"+identityKey] = true
		}
		c.CanInstallSkill = c.SkillPath != ""
		c.CanConnectMCP = c.MCPPath != ""
		c.ID = fmt.Sprintf("agent-%x", sha256.Sum256([]byte(profileID+":"+identityKey)))
		if fi, err := os.Stat(filepath.Join(c.SkillPath, "SKILL.md")); c.SkillPath != "" && err == nil && fi.Mode().IsRegular() {
			c.Configured = true
		}
		if !c.Configured && c.MCPPath != "" && validateAgentWritePath(c.MCPPath) == nil {
			if data, err := os.ReadFile(c.MCPPath); err == nil {
				if view, err := transform.TargetView(agentMCPSpec(c), data, []string{"agentsync"}); err == nil {
					var entries map[string]struct {
						Command string   `json:"command"`
						Args    []string `json:"args"`
					}
					if json.Unmarshal(view, &entries) == nil {
						entry := entries["agentsync"]
						c.Configured = (filepath.Base(entry.Command) == "agentsync-cli" || filepath.Base(entry.Command) == "agentsync-cli.exe") && len(entry.Args) == 1 && entry.Args[0] == "mcp"
					}
				}
			}
		}
		seen[key] = true
		result.Candidates = append(result.Candidates, c)
	}
	// Fixed search paths are discovery roots, not profile assignments. Honor
	// loaded identity overrides and ambiguity exactly as locations/suggestions do.
	addDetected := func(path string) {
		if profile, ok := set.DetectFolder(path); ok {
			add(profile.ProfileID, path)
		}
	}
	for _, rel := range []string{".claude", ".codex", ".gemini", ".gemini/antigravity", ".gemini/antigravity-cli", ".agents"} {
		addDetected(filepath.Join(home, filepath.FromSlash(rel)))
	}
	// The shared config is Antigravity evidence; a Gemini CLI home alone is not.
	antigravityConfig := filepath.Join(home, ".gemini", "config")
	if fi, err := os.Stat(filepath.Join(antigravityConfig, "mcp_config.json")); err == nil && fi.Mode().IsRegular() {
		defaults, err := recognize.Defaults()
		if err != nil {
			return nil, err
		}
		// Only the default detector has this extra known layout. Custom
		// detectors must match its actual identity, and all matches must be unique.
		evidenceSet := *set
		evidenceSet.Profiles = append([]recognize.Profile(nil), set.Profiles...)
		for i, profile := range evidenceSet.Profiles {
			if profile.ID != "antigravity" {
				continue
			}
			for _, standard := range defaults.Profiles {
				if standard.ID == profile.ID && reflect.DeepEqual(profile.Detect, standard.Detect) {
					evidenceSet.Profiles[i].Detect.FolderNames = []string{filepath.Base(antigravityConfig)}
					break
				}
			}
		}
		if profile, ok := evidenceSet.DetectFolder(antigravityConfig); ok && profile.ProfileID == "antigravity" {
			add(profile.ProfileID, antigravityConfig)
		}
	}
	xdg := os.Getenv("XDG_CONFIG_HOME")
	if xdg == "" {
		xdg = filepath.Join(home, ".config")
	}
	addDetected(filepath.Join(xdg, "opencode"))
	hermes := os.Getenv("HERMES_HOME")
	if hermes == "" {
		add("hermes", filepath.Join(home, ".hermes"))
		// Native Windows installations also use LocalAppData. Do not enumerate
		// other profiles; an explicit HERMES_HOME always selects only that home.
		if runtime.GOOS == "windows" {
			if local := os.Getenv("LOCALAPPDATA"); local != "" {
				add("hermes", filepath.Join(local, "hermes"))
			}
		}
	} else {
		add("hermes", hermes)
	}
	// Inspect only immediate children, using the loaded (possibly customized)
	// detector. Never walk arbitrary descendants, session stores, or auth files.
	for _, root := range []string{home, xdg} {
		entries, err := os.ReadDir(root)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}
			path := filepath.Join(root, entry.Name())
			if profile, ok := set.DetectFolder(path); ok {
				add(profile.ProfileID, path)
			}
		}
	}
	for _, loc := range s.cfg.Locations {
		path := expandPath(loc.Path)
		if profile, ok := set.DetectFolder(path); ok {
			add(profile.ProfileID, path)
		}
	}
	sort.Slice(result.Candidates, func(i, j int) bool { return result.Candidates[i].ID < result.Candidates[j].ID })
	return result, nil
}

func agentPathKey(path string) string {
	if runtime.GOOS == "windows" {
		return strings.ToLower(filepath.Clean(path))
	}
	return filepath.Clean(path)
}

func agentCLIPath() string {
	names := []string{"agentsync-cli"}
	if runtime.GOOS == "windows" {
		names = []string{"agentsync-cli.exe", "agentsync-cli"}
	}
	exe, err := os.Executable()
	if err == nil {
		for _, name := range names {
			path := filepath.Join(filepath.Dir(exe), name)
			if fi, err := os.Stat(path); err == nil && fi.Mode().IsRegular() {
				return path
			}
		}
	}
	for _, name := range names {
		if path, err := exec.LookPath(name); err == nil {
			if abs, err := filepath.Abs(path); err == nil {
				return abs
			}
		}
	}
	return ""
}
