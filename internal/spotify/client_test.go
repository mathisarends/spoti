package spotify

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/mathisarends/spoti/internal/config"
)

// newTestClient starts a fake Spotify API server and returns a Client
// pointed at it, backed by an always-valid cached token.
func newTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	t.Setenv("SPOTI_CONFIG_DIR", t.TempDir())
	t.Setenv("SPOTI_API_BASE_URL", srv.URL)
	if err := config.SaveTokens(config.Tokens{
		AccessToken: "test-access-token",
		ExpiresAt:   time.Now().Add(time.Hour).Unix(),
	}); err != nil {
		t.Fatalf("SaveTokens() error = %v", err)
	}

	return NewClient(config.App{ClientID: "client-id", RedirectURI: "http://127.0.0.1/callback"})
}

func writeJSON(t *testing.T, w http.ResponseWriter, v any) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		t.Fatalf("encode response: %v", err)
	}
}

func TestClientGetDecodesResponse(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/tracks/abc" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-access-token" {
			t.Errorf("Authorization header = %q", got)
		}
		writeJSON(t, w, Track{ID: "abc", Name: "A Song"})
	})

	track, err := client.GetTrack(context.Background(), "abc")
	if err != nil {
		t.Fatalf("GetTrack() error = %v", err)
	}
	if track.ID != "abc" || track.Name != "A Song" {
		t.Errorf("GetTrack() = %+v", track)
	}
}

func TestClientSendsQueryParams(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("limit"); got != "5" {
			t.Errorf("limit query param = %q, want %q", got, "5")
		}
		if got := r.URL.Query().Get("offset"); got != "10" {
			t.Errorf("offset query param = %q, want %q", got, "10")
		}
		writeJSON(t, w, Paging[SavedItem]{})
	})

	if _, err := client.SavedItems(context.Background(), "track", 5, 10); err != nil {
		t.Fatalf("SavedItems() error = %v", err)
	}
}

func TestClientOmitsEmptyQueryParams(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if _, ok := r.URL.Query()["device_id"]; ok {
			t.Errorf("expected device_id to be omitted, got %q", r.URL.Query().Get("device_id"))
		}
		w.WriteHeader(http.StatusOK)
	})

	if err := client.Pause(context.Background(), ""); err != nil {
		t.Fatalf("Pause() error = %v", err)
	}
}

func TestClientSendsJSONBody(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Content-Type"); got != "application/json" {
			t.Errorf("Content-Type = %q", got)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		if body["context_uri"] != "spotify:album:xyz" {
			t.Errorf("body = %+v", body)
		}
		w.WriteHeader(http.StatusOK)
	})

	err := client.Play(context.Background(), PlayOptions{ContextURI: "spotify:album:xyz"})
	if err != nil {
		t.Fatalf("Play() error = %v", err)
	}
}

func TestClientReturnsAPIErrorWithMessage(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":{"message":"not found"}}`))
	})

	_, err := client.GetTrack(context.Background(), "missing")
	if err == nil {
		t.Fatal("GetTrack() error = nil, want error")
	}
	apiErr, ok := err.(*APIError)
	if !ok {
		t.Fatalf("error type = %T, want *APIError", err)
	}
	if apiErr.StatusCode != http.StatusNotFound || apiErr.Message != "not found" {
		t.Errorf("APIError = %+v", apiErr)
	}
	if apiErr.Error() == "" {
		t.Error("APIError.Error() returned empty string")
	}
}

func TestClientReturnsAPIErrorWithRawBodyFallback(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("boom"))
	})

	_, err := client.GetTrack(context.Background(), "x")
	apiErr, ok := err.(*APIError)
	if !ok {
		t.Fatalf("error type = %T, want *APIError", err)
	}
	if apiErr.Message != "boom" {
		t.Errorf("Message = %q, want %q", apiErr.Message, "boom")
	}
}

func TestClientErrorsWhenNotLoggedIn(t *testing.T) {
	t.Setenv("SPOTI_CONFIG_DIR", t.TempDir())
	client := NewClient(config.App{ClientID: "client-id"})

	_, err := client.GetTrack(context.Background(), "x")
	if err == nil {
		t.Fatal("GetTrack() error = nil, want error when no tokens are cached")
	}
}

func TestClientRetriesRateLimitedRequests(t *testing.T) {
	calls := 0
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls == 1 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		writeJSON(t, w, Track{ID: "abc"})
	})

	track, err := client.GetTrack(context.Background(), "abc")
	if err != nil || track.ID != "abc" || calls != 2 {
		t.Errorf("GetTrack() = %+v, %v after %d calls", track, err, calls)
	}
}

func TestAPIErrorHints(t *testing.T) {
	tests := []struct {
		err  APIError
		want string
	}{
		{APIError{StatusCode: 404, Message: "Player command failed: No active device found", Reason: "NO_ACTIVE_DEVICE"}, "spoti device list"},
		{APIError{StatusCode: 403, Message: "Player command failed: Premium required", Reason: "PREMIUM_REQUIRED"}, "Premium"},
		{APIError{StatusCode: 401, Message: "The access token expired"}, "spoti auth login"},
	}
	for _, tt := range tests {
		if got := tt.err.Error(); !strings.Contains(got, tt.want) {
			t.Errorf("Error() = %q, want it to contain %q", got, tt.want)
		}
	}
}
