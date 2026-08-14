package cmd

import (
	"net/http"
	"testing"
)

func TestExecuteSuccess(t *testing.T) {
	client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSONFixture(t, w, map[string]any{"devices": []any{}})
	})
	withClient(t, client)
	resetFlags(rootCmd)
	rootCmd.SetArgs([]string{"device", "list"})

	Execute()
}

func TestNewClientDefaultRequiresConfiguredApp(t *testing.T) {
	t.Setenv("SPOTI_CONFIG_DIR", t.TempDir())

	if _, err := newClient(); err == nil {
		t.Error("newClient() error = nil, want error when no client ID is configured")
	}
}

func TestNewClientDefaultUsesLoadedApp(t *testing.T) {
	t.Setenv("SPOTI_CONFIG_DIR", t.TempDir())
	t.Setenv("SPOTI_CLIENT_ID", "from-env")

	client, err := newClient()
	if err != nil {
		t.Fatalf("newClient() error = %v", err)
	}
	if client == nil {
		t.Fatal("newClient() returned nil client")
	}
}
