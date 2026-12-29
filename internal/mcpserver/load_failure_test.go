package mcpserver

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"agentsync/internal/config"
	"agentsync/internal/ops"
	"agentsync/internal/service"
)

func TestToolsRefuseWhileSettingsAreUnreadable(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(config.ConfigEnvVar, dir)
	path := filepath.Join(dir, config.ConfigFileName)
	if err := os.WriteFile(path, []byte("{broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	srv := New(ops.New(service.New(nil)), testVersion)
	ct, st := mcp.NewInMemoryTransports()
	if _, err := srv.MCP().Connect(t.Context(), st, nil); err != nil {
		t.Fatal(err)
	}
	client, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: testVersion}, nil).Connect(t.Context(), ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	call := func() bool {
		res, err := client.CallTool(t.Context(), &mcp.CallToolParams{Name: "status", Arguments: map[string]any{}})
		if err != nil {
			t.Fatal(err)
		}
		return res.IsError
	}
	if !call() {
		t.Fatal("tool ran on default settings")
	}
	if err := os.WriteFile(path, []byte(`{"version":1}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if call() {
		t.Fatal("tool still refused after the repair")
	}
}
