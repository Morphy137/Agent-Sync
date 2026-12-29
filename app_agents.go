package main

import (
	"agentsync/internal/config"
	"agentsync/internal/service"
)

// ScanAgents inspects known configuration directories without changing them.
func (a *App) ScanAgents() (*service.AgentScanResult, error) {
	return a.svc.ScanAgents()
}

// InstallAgentIntegrations applies only the explicitly selected integrations.
func (a *App) InstallAgentIntegrations(request service.AgentSetupRequest) (*service.AgentSetupResult, error) {
	return a.svc.InstallAgentIntegrations(request)
}

// DismissAgentSetup records the user's choice to skip setup on this machine.
func (a *App) DismissAgentSetup() (*config.Config, error) {
	return a.svc.DismissAgentSetup()
}
