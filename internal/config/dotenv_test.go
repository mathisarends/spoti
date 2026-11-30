package config

import (
	"os"
	"testing"
)

func TestLoadDotEnv(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, key := range []string{"SPOTI_DEVICE", "SPOTI_CLIENT_ID", "SPOTI_CONFIG_DIR", "SPOTI_API_BASE_URL"} {
		t.Setenv(key, "")
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("SPOTI_CLIENT_SECRET", "from-environment")

	dotenv := "" +
		"SPOTI_API_BASE_URL=unexpected\n" +
		"SPOTI_DEVICE=unexpected\n" +
		"\n" +
		"SPOTI_CONFIG_DIR=from-dotenv\n" +
		"SPOTI_CLIENT_ID=\"quoted value\"\n" +
		"SPOTI_CLIENT_SECRET=from-dotenv\n" +
		"not a valid line\n"
	if err := os.WriteFile(".env", []byte(dotenv), 0o600); err != nil {
		t.Fatalf("write .env: %v", err)
	}

	LoadDotEnv()

	for _, key := range []string{"SPOTI_DEVICE", "SPOTI_API_BASE_URL"} {
		if value, set := os.LookupEnv(key); set {
			t.Errorf("dotenv set %s = %q", key, value)
		}
	}
	for key, want := range map[string]string{
		"SPOTI_CONFIG_DIR":    "from-dotenv",
		"SPOTI_CLIENT_ID":     "quoted value",
		"SPOTI_CLIENT_SECRET": "from-environment",
	} {
		if got := os.Getenv(key); got != want {
			t.Errorf("%s = %q, want %q", key, got, want)
		}
	}
}

func TestLoadDotEnvMissingFile(t *testing.T) {
	t.Chdir(t.TempDir())

	LoadDotEnv()
}
