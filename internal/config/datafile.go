package config

import (
	"encoding/json"
	"fmt"
	"os"

	"agentsync/internal/apperr"
	"agentsync/internal/fsops"
)

// Parameters of the errors returned for a data file that exists but cannot be used.
const (
	ParamPath   = "path"
	ParamBackup = "backup"
)

// ReadDataFile decodes a JSON data file into out. A missing file returns false and no error. When
// the content is damaged a copy is kept next to it, and the error (with the given code) names both.
func ReadDataFile(path, code string, out any) (bool, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, apperr.Wrap(code, err).WithParam(ParamPath, path)
	}
	decodeErr := json.Unmarshal(data, out)
	if decodeErr == nil {
		return true, nil
	}
	backup, keepErr := fsops.KeepCorruptCopy(path, data)
	if keepErr != nil {
		return false, apperr.Wrap(code, fmt.Errorf("%s: %w", path, decodeErr)).WithParam(ParamPath, path)
	}
	cause := fmt.Errorf("%s: %w (copy kept at %s)", path, decodeErr, backup)
	return false, apperr.Wrap(code, cause).WithParam(ParamPath, path).WithParam(ParamBackup, backup)
}

// GuardOverwrite must run before a save replaces path: it fails when the current content cannot be
// used and no copy of it could be kept. probe is a scratch value of the stored type.
func GuardOverwrite(path, code string, probe any) error {
	_, err := ReadDataFile(path, code, probe)
	if ae, ok := err.(*apperr.Error); ok && ae.Params[ParamBackup] != "" {
		return nil
	}
	return err
}
