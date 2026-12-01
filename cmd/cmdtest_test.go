package cmd

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/mathisarends/spoti/internal/config"
	"github.com/mathisarends/spoti/internal/spotify"
)

const (
	trackURI    = "spotify:track:4u7EnebtmKWzUH433cf5Qv"
	trackURI2   = "spotify:track:3n3Ppam7vgaVa1iaRUc9Lp"
	episodeURI  = "spotify:episode:512ojhOuo1ktJprKbVcKyQ"
	albumURI    = "spotify:album:4LH4d3cOWNNsVw41Gqt2kv"
	artistURI   = "spotify:artist:0OdUWJ0sBjDrqHygGUXeCF"
	showURI     = "spotify:show:38bS44xjbVVZ3No3ByF1dJ"
	playlistURI = "spotify:playlist:37i9dQZF1DXcBWIGoYBM5M"
	playlistID  = "37i9dQZF1DXcBWIGoYBM5M"
	deviceID    = "0d1841b0976bae2a3a310dd74c0f3df354899bc8"

	trackJSON    = `{"id":"4u7EnebtmKWzUH433cf5Qv","type":"track","name":"Song","uri":"` + trackURI + `","duration_ms":1000,"artists":[{"id":"0OdUWJ0sBjDrqHygGUXeCF","name":"Artist"}],"album":{"id":"4LH4d3cOWNNsVw41Gqt2kv","name":"Album","release_date":"1975"}}`
	episodeJSON  = `{"id":"512ojhOuo1ktJprKbVcKyQ","type":"episode","name":"Pilot","show":{"id":"38bS44xjbVVZ3No3ByF1dJ","name":"Pod"}}`
	albumJSON    = `{"id":"4LH4d3cOWNNsVw41Gqt2kv","name":"Album","artists":[]}`
	artistJSON   = `{"id":"0OdUWJ0sBjDrqHygGUXeCF","name":"Artist"}`
	showJSON     = `{"id":"38bS44xjbVVZ3No3ByF1dJ","name":"Pod"}`
	playlistJSON = `{"id":"` + playlistID + `","name":"Road Trip","public":false,"owner":{"id":"me","display_name":"Me"},"items":{"total":2}}`
	deviceJSON   = `{"id":"` + deviceID + `","name":"Kitchen","type":"Speaker","is_active":true,"volume_percent":50}`
	playingJSON  = `{"is_playing":true,"progress_ms":500,"item":` + trackJSON + `,"device":` + deviceJSON + `,"shuffle_state":false,"repeat_state":"off","context":{"uri":"` + albumURI + `"}}`
)

type call struct {
	Method, Path string
	Query        map[string]string
	Body         string
}

func (c call) String() string { return c.Method + " " + c.Path }

type response struct {
	status int
	body   string
}

// fakeSpotify answers "METHOD /path" routes, falls back to 204 for unrouted
// mutations, and records every call.
type fakeSpotify struct {
	t      *testing.T
	routes map[string]response
	calls  []call
	mu     sync.Mutex
}

func newFakeSpotify(t *testing.T, routes map[string]response) *fakeSpotify {
	t.Helper()
	f := &fakeSpotify{t: t, routes: routes}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)

	t.Setenv("SPOTI_CONFIG_DIR", t.TempDir())
	t.Setenv("SPOTI_API_BASE_URL", srv.URL)
	t.Setenv("SPOTI_CLIENT_ID", "client-id")
	saveTokens(t, time.Hour)
	return f
}

func saveTokens(t *testing.T, lifetime time.Duration) {
	t.Helper()
	if err := config.SaveTokens(config.Tokens{AccessToken: "token", ExpiresAt: time.Now().Add(lifetime).Unix(), Scope: "a b"}); err != nil {
		t.Fatalf("SaveTokens() error = %v", err)
	}
}

func (f *fakeSpotify) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	body, _ := io.ReadAll(r.Body)
	query := map[string]string{}
	for key := range r.URL.Query() {
		query[key] = r.URL.Query().Get(key)
	}
	f.calls = append(f.calls, call{r.Method, r.URL.Path, query, string(body)})

	answer, ok := f.routes[r.Method+" "+r.URL.Path]
	if !ok {
		if r.Method == http.MethodGet {
			f.t.Errorf("unexpected request: %s %s", r.Method, r.URL)
		}
		answer = response{status: http.StatusNoContent}
	}
	if answer.status == 0 {
		answer.status = http.StatusOK
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Retry-After", "0")
	w.WriteHeader(answer.status)
	_, _ = io.WriteString(w, answer.body)
}

func (f *fakeSpotify) mutations() []call {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []call
	for _, c := range f.calls {
		if c.Method != http.MethodGet {
			out = append(out, c)
		}
	}
	return out
}

func apiError(status int, message string) response {
	return response{status, `{"error":{"message":"` + message + `"}}`}
}

func runCLI(args ...string) (stdout, stderr string, code int) {
	var out, errOut bytes.Buffer
	code = run(args, &out, &errOut)
	return out.String(), errOut.String(), code
}

// runData runs a command that must succeed and decodes its JSON data.
func runData(t *testing.T, args ...string) map[string]any {
	t.Helper()
	stdout, stderr, code := runCLI(append(args, "--json")...)
	if code != 0 || stderr != "" {
		t.Fatalf("%v: code = %d, stderr = %q", args, code, stderr)
	}
	doc := decodeDocument(t, stdout)
	data, ok := doc["data"].(map[string]any)
	if !ok || doc["ok"] != true || len(doc) != 2 {
		t.Fatalf("%v: envelope = %v", args, doc)
	}
	return data
}

// runError runs a command that must fail and decodes its JSON error.
func runError(t *testing.T, args ...string) (failure, int) {
	t.Helper()
	stdout, stderr, code := runCLI(append(args, "--json")...)
	if code == 0 || stdout != "" {
		t.Fatalf("%v: code = %d, stdout = %q", args, code, stdout)
	}
	doc := decodeDocument(t, stderr)
	fields, ok := doc["error"].(map[string]any)
	expected := 4
	if _, present := fields["unconfirmed"]; present {
		expected++
	}
	if !ok || doc["ok"] != false || len(doc) != 2 || len(fields) != expected {
		t.Fatalf("%v: envelope = %v", args, doc)
	}
	if _, isList := fields["applied"].([]any); !isList {
		t.Fatalf("%v: applied = %v, want a list", args, fields["applied"])
	}
	var parsed struct{ Error failure }
	if err := json.Unmarshal([]byte(stderr), &parsed); err != nil {
		t.Fatal(err)
	}
	return parsed.Error, code
}

func decodeDocument(t *testing.T, text string) map[string]any {
	t.Helper()
	if strings.Count(text, "\n") != 1 || !strings.HasSuffix(text, "\n") {
		t.Fatalf("want exactly one line, got %q", text)
	}
	var doc map[string]any
	if err := json.Unmarshal([]byte(text), &doc); err != nil {
		t.Fatalf("not JSON: %q (%v)", text, err)
	}
	return doc
}

func withClientError(t *testing.T, err error) {
	t.Helper()
	orig := newClient
	t.Cleanup(func() { newClient = orig })
	newClient = func() (*spotify.Client, error) { return nil, err }
}
