package service

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"agentsync/internal/apperr"
	"agentsync/internal/config"
	"agentsync/internal/rules"
	"agentsync/internal/state"
	"agentsync/internal/transform"
)

func TestAgentRuleRegistrationRejectsConcurrentRegistryEdit(t *testing.T) {
	home := t.TempDir()
	t.Setenv(config.ConfigEnvVar, filepath.Join(home, "config"))
	t.Setenv(rules.HomeOverrideEnvVar, home)
	initial := []byte(`{"version":1,"rules":[]}`)
	if err := os.MkdirAll(config.GetConfigDir(), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(rules.LocalRulesPath(), initial, 0600); err != nil {
		t.Fatal(err)
	}
	s := NewWithInstances(config.DefaultConfig(), state.NewState(), nil, nil)
	registry, err := s.newAgentSetupRegistry()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { closeAgentPlans(registry.plans) }()
	native := []byte(`{"version":1,"rules":[],"concurrent":"preserve me"}`)
	if err := os.WriteFile(rules.LocalRulesPath(), native, 0600); err != nil {
		t.Fatal(err)
	}
	err = registry.stageJSON(rules.LocalRulesPath(), registry.local)
	if err == nil {
		_, err = commitAgentPlans(registry.plans)
	}
	if err == nil {
		t.Fatal("registration silently overwrote a concurrent registry edit")
	}
	actual, _ := os.ReadFile(rules.LocalRulesPath())
	if string(actual) != string(native) {
		t.Fatal("concurrent registry bytes lost")
	}
}

func TestAgentMCPPlanPreservesEscapedCustomTransformKey(t *testing.T) {
	path := filepath.Join(t.TempDir(), "native.json")
	spec := transform.Spec{Type: transform.TypeJSONMerge, Key: `custom"servers`}
	c := AgentCandidate{MCPPath: path, mcpSpec: spec}
	source, err := json.Marshal(map[string]any{spec.Key: map[string]any{"agentsync": map[string]any{"command": "agentsync-cli", "args": []string{"mcp"}}}})
	if err != nil {
		t.Fatal(err)
	}
	rendered, err := transform.Render(spec, source, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := prepareAgentFile(c, path, rendered.Output)
	if err != nil {
		t.Fatalf("valid custom key must survive safe remerge: %v", err)
	}
	defer closeAgentPlans([]*agentFilePlan{plan})
	if _, err := commitAgentPlans([]*agentFilePlan{plan}); err != nil {
		t.Fatal(err)
	}
	native, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := transform.TargetView(spec, native, []string{"agentsync"}); err != nil {
		t.Fatal(err)
	}
}

func TestAgentRuleRegistrationLatePersistenceFailureIsPartial(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows readonly replacement")
	}
	home := t.TempDir()
	t.Setenv(config.ConfigEnvVar, filepath.Join(home, "config"))
	t.Setenv(rules.HomeOverrideEnvVar, home)
	cfg := config.DefaultConfig()
	cfg.BackupPath = filepath.Join(home, "backups")
	s := NewWithInstances(cfg, state.NewState(), nil, nil)
	if err := s.st.Save(); err != nil {
		t.Fatal(err)
	}
	registry, err := s.newAgentSetupRegistry()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { closeAgentPlans(registry.plans) }()
	c := AgentCandidate{ID: "client", Name: "Client", Path: filepath.Join(home, "client"), SkillPath: filepath.Join(home, "client", "skills", "agentsync")}
	target := filepath.Join(c.SkillPath, "SKILL.md")
	data, err := registry.add(c, target, []byte("skill fixture"), rules.KindSkill, nil)
	if err != nil {
		t.Fatal(err)
	}
	native, err := prepareAgentFile(c, target, data)
	if err != nil {
		t.Fatal(err)
	}
	defer closeAgentPlans([]*agentFilePlan{native})
	next, err := registry.prepareState(s, []*agentFilePlan{native})
	if err != nil {
		t.Fatal(err)
	}
	if err := registry.stageLocalRules(); err != nil {
		t.Fatal(err)
	}
	statePath := filepath.Join(config.GetConfigDir(), state.StateFileName)
	if err := registry.stageJSON(statePath, next); err != nil {
		t.Fatal(err)
	}
	// A prerequisite becomes unwritable only after every staged preflight passed.
	if err := os.Chmod(statePath, 0400); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(statePath, 0600)
	committed, err := commitAgentPlans(append(registry.plans, native))
	var app *apperr.Error
	if !errors.As(err, &app) || app.Params["reason"] != "partial_installation" {
		t.Fatalf("late registry failure not reported: %v", err)
	}
	if len(committed) != 3 || committed[2] != target || app.Params["paths"] != strings.Join(committed, "\n") {
		t.Fatalf("partial paths not exact: %v %v", committed, err)
	}
	if actual, err := os.ReadFile(target); err != nil || string(actual) != string(data) {
		t.Fatalf("verified native target must precede baseline publication: %q %v", actual, err)
	}
	if s.cfg.AgentSetupCompleted {
		t.Fatal("failed registration completed setup")
	}
	if _, err := os.Stat(filepath.Join(config.GetConfigDir(), config.ConfigFileName)); !os.IsNotExist(err) {
		t.Fatal("failed registration persisted completion")
	}
}
