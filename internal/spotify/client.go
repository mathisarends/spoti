package spotify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/mathisarends/spoti/internal/config"
)

const defaultBaseURL = "https://api.spotify.com/v1"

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
	return &Client{auth: NewAuthenticator(app), http: http.DefaultClient, baseURL: baseURL}
}

// APIError is returned for any non-2xx response from the Spotify Web API.
type APIError struct {
	StatusCode int
	Message    string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("spotify api error (%d): %s", e.StatusCode, e.Message)
}

func (c *Client) request(ctx context.Context, method, path string, query map[string]string, body, out any) error {
	token, err := c.auth.EnsureToken(ctx)
	if err != nil {
		return fmt.Errorf("not logged in: run `spoti auth login` (%w)", err)
	}

	var reqBody io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reqBody = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reqBody)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	if body != nil {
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
		return err
	}
	defer func() { _ = resp.Body.Close() }()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if resp.StatusCode >= 400 {
		var apiErr struct {
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		_ = json.Unmarshal(respBody, &apiErr)
		msg := apiErr.Error.Message
		if msg == "" {
			msg = string(respBody)
		}
		return &APIError{StatusCode: resp.StatusCode, Message: msg}
	}

	if out == nil || len(respBody) == 0 {
		return nil
	}
	return json.Unmarshal(respBody, out)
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
