package cmd

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mathisarends/spoti/internal/config"
	"github.com/mathisarends/spoti/internal/spotify"
)

func TestAuthSetup(t *testing.T) {
	t.Setenv("SPOTI_CONFIG_DIR", t.TempDir())

	out, err := execute(t, "auth", "setup", "--client-id", "id1", "--client-secret", "secret1", "--redirect-uri", "http://localhost/cb")
	if err != nil {
		t.Fatalf("execute() error = %v", err)
	}
	if !strings.Contains(out, "http://localhost/cb") {
		t.Errorf("output = %q", out)
	}

	app, err := config.LoadApp()
	if err != nil {
		t.Fatalf("LoadApp() error = %v", err)
	}
	if app.ClientID != "id1" || app.ClientSecret != "secret1" || app.RedirectURI != "http://localhost/cb" {
		t.Errorf("saved app = %+v", app)
	}
}

func TestAuthSetupRequiresClientID(t *testing.T) {
	t.Setenv("SPOTI_CONFIG_DIR", t.TempDir())

	if _, err := execute(t, "auth", "setup"); err == nil {
		t.Error("execute() error = nil, want error when --client-id is missing")
	}
}

func TestAuthStatusNotLoggedIn(t *testing.T) {
	t.Setenv("SPOTI_CONFIG_DIR", t.TempDir())

	out, stderr, code := runCLI(t, "auth", "status")
	if code != exitAuth || stderr != "" {
		t.Errorf("code = %d, stderr = %q, want silent exit %d", code, stderr, exitAuth)
	}
	if !strings.Contains(out, "Not logged in.") {
		t.Errorf("output = %q", out)
	}
}

func TestAuthStatusLoggedIn(t *testing.T) {
	client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSONFixture(t, w, spotify.User{ID: "me-id", DisplayName: "Me"})
	})
	if err := config.SaveTokens(config.Tokens{
		AccessToken: "test-access-token",
		ExpiresAt:   time.Now().Add(time.Hour).Unix(),
		Scope:       "user-read-email",
	}); err != nil {
		t.Fatalf("SaveTokens() error = %v", err)
	}
	withClient(t, client)

	out, err := execute(t, "auth", "status")
	if err != nil {
		t.Fatalf("execute() error = %v", err)
	}
	if !strings.Contains(out, "Logged in as Me (me-id)") {
		t.Errorf("output = %q", out)
	}
	if !strings.Contains(out, "Scopes: user-read-email") {
		t.Errorf("output = %q", out)
	}
}

func TestAuthStatusInvalidSession(t *testing.T) {
	client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	})
	withClient(t, client)

	out, _, code := runCLI(t, "auth", "status")
	if code != exitAuth {
		t.Errorf("code = %d, want %d", code, exitAuth)
	}
	if !strings.Contains(out, "cached session is no longer valid") {
		t.Errorf("output = %q", out)
	}
}

func TestAuthLoginRequiresConfiguredApp(t *testing.T) {
	t.Setenv("SPOTI_CONFIG_DIR", t.TempDir())

	if _, err := execute(t, "auth", "login"); err == nil {
		t.Error("execute() error = nil, want error when no client ID is configured")
	}
}

func TestAuthLogout(t *testing.T) {
	t.Setenv("SPOTI_CONFIG_DIR", t.TempDir())
	if err := config.SaveTokens(config.Tokens{AccessToken: "a"}); err != nil {
		t.Fatalf("SaveTokens() error = %v", err)
	}

	out, err := execute(t, "auth", "logout")
	if err != nil {
		t.Fatalf("execute() error = %v", err)
	}
	if !strings.Contains(out, "Logged out.") {
		t.Errorf("output = %q", out)
	}
	if _, err := config.LoadTokens(); err == nil {
		t.Error("LoadTokens() after logout error = nil, want error")
	}
}

func TestAuthStatusServiceUnavailable(t *testing.T) {
	withClient(t, newFakeClient(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(503) }))
	out, stderr, code := runCLI(t, "auth", "status", "--json")
	if code != exitFailure || out != "" || !strings.Contains(stderr, "503") {
		t.Fatalf("out=%q stderr=%q exit=%d", out, stderr, code)
	}
}

func TestLogoutUsesDotenvProfile(t *testing.T) {
	t.Chdir(t.TempDir())
	profile := t.TempDir()
	t.Setenv("SPOTI_CONFIG_DIR", profile)
	if err := config.SaveTokens(config.Tokens{AccessToken: "fixture"}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(".env", []byte("SPOTI_CONFIG_DIR="+profile), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Unsetenv("SPOTI_CONFIG_DIR"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("APPDATA", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if _, err := execute(t, "auth", "logout"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(profile, "tokens.json")); !os.IsNotExist(err) {
		t.Fatalf("token after logout: %v", err)
	}
}
