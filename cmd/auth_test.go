package cmd

import (
	"bytes"
	"encoding/json"
	"io"
	"maps"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/mathisarends/spoti/internal/config"
)

type fakeTokenServer struct{ calls int }

func newFakeSpotifyTokenServer(t *testing.T, answer response) *fakeTokenServer {
	t.Helper()
	f := &fakeTokenServer{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.calls++
		w.WriteHeader(answer.status)
		_, _ = io.WriteString(w, answer.body)
	}))
	t.Cleanup(srv.Close)
	t.Setenv("SPOTI_TOKEN_URL", srv.URL)
	return f
}

// consentSpy plays the browser: once the consent URL shows up on stderr, it
// follows the redirect back to the callback server.
type consentSpy struct {
	bytes.Buffer
	t       *testing.T
	respond url.Values
}

func (s *consentSpy) Write(p []byte) (int, error) {
	var line struct {
		ConsentURL string `json:"consent_url"`
	}
	if json.Unmarshal(p, &line) == nil && line.ConsentURL != "" {
		consent, err := url.Parse(line.ConsentURL)
		if err != nil {
			s.t.Error(err)
		}
		answer := url.Values{"state": {consent.Query().Get("state")}}
		maps.Copy(answer, s.respond)
		go func() {
			resp, err := http.Get(consent.Query().Get("redirect_uri") + "?" + answer.Encode())
			if err == nil {
				_ = resp.Body.Close()
			}
		}()
	}
	return s.Buffer.Write(p)
}

func login(t *testing.T, respond url.Values) (stdout, stderr string, code int) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()
	t.Setenv("SPOTI_REDIRECT_URI", "http://"+addr+"/callback")
	orig := openBrowser
	t.Cleanup(func() { openBrowser = orig })
	openBrowser = func(string) error { return nil }

	spy := &consentSpy{t: t, respond: respond}
	var out bytes.Buffer
	code = run([]string{"auth", "login", "--json"}, &out, spy)
	return out.String(), spy.String(), code
}

func TestAuthLoginReturnsTheSession(t *testing.T) {
	newFakeSpotify(t, contractRoutes())
	newFakeSpotifyTokenServer(t, response{200, `{"access_token":"new","refresh_token":"r","expires_in":3600,"scope":"x y"}`})

	stdout, stderr, code := login(t, url.Values{"code": {"abc"}})
	if code != 0 {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	data := decodeDocument(t, stdout)["data"].(map[string]any)
	want := map[string]any{"user": map[string]any{"type": "user", "uri": "spotify:user:me", "name": "Me"}, "scopes": []any{"x", "y"}}
	if !reflect.DeepEqual(data, want) {
		t.Errorf("data = %v", data)
	}
	decodeDocument(t, stderr)
}

func TestAuthLoginFailures(t *testing.T) {
	newFakeSpotify(t, nil)
	_, stderr, code := login(t, url.Values{"error": {"access_denied"}})
	if code != exitAuth || !strings.Contains(stderr, `"code":"login_failed"`) {
		t.Errorf("denied: code = %d, stderr = %q", code, stderr)
	}

	newFakeSpotify(t, nil)
	t.Setenv("SPOTI_TOKEN_URL", "http://127.0.0.1:1")
	_, stderr, code = login(t, url.Values{"code": {"abc"}})
	if code != exitNetwork || !strings.Contains(stderr, `"code":"network"`) {
		t.Errorf("offline: code = %d, stderr = %q", code, stderr)
	}

	newFakeSpotify(t, nil)
	t.Setenv("SPOTI_CLIENT_ID", "")
	if f, exit := runError(t, "auth", "login"); f.Code != codeNotConfigured || exit != exitAuth {
		t.Errorf("unconfigured: failure = %+v, exit = %d", f, exit)
	}
}

func TestAuthSetupKeepsOmittedValues(t *testing.T) {
	newFakeSpotify(t, nil)
	t.Setenv("SPOTI_CLIENT_ID", "")
	runData(t, "auth", "setup", "--client-id", "id", "--client-secret", "secret")
	runData(t, "auth", "setup", "--redirect-uri", "http://127.0.0.1:9/cb")

	app, err := config.LoadApp()
	want := config.App{ClientID: "id", ClientSecret: "secret", RedirectURI: "http://127.0.0.1:9/cb"}
	if err != nil || app != want {
		t.Errorf("app = %+v, %v", app, err)
	}
}

func TestAuthStatusAndLogout(t *testing.T) {
	newFakeSpotify(t, contractRoutes())
	if scopes := runData(t, "auth", "status")["scopes"]; !reflect.DeepEqual(scopes, []any{"a", "b"}) {
		t.Errorf("scopes = %v", scopes)
	}
	data := runData(t, "auth", "logout")
	if data["user"] != nil || !reflect.DeepEqual(data["scopes"], []any{}) {
		t.Errorf("logout = %v", data)
	}
	if f, _ := runError(t, "auth", "status"); f.Code != codeNotLoggedIn {
		t.Errorf("failure = %+v", f)
	}
}

func TestAuthSetupKeepsEnvironmentOutOfStorage(t *testing.T) {
	newFakeSpotify(t, nil)
	t.Setenv("SPOTI_CLIENT_SECRET", "env-secret")
	t.Setenv("SPOTI_REDIRECT_URI", "http://127.0.0.1:9/runtime")
	data := runData(t, "auth", "setup", "--redirect-uri", "http://127.0.0.1:8/stored")
	if data["redirect_uri"] != "http://127.0.0.1:9/runtime" {
		t.Fatalf("effective setup = %v", data)
	}
	stored, err := config.LoadStoredApp()
	if err != nil || stored != (config.App{RedirectURI: "http://127.0.0.1:8/stored"}) {
		t.Fatalf("stored = %+v, err = %v", stored, err)
	}
}

func TestAuthSetupRejectsInvalidRedirectBeforeSaving(t *testing.T) {
	newFakeSpotify(t, nil)
	runData(t, "auth", "setup", "--client-id", "original")
	before, err := config.LoadStoredApp()
	if err != nil {
		t.Fatal(err)
	}
	for _, uri := range []string{"%", "callback", "http://127.0.0.1:70000/cb", "https://127.0.0.1:9/cb"} {
		f, code := runError(t, "auth", "setup", "--client-id", "replacement", "--redirect-uri", uri)
		if f.Code != codeUsage || code != exitUsage {
			t.Fatalf("%s: %+v, %d", uri, f, code)
		}
	}
	if after, err := config.LoadStoredApp(); err != nil || after != before {
		t.Fatalf("stored = %+v, err = %v", after, err)
	}
}
