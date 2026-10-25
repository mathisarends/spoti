package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

const (
	defaultRedirectURI = "http://127.0.0.1:8888/callback"
	dirName            = "spoti"
	configFile         = "config.json"
	tokenFile          = "tokens.json"
)

// ClientSecret is optional: PKCE works without it.
type App struct {
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret,omitempty"`
	RedirectURI  string `json:"redirect_uri"`
}

type Tokens struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresAt    int64  `json:"expires_at"` // unix seconds
	Scope        string `json:"scope"`
}

// Dir returns the directory spoti stores its config and tokens in.
// SPOTI_CONFIG_DIR overrides the OS default, which is mainly useful for tests.
func Dir() (string, error) {
	if v := os.Getenv("SPOTI_CONFIG_DIR"); v != "" {
		if err := os.MkdirAll(v, 0o700); err != nil {
			return "", err
		}
		return v, nil
	}

	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, dirName)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	return dir, nil
}

var ErrNoClientID = errors.New("no Spotify client ID configured: run `spoti auth setup --client-id <id>` or set SPOTI_CLIENT_ID")

// Env vars (SPOTI_CLIENT_ID, SPOTI_CLIENT_SECRET, SPOTI_REDIRECT_URI) win over the config file.
func LoadApp() (App, error) {
	loadDotEnv()
	app := App{RedirectURI: defaultRedirectURI}

	dir, err := Dir()
	if err != nil {
		return app, err
	}
	if data, err := os.ReadFile(filepath.Join(dir, configFile)); err == nil {
		_ = json.Unmarshal(data, &app)
	}

	if v := os.Getenv("SPOTI_CLIENT_ID"); v != "" {
		app.ClientID = v
	}
	if v := os.Getenv("SPOTI_CLIENT_SECRET"); v != "" {
		app.ClientSecret = v
	}
	if v := os.Getenv("SPOTI_REDIRECT_URI"); v != "" {
		app.RedirectURI = v
	}

	if app.ClientID == "" {
		return app, ErrNoClientID
	}
	return app, nil
}

func SaveApp(app App) error {
	dir, err := Dir()
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(app, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, configFile), data, 0o600)
}

func LoadTokens() (Tokens, error) {
	var t Tokens
	dir, err := Dir()
	if err != nil {
		return t, err
	}
	data, err := os.ReadFile(filepath.Join(dir, tokenFile))
	if err != nil {
		return t, err
	}
	err = json.Unmarshal(data, &t)
	return t, err
}

func SaveTokens(t Tokens) error {
	dir, err := Dir()
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, tokenFile), data, 0o600)
}

func ClearTokens() error {
	dir, err := Dir()
	if err != nil {
		return err
	}
	err = os.Remove(filepath.Join(dir, tokenFile))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}
