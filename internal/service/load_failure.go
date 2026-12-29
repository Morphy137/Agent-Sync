package service

import (
	"errors"

	"agentsync/internal/apperr"
	"agentsync/internal/config"
	"agentsync/internal/state"
)

// LoadWarningEvent tells the GUI that a data file became unreadable while it was running.
const LoadWarningEvent = "load:warning"

// LoadWarning describes a config or state file that exists but could not be used.
type LoadWarning struct {
	Code string `json:"code"`
	Path string `json:"path"`
	// Backup is the copy kept of the broken file; empty when it could not be read at all.
	Backup string `json:"backup"`
}

// loadConfigLocked reads the config, keeping the one in memory (or defaults) when it is unreadable.
func (s *Service) loadConfigLocked() {
	cfg, err := config.Load()
	s.noteLoadLocked(&s.cfgErr, err)
	if err == nil {
		s.cfg = cfg
	} else if s.cfg == nil {
		s.cfg = config.DefaultConfig()
	}
}

// loadStateLocked reads the state, keeping the one in memory (or an empty one) when it is unreadable.
func (s *Service) loadStateLocked() {
	st, err := state.Load()
	s.noteLoadLocked(&s.stErr, err)
	if err == nil {
		s.st = st
	} else if s.st == nil {
		s.st = state.NewState()
	}
}

// noteLoadLocked records the outcome of a load in slot and warns once per distinct failure.
func (s *Service) noteLoadLocked(slot *error, err error) {
	*slot = err
	var ae *apperr.Error
	if !errors.As(err, &ae) {
		return
	}
	warning := LoadWarning{Code: ae.Code, Path: ae.Params[config.ParamPath], Backup: ae.Params[config.ParamBackup]}
	for _, known := range s.loadWarnings {
		if known == warning {
			return
		}
	}
	s.loadWarnings = append(s.loadWarnings, warning)
	if s.emitFunc != nil {
		s.emitFunc(LoadWarningEvent, warning)
	}
}

// loadErrorLocked returns why the data in memory does not come from the files on disk, if so.
func (s *Service) loadErrorLocked() error {
	if s.cfgErr != nil {
		return s.cfgErr
	}
	return s.stErr
}

// LoadError reports that the config or state file is currently unreadable. The CLI and the MCP
// server refuse to work in that case, since they would act on default settings.
func (s *Service) LoadError() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.loadErrorLocked()
}

// LoadWarnings returns every load failure seen since the service started.
func (s *Service) LoadWarnings() []LoadWarning {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]LoadWarning{}, s.loadWarnings...)
}
