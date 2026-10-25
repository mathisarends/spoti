package cmd

import (
	"testing"
)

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
