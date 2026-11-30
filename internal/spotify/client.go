package spotify

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/mathisarends/spoti/internal/config"
)

const (
	defaultBaseURL  = "https://api.spotify.com/v1"
	maxRetryWait    = 10 * time.Second
	maxRateRetries  = 2
	defaultRetryGap = time.Second
)

type Client struct {
	auth    *Authenticator
	http    *http.Client
	baseURL string
}

// NewClient builds a client for the Spotify Web API. SPOTI_API_BASE_URL
// overrides the default base URL, which is mainly useful for tests.
func NewClient(app config.App) *Client {
	baseURL := defaultBaseURL
	if v := os.Getenv("SPOTI_API_BASE_URL"); v != "" {
		baseURL = v
	}
	// A redirect can turn a mutation into a GET whose success says nothing about the mutation.
	httpClient := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return &Client{auth: NewAuthenticator(app), http: httpClient, baseURL: baseURL}
}

// APIError is returned for any non-2xx response from the Spotify Web API.
type APIError struct {
	StatusCode int
	Message    string
	Reason     string
	RetryAfter time.Duration
}

func (e *APIError) Error() string {
	base := fmt.Sprintf("spotify api error (%d): %s", e.StatusCode, e.Message)
	switch {
	case e.StatusCode == http.StatusUnauthorized:
		return base + " (run `spoti auth login`)"
	case e.IsPremiumRequired():
		return "Spotify Premium is required for playback control (" + base + ")"
	case e.IsNoActiveDevice():
		return "no active Spotify device: open Spotify on a device, or pass --device <name|id> (see `spoti device list`)"
	case e.IsQuotaExceeded():
		return base + " (Spotify API quota exceeded)"
	case e.StatusCode == http.StatusTooManyRequests && e.RetryAfter > 0:
		return fmt.Sprintf("%s (rate limited, retry after %s)", base, e.RetryAfter)
	}
	return base
}

func (e *APIError) IsQuotaExceeded() bool {
	return e.StatusCode == http.StatusTooManyRequests && e.Reason == "QUOTA_EXCEEDED"
}

func (e *APIError) IsNoActiveDevice() bool {
	return e.Reason == "NO_ACTIVE_DEVICE" ||
		(e.StatusCode == http.StatusNotFound && strings.Contains(strings.ToLower(e.Message), "no active device"))
}

func (e *APIError) IsPremiumRequired() bool {
	return e.Reason == "PREMIUM_REQUIRED" ||
		(e.StatusCode == http.StatusForbidden && strings.Contains(strings.ToLower(e.Message), "premium required"))
}

func (e *APIError) IsRestrictionViolated() bool {
	return e.StatusCode == http.StatusForbidden && strings.Contains(strings.ToLower(e.Message), "restriction")
}

// AuthError means no usable access token could be obtained.
type AuthError struct {
	Err error
}

func (e *AuthError) Error() string {
	return fmt.Sprintf("not logged in: run `spoti auth login` (%v)", e.Err)
}

func (e *AuthError) Unwrap() error { return e.Err }

func (c *Client) request(ctx context.Context, method, path string, query map[string]string, body, out any) error {
	token, err := c.auth.EnsureToken(ctx)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) || errors.Is(err, ErrInvalidGrant) {
			return &AuthError{Err: err}
		}
		return err
	}

	var payload []byte
	if body != nil {
		if payload, err = json.Marshal(body); err != nil {
			return err
		}
	}

	for attempt := 0; ; attempt++ {
		respBody, err := c.do(ctx, method, path, query, payload, token)
		var apiErr *APIError
		if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusTooManyRequests && !apiErr.IsQuotaExceeded() && attempt < maxRateRetries && apiErr.RetryAfter <= maxRetryWait {
			select {
			case <-time.After(apiErr.RetryAfter):
				continue
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		if err != nil {
			return err
		}
		if out == nil || len(respBody) == 0 {
			return nil
		}
		return json.Unmarshal(respBody, out)
	}
}

func (c *Client) do(ctx context.Context, method, path string, query map[string]string, payload []byte, token string) ([]byte, error) {
	var reqBody io.Reader
	if payload != nil {
		reqBody = bytes.NewReader(payload)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reqBody)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	q := req.URL.Query()
	for k, v := range query {
		if v != "" {
			q.Set(k, v)
		}
	}
	req.URL.RawQuery = q.Encode()

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, parseAPIError(resp, respBody)
	}
	return respBody, nil
}

func parseAPIError(resp *http.Response, body []byte) *APIError {
	var parsed struct {
		Error struct {
			Message string `json:"message"`
			Reason  string `json:"reason"`
		} `json:"error"`
	}
	_ = json.Unmarshal(body, &parsed)
	msg := parsed.Error.Message
	if msg == "" {
		msg = strings.TrimSpace(string(body))
	}
	if msg == "" {
		msg = http.StatusText(resp.StatusCode)
	}
	apiErr := &APIError{StatusCode: resp.StatusCode, Message: msg, Reason: parsed.Error.Reason}
	if resp.StatusCode == http.StatusTooManyRequests {
		if !apiErr.IsQuotaExceeded() {
			apiErr.RetryAfter = defaultRetryGap
		}
		if secs, err := strconv.Atoi(resp.Header.Get("Retry-After")); err == nil && secs >= 0 {
			apiErr.RetryAfter = time.Duration(secs) * time.Second
		}
	}
	return apiErr
}

func (c *Client) get(ctx context.Context, path string, query map[string]string, out any) error {
	return c.request(ctx, http.MethodGet, path, query, nil, out)
}

func (c *Client) post(ctx context.Context, path string, query map[string]string, body any) error {
	return c.request(ctx, http.MethodPost, path, query, body, nil)
}

func (c *Client) put(ctx context.Context, path string, query map[string]string, body any) error {
	return c.request(ctx, http.MethodPut, path, query, body, nil)
}

func (c *Client) delete(ctx context.Context, path string, query map[string]string, body any) error {
	return c.request(ctx, http.MethodDelete, path, query, body, nil)
}
