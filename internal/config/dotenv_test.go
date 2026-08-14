package config

import (
	"os"
	"testing"
)

func TestLoadDotEnv(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("SPOTI_ALREADY_SET", "from-environment")

	dotenv := "" +
		"# a comment\n" +
		"\n" +
		"SPOTI_DOTENV_VAR=from-dotenv\n" +
		"SPOTI_QUOTED=\"quoted value\"\n" +
		"SPOTI_ALREADY_SET=from-dotenv\n" +
		"not a valid line\n"
	if err := os.WriteFile(".env", []byte(dotenv), 0o600); err != nil {
		t.Fatalf("write .env: %v", err)
	}

	loadDotEnv()

	if got := os.Getenv("SPOTI_DOTENV_VAR"); got != "from-dotenv" {
		t.Errorf("SPOTI_DOTENV_VAR = %q, want %q", got, "from-dotenv")
	}
	if got := os.Getenv("SPOTI_QUOTED"); got != "quoted value" {
		t.Errorf("SPOTI_QUOTED = %q, want %q", got, "quoted value")
	}
	if got := os.Getenv("SPOTI_ALREADY_SET"); got != "from-environment" {
		t.Errorf("SPOTI_ALREADY_SET = %q, want existing environment value to win", got)
	}
}

func TestLoadDotEnvMissingFile(t *testing.T) {
	t.Chdir(t.TempDir())

	loadDotEnv()
}
