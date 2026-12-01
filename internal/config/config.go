package config

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/gofrs/flock"
	"os"
	"path/filepath"
	"time"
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

func LoadStoredApp() (App, error) {
	app := App{RedirectURI: defaultRedirectURI}

	dir, err := Dir()
	if err != nil {
		return app, err
	}
	data, err := os.ReadFile(filepath.Join(dir, configFile))
	if errors.Is(err, os.ErrNotExist) {
		return app, nil
	}
	if err != nil {
		return app, err
	}
	err = json.Unmarshal(data, &app)
	return app, err
}

func LoadApp() (App, error) {
	app, err := LoadStoredApp()
	if err != nil {
		return app, err
	}
	app = app.WithEnvironment()
	if app.ClientID == "" {
		return app, ErrNoClientID
	}
	return app, nil
}

func (app App) WithEnvironment() App {
	if v := os.Getenv("SPOTI_CLIENT_ID"); v != "" {
		app.ClientID = v
	}
	if v := os.Getenv("SPOTI_CLIENT_SECRET"); v != "" {
		app.ClientSecret = v
	}
	if v := os.Getenv("SPOTI_REDIRECT_URI"); v != "" {
		app.RedirectURI = v
	}

	return app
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

// UpdateTokens serializes read/refresh/write against login and logout across processes.
func UpdateTokens(ctx context.Context, update func(Tokens) (Tokens, error)) (Tokens, error) {
	var result Tokens
	err := withTokenLock(ctx, func(path string) error {
		current, err := LoadTokens()
		if err != nil {
			return err
		}
		result, err = update(current)
		if err != nil || current == result {
			return err
		}
		return writeTokens(path, result)
	})
	return result, err
}

func withTokenLock(ctx context.Context, action func(string) error) error {
	dir, err := Dir()
	if err != nil {
		return err
	}
	path := filepath.Join(dir, tokenFile)
	lock := flock.New(path + ".lock")
	ok, err := lock.TryLockContext(ctx, 25*time.Millisecond)
	if err != nil {
		return err
	}
	if !ok {
		return ctx.Err()
	}
	defer func() { _ = lock.Unlock() }()
	return action(path)
}

func SaveTokens(t Tokens) error {
	return withTokenLock(context.Background(), func(path string) error { return writeTokens(path, t) })
}

func writeTokens(path string, t Tokens) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".tokens-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = json.NewEncoder(f).Encode(t)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}

func ClearTokens() error {
	return withTokenLock(context.Background(), func(path string) error {
		err := os.Remove(path)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	})
}
