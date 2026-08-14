// Package config manages spoti's app credentials and OAuth token cache.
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

// App holds the Spotify application credentials the user registered at
// developer.spotify.com. ClientSecret is optional: PKCE works without it.
type App struct {
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret,omitempty"`
	RedirectURI  string `json:"redirect_uri"`
}

// Tokens holds the cached OAuth token set for the logged-in user.
type Tokens struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresAt    int64  `json:"expires_at"` // unix seconds
	Scope        string `json:"scope"`
}

// Dir returns the directory spoti stores its config and token cache in,
// creating it if necessary.
func Dir() (string, error) {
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

// LoadApp reads app credentials, preferring environment variables
// (SPOTI_CLIENT_ID, SPOTI_CLIENT_SECRET, SPOTI_REDIRECT_URI) over the
// config file, falling back to the default redirect URI.
func LoadApp() (App, error) {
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
		return app, errors.New("no Spotify client ID configured: run `spoti auth setup` or set SPOTI_CLIENT_ID")
	}
	return app, nil
}

// SaveApp writes app credentials to the config file.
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

// LoadTokens reads the cached token set. It returns an error if none exists.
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

// SaveTokens writes the token set to the cache.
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

// ClearTokens removes the cached token set (logout).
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
