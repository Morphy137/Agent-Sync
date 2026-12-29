package service_test

import (
	"errors"
	"testing"

	"agentsync/internal/apperr"
	"agentsync/internal/service"
)

func TestAgentSetupFailuresAreStructuredForLocalization(t *testing.T) {
	s, _ := setupAgents(t)
	for _, tc := range []struct {
		name    string
		request service.AgentSetupRequest
		reason  string
	}{
		{"consent", service.AgentSetupRequest{}, "confirmation_required"},
		{"selection", service.AgentSetupRequest{Confirm: true}, "invalid_selection"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := s.InstallAgentIntegrations(tc.request)
			var domain *apperr.Error
			if !errors.As(err, &domain) || domain.Code != "agent_setup_failed" || domain.Params["reason"] != tc.reason {
				t.Fatalf("want localizable agent_setup_failed/%s, got %v", tc.reason, err)
			}
		})
	}
}
