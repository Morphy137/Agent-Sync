package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"agentsync/internal/apperr"
	"agentsync/internal/config"
	"agentsync/internal/ops"
)

func TestCommandsRefuseUnreadableConfig(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(config.ConfigEnvVar, dir)
	path := filepath.Join(dir, config.ConfigFileName)
	if err := os.WriteFile(path, []byte("{broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := Run(t.Context(), []string{"status", "--json"}, &out, &errOut, ops.NewDefault); code != ExitError {
		t.Fatalf("exit = %d: %s", code, out.String())
	}
	var env Envelope
	if err := json.Unmarshal(out.Bytes(), &env); err != nil || env.Error == nil || env.Error.Code != apperr.ConfigUnreadable {
		t.Fatalf("%s (%v)", out.String(), err)
	}
	if backup := env.Error.Params[config.ParamBackup]; backup == "" || !strings.Contains(env.Error.Message, backup) {
		t.Fatalf("copy not reported: %+v", env.Error)
	}
	errOut.Reset()
	Run(t.Context(), []string{"status", "--lang", "es"}, &out, &errOut, ops.NewDefault)
	if !strings.Contains(errOut.String(), "configuración") {
		t.Fatalf("not localized: %s", errOut.String())
	}
	if got, _ := os.ReadFile(path); string(got) != "{broken" {
		t.Fatal("config changed")
	}
}
