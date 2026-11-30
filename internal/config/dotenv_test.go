package config

import (
	"os"
	"testing"
)

func TestLoadDotEnv(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, key := range []string{"SPOTI_DEVICE", "SPOTI_CLIENT_ID", "SPOTI_API_BASE_URL"} {
		t.Setenv(key, "")
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("SPOTI_CLIENT_SECRET", "from-environment")

	dotenv := "" +
		"SPOTI_API_BASE_URL=unexpected\n" +
		"\n" +
		"SPOTI_DEVICE=from-dotenv\n" +
		"SPOTI_CLIENT_ID=\"quoted value\"\n" +
		"SPOTI_CLIENT_SECRET=from-dotenv\n" +
		"not a valid line\n"
	if err := os.WriteFile(".env", []byte(dotenv), 0o600); err != nil {
		t.Fatalf("write .env: %v", err)
	}

	originalEndpoint := os.Getenv("SPOTI_API_BASE_URL")
	LoadDotEnv()
	if os.Getenv("SPOTI_API_BASE_URL") != originalEndpoint {
		t.Fatal("dotenv changed the API endpoint")
	}

	if got := os.Getenv("SPOTI_DEVICE"); got != "from-dotenv" {
		t.Errorf("SPOTI_DEVICE = %q, want %q", got, "from-dotenv")
	}
	if got := os.Getenv("SPOTI_CLIENT_ID"); got != "quoted value" {
		t.Errorf("SPOTI_CLIENT_ID = %q, want %q", got, "quoted value")
	}
	if got := os.Getenv("SPOTI_CLIENT_SECRET"); got != "from-environment" {
		t.Errorf("SPOTI_CLIENT_SECRET = %q, want existing environment value to win", got)
	}
}

func TestLoadDotEnvMissingFile(t *testing.T) {
	t.Chdir(t.TempDir())

	LoadDotEnv()
}
