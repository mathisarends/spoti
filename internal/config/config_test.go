package config

import (
	"path/filepath"
	"testing"
)

func TestDirUsesOverride(t *testing.T) {
	want := filepath.Join(t.TempDir(), "custom")
	t.Setenv("SPOTI_CONFIG_DIR", want)

	got, err := Dir()
	if err != nil {
		t.Fatalf("Dir() error = %v", err)
	}
	if got != want {
		t.Errorf("Dir() = %q, want %q", got, want)
	}
}

func TestSaveAndLoadTokens(t *testing.T) {
	t.Setenv("SPOTI_CONFIG_DIR", t.TempDir())

	want := Tokens{
		AccessToken:  "access",
		RefreshToken: "refresh",
		ExpiresAt:    12345,
		Scope:        "user-read-email",
	}
	if err := SaveTokens(want); err != nil {
		t.Fatalf("SaveTokens() error = %v", err)
	}

	got, err := LoadTokens()
	if err != nil {
		t.Fatalf("LoadTokens() error = %v", err)
	}
	if got != want {
		t.Errorf("LoadTokens() = %+v, want %+v", got, want)
	}
}

func TestLoadTokensMissingFile(t *testing.T) {
	t.Setenv("SPOTI_CONFIG_DIR", t.TempDir())

	if _, err := LoadTokens(); err == nil {
		t.Error("LoadTokens() error = nil, want error for missing token file")
	}
}

func TestClearTokens(t *testing.T) {
	t.Setenv("SPOTI_CONFIG_DIR", t.TempDir())

	if err := SaveTokens(Tokens{AccessToken: "a"}); err != nil {
		t.Fatalf("SaveTokens() error = %v", err)
	}
	if err := ClearTokens(); err != nil {
		t.Fatalf("ClearTokens() error = %v", err)
	}
	if _, err := LoadTokens(); err == nil {
		t.Error("LoadTokens() after ClearTokens() error = nil, want error")
	}
}

func TestClearTokensNoFile(t *testing.T) {
	t.Setenv("SPOTI_CONFIG_DIR", t.TempDir())

	if err := ClearTokens(); err != nil {
		t.Errorf("ClearTokens() on missing file error = %v, want nil", err)
	}
}

func TestSaveAndLoadApp(t *testing.T) {
	t.Setenv("SPOTI_CONFIG_DIR", t.TempDir())

	app := App{ClientID: "id", ClientSecret: "secret", RedirectURI: "http://localhost/cb"}
	if err := SaveApp(app); err != nil {
		t.Fatalf("SaveApp() error = %v", err)
	}

	got, err := LoadApp()
	if err != nil {
		t.Fatalf("LoadApp() error = %v", err)
	}
	if got != app {
		t.Errorf("LoadApp() = %+v, want %+v", got, app)
	}
}

func TestLoadAppDefaultsRedirectURI(t *testing.T) {
	t.Setenv("SPOTI_CONFIG_DIR", t.TempDir())
	t.Setenv("SPOTI_CLIENT_ID", "id-from-env")

	app, err := LoadApp()
	if err != nil {
		t.Fatalf("LoadApp() error = %v", err)
	}
	if app.RedirectURI != defaultRedirectURI {
		t.Errorf("RedirectURI = %q, want %q", app.RedirectURI, defaultRedirectURI)
	}
}

func TestLoadAppEnvOverridesFile(t *testing.T) {
	t.Setenv("SPOTI_CONFIG_DIR", t.TempDir())
	if err := SaveApp(App{ClientID: "file-id", ClientSecret: "file-secret", RedirectURI: "http://file/cb"}); err != nil {
		t.Fatalf("SaveApp() error = %v", err)
	}

	t.Setenv("SPOTI_CLIENT_ID", "env-id")
	t.Setenv("SPOTI_CLIENT_SECRET", "env-secret")
	t.Setenv("SPOTI_REDIRECT_URI", "http://env/cb")

	app, err := LoadApp()
	if err != nil {
		t.Fatalf("LoadApp() error = %v", err)
	}
	if app.ClientID != "env-id" || app.ClientSecret != "env-secret" || app.RedirectURI != "http://env/cb" {
		t.Errorf("LoadApp() = %+v, want env values", app)
	}
}

func TestLoadAppMissingClientID(t *testing.T) {
	t.Setenv("SPOTI_CONFIG_DIR", t.TempDir())

	if _, err := LoadApp(); err == nil {
		t.Error("LoadApp() error = nil, want error when no client ID is configured")
	}
}
