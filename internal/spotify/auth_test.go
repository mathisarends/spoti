package spotify

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/mathisarends/spoti/internal/config"
)

func TestEnsureTokenReturnsCachedWhenValid(t *testing.T) {
	t.Setenv("SPOTI_CONFIG_DIR", t.TempDir())
	t.Setenv("SPOTI_TOKEN_URL", "http://unused.invalid")
	if err := config.SaveTokens(config.Tokens{
		AccessToken: "cached-token",
		ExpiresAt:   time.Now().Add(time.Hour).Unix(),
	}); err != nil {
		t.Fatalf("SaveTokens() error = %v", err)
	}

	auth := NewAuthenticator(config.App{ClientID: "id"})
	token, err := auth.EnsureToken(context.Background())
	if err != nil {
		t.Fatalf("EnsureToken() error = %v", err)
	}
	if token != "cached-token" {
		t.Errorf("EnsureToken() = %q, want %q", token, "cached-token")
	}
}

func TestEnsureTokenRefreshesWhenExpired(t *testing.T) {
	t.Setenv("SPOTI_CONFIG_DIR", t.TempDir())

	tokenSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Fatalf("ParseForm: %v", err)
		}
		if r.PostForm.Get("grant_type") != "refresh_token" || r.PostForm.Get("refresh_token") != "old-refresh" {
			t.Errorf("unexpected refresh form: %v", r.PostForm)
		}
		writeJSON(t, w, map[string]any{
			"access_token": "new-access",
			"expires_in":   3600,
		})
	}))
	t.Cleanup(tokenSrv.Close)
	t.Setenv("SPOTI_TOKEN_URL", tokenSrv.URL)

	if err := config.SaveTokens(config.Tokens{
		AccessToken:  "old-access",
		RefreshToken: "old-refresh",
		ExpiresAt:    time.Now().Add(-time.Hour).Unix(),
	}); err != nil {
		t.Fatalf("SaveTokens() error = %v", err)
	}

	auth := NewAuthenticator(config.App{ClientID: "id"})
	token, err := auth.EnsureToken(context.Background())
	if err != nil {
		t.Fatalf("EnsureToken() error = %v", err)
	}
	if token != "new-access" {
		t.Errorf("EnsureToken() = %q, want %q", token, "new-access")
	}

	saved, err := config.LoadTokens()
	if err != nil {
		t.Fatalf("LoadTokens() error = %v", err)
	}
	if saved.RefreshToken != "old-refresh" {
		t.Errorf("saved RefreshToken = %q, want the original refresh token preserved", saved.RefreshToken)
	}
}

func TestRequestTokenFailsOnNonOKStatus(t *testing.T) {
	t.Setenv("SPOTI_CONFIG_DIR", t.TempDir())

	tokenSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "invalid_grant", http.StatusBadRequest)
	}))
	t.Cleanup(tokenSrv.Close)
	t.Setenv("SPOTI_TOKEN_URL", tokenSrv.URL)

	if err := config.SaveTokens(config.Tokens{
		RefreshToken: "old-refresh",
		ExpiresAt:    time.Now().Add(-time.Hour).Unix(),
	}); err != nil {
		t.Fatalf("SaveTokens() error = %v", err)
	}

	auth := NewAuthenticator(config.App{ClientID: "id"})
	if _, err := auth.EnsureToken(context.Background()); err == nil {
		t.Error("EnsureToken() error = nil, want error on non-200 token response")
	}
}

func TestLoginFullFlow(t *testing.T) {
	t.Setenv("SPOTI_CONFIG_DIR", t.TempDir())

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("net.Listen() error = %v", err)
	}
	redirectAddr := ln.Addr().String()
	if err := ln.Close(); err != nil {
		t.Fatalf("close listener: %v", err)
	}

	tokenSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Fatalf("ParseForm: %v", err)
		}
		if r.PostForm.Get("grant_type") != "authorization_code" || r.PostForm.Get("code") != "test-auth-code" {
			t.Errorf("unexpected token form: %v", r.PostForm)
		}
		if r.PostForm.Get("code_verifier") == "" {
			t.Error("code_verifier missing from token request")
		}
		writeJSON(t, w, map[string]any{
			"access_token":  "final-access",
			"refresh_token": "final-refresh",
			"expires_in":    3600,
			"scope":         "user-read-email",
		})
	}))
	t.Cleanup(tokenSrv.Close)
	t.Setenv("SPOTI_TOKEN_URL", tokenSrv.URL)

	orig := openBrowser
	t.Cleanup(func() { openBrowser = orig })
	openBrowser = func(consentURL string) error {
		u, err := url.Parse(consentURL)
		if err != nil {
			t.Fatalf("parse consent URL: %v", err)
		}
		state := u.Query().Get("state")
		go func() {
			callback := "http://" + redirectAddr + "/callback?code=test-auth-code&state=" + url.QueryEscape(state)
			resp, err := http.Get(callback)
			if err != nil {
				t.Errorf("GET callback: %v", err)
				return
			}
			_ = resp.Body.Close()
		}()
		return nil
	}

	app := config.App{ClientID: "client-id", RedirectURI: "http://" + redirectAddr + "/callback"}
	auth := NewAuthenticator(app)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	tokens, err := auth.Login(ctx)
	if err != nil {
		t.Fatalf("Login() error = %v", err)
	}
	if tokens.AccessToken != "final-access" || tokens.RefreshToken != "final-refresh" {
		t.Errorf("Login() = %+v", tokens)
	}
}

func TestLoginFailsOnInvalidRedirectURI(t *testing.T) {
	t.Setenv("SPOTI_CONFIG_DIR", t.TempDir())
	app := config.App{ClientID: "client-id", RedirectURI: "://not-a-url"}
	auth := NewAuthenticator(app)

	if _, err := auth.Login(context.Background()); err == nil {
		t.Error("Login() error = nil, want error for invalid redirect URI")
	}
}

func TestRequestTokenRejectsInvalidJSON(t *testing.T) {
	t.Setenv("SPOTI_CONFIG_DIR", t.TempDir())

	tokenSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("not json"))
	}))
	t.Cleanup(tokenSrv.Close)
	t.Setenv("SPOTI_TOKEN_URL", tokenSrv.URL)

	auth := NewAuthenticator(config.App{ClientID: "id"})
	_, err := auth.requestToken(context.Background(), url.Values{"grant_type": {"client_credentials"}})
	if err == nil {
		t.Error("requestToken() error = nil, want JSON decode error")
	}
}

func TestLogoutDuringRefresh(t *testing.T) {
	t.Setenv("SPOTI_CONFIG_DIR", t.TempDir())
	entered, release := make(chan struct{}), make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(entered)
		<-release
		writeJSON(t, w, map[string]any{"access_token": "new", "expires_in": 3600})
	}))
	defer srv.Close()
	t.Setenv("SPOTI_TOKEN_URL", srv.URL)
	if err := config.SaveTokens(config.Tokens{RefreshToken: "old"}); err != nil {
		t.Fatal(err)
	}
	refreshDone, logoutDone := make(chan error, 1), make(chan error, 1)
	go func() { _, err := NewAuthenticator(config.App{}).EnsureToken(context.Background()); refreshDone <- err }()
	<-entered
	go func() { logoutDone <- config.ClearTokens() }()
	close(release)
	if err := <-refreshDone; err != nil {
		t.Fatal(err)
	}
	if err := <-logoutDone; err != nil {
		t.Fatal(err)
	}
	if _, err := config.LoadTokens(); !os.IsNotExist(err) {
		t.Fatalf("cached session after logout: %v", err)
	}
}
