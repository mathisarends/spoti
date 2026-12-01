package spotify

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/mathisarends/spoti/internal/config"
)

const (
	defaultAuthURL  = "https://accounts.spotify.com/authorize"
	defaultTokenURL = "https://accounts.spotify.com/api/token"
)

// authURL and tokenURL are overridable via SPOTI_AUTHORIZE_URL / SPOTI_TOKEN_URL, mainly for tests.
func authURL() string {
	if v := os.Getenv("SPOTI_AUTHORIZE_URL"); v != "" {
		return v
	}
	return defaultAuthURL
}

func tokenURL() string {
	if v := os.Getenv("SPOTI_TOKEN_URL"); v != "" {
		return v
	}
	return defaultTokenURL
}

type Authenticator struct {
	App config.App
}

func NewAuthenticator(app config.App) *Authenticator {
	return &Authenticator{App: app}
}

func (a *Authenticator) EnsureToken(ctx context.Context) (string, error) {
	tokens, err := config.LoadTokens()
	if err != nil {
		return "", err
	}
	if time.Now().Unix() < tokens.ExpiresAt-60 {
		return tokens.AccessToken, nil
	}
	refreshed, err := config.UpdateTokens(ctx, func(current config.Tokens) (config.Tokens, error) {
		if time.Now().Unix() < current.ExpiresAt-60 {
			return current, nil
		}
		return a.refresh(ctx, current.RefreshToken)
	})
	if err != nil {
		return "", err
	}
	return refreshed.AccessToken, nil
}

// ParseRedirectURI checks that the local HTTP callback server can use the URI.
func ParseRedirectURI(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return nil, err
	}
	port, err := strconv.ParseUint(u.Port(), 10, 16)
	if u.Scheme != "http" || u.User != nil || u.Fragment != "" || err != nil || port == 0 ||
		(u.Hostname() != "localhost" && !net.ParseIP(u.Hostname()).IsLoopback()) {
		return nil, errors.New("expected an HTTP loopback address with a port, such as http://127.0.0.1:8888/callback")
	}
	return u, nil
}

// Login hands the consent URL to present and waits for the browser redirect.
func (a *Authenticator) Login(ctx context.Context, present func(consentURL string)) (config.Tokens, error) {
	pair, err := newPKCEPair()
	if err != nil {
		return config.Tokens{}, err
	}
	state, err := randomState()
	if err != nil {
		return config.Tokens{}, err
	}

	redirect, err := ParseRedirectURI(a.App.RedirectURI)
	if err != nil {
		return config.Tokens{}, fmt.Errorf("invalid redirect URI: %w", err)
	}

	codeCh := make(chan string, 1)
	errCh := make(chan error, 1)
	srv := newCallbackServer(redirect, state, codeCh, errCh)
	if err := srv.Start(); err != nil {
		return config.Tokens{}, err
	}
	defer srv.Shutdown(ctx)

	q := url.Values{
		"client_id":             {a.App.ClientID},
		"response_type":         {"code"},
		"redirect_uri":          {a.App.RedirectURI},
		"state":                 {state},
		"scope":                 {strings.Join(Scopes, " ")},
		"code_challenge_method": {"S256"},
		"code_challenge":        {pair.Challenge},
	}
	consentURL := authURL() + "?" + q.Encode()

	present(consentURL)

	select {
	case code := <-codeCh:
		return a.exchangeCode(ctx, code, pair.Verifier)
	case err := <-errCh:
		return config.Tokens{}, err
	case <-ctx.Done():
		return config.Tokens{}, ctx.Err()
	}
}

func (a *Authenticator) exchangeCode(ctx context.Context, code, verifier string) (config.Tokens, error) {
	form := url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"redirect_uri":  {a.App.RedirectURI},
		"client_id":     {a.App.ClientID},
		"code_verifier": {verifier},
	}
	tokens, err := a.requestToken(ctx, form)
	if err != nil {
		return tokens, err
	}
	if err := config.SaveTokens(tokens); err != nil {
		return tokens, err
	}
	return tokens, nil
}

func (a *Authenticator) refresh(ctx context.Context, refreshToken string) (config.Tokens, error) {
	form := url.Values{
		"grant_type":    {"refresh_token"},
		"refresh_token": {refreshToken},
		"client_id":     {a.App.ClientID},
	}
	tokens, err := a.requestToken(ctx, form)
	if err != nil {
		return tokens, err
	}
	if tokens.RefreshToken == "" {
		tokens.RefreshToken = refreshToken
	}
	return tokens, nil
}

var ErrInvalidGrant = errors.New("Spotify authorization grant expired or revoked")

func (a *Authenticator) requestToken(ctx context.Context, form url.Values) (config.Tokens, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURL(), strings.NewReader(form.Encode()))
	if err != nil {
		return config.Tokens{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if a.App.ClientSecret != "" {
		req.SetBasicAuth(a.App.ClientID, a.App.ClientSecret)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return config.Tokens{}, &NetworkError{Err: err}
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return config.Tokens{}, &NetworkError{Err: err}
	}
	if resp.StatusCode != http.StatusOK {
		var failure struct{ Error string }
		if resp.StatusCode == http.StatusBadRequest && json.Unmarshal(body, &failure) == nil && failure.Error == "invalid_grant" {
			return config.Tokens{}, ErrInvalidGrant
		}
		return config.Tokens{}, &APIError{StatusCode: resp.StatusCode, Message: "token request failed: " + strings.TrimSpace(string(body))}
	}

	var raw struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    int64  `json:"expires_in"`
		Scope        string `json:"scope"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return config.Tokens{}, err
	}

	tokens := config.Tokens{
		AccessToken:  raw.AccessToken,
		RefreshToken: raw.RefreshToken,
		ExpiresAt:    time.Now().Unix() + raw.ExpiresIn,
		Scope:        raw.Scope,
	}
	return tokens, nil
}
