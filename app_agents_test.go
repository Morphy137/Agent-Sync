package main

import (
	"path/filepath"
	"testing"

	"agentsync/internal/config"
	"agentsync/internal/service"
	"agentsync/internal/state"
)

func TestAgentAppBindings(t *testing.T) {
	home := t.TempDir()
	t.Setenv("AGENTSYNC_HOME_OVERRIDE", home)
	t.Setenv("HERMES_HOME", filepath.Join(home, ".hermes"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv(config.ConfigEnvVar, filepath.Join(home, "config"))
	app := &App{svc: service.NewWithInstances(config.DefaultConfig(), state.NewState(), nil, nil)}
	if scan, err := app.ScanAgents(); err != nil || scan.Completed {
		t.Fatal("scan binding", err)
	}
	if _, err := app.InstallAgentIntegrations(service.AgentSetupRequest{}); err == nil {
		t.Fatal("setup binding swallowed error")
	}
	if cfg, err := app.DismissAgentSetup(); err != nil || !cfg.AgentSetupCompleted {
		t.Fatal("dismiss binding", err)
	}
}
