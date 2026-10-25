package cmd

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/mathisarends/spoti/internal/config"
	"github.com/mathisarends/spoti/internal/spotify"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

func writeJSONFixture(t *testing.T, w http.ResponseWriter, v any) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		t.Fatalf("encode response: %v", err)
	}
}

func decodeJSONFixture(t *testing.T, r *http.Request, v any) {
	t.Helper()
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		t.Fatalf("decode request body: %v", err)
	}
}

// newFakeClient starts a fake Spotify API server and points a real
// *spotify.Client at it, backed by an always-valid cached token.
func newFakeClient(t *testing.T, handler http.HandlerFunc) *spotify.Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	t.Setenv("SPOTI_CONFIG_DIR", t.TempDir())
	t.Setenv("SPOTI_API_BASE_URL", srv.URL)
	t.Setenv("SPOTI_DEVICE", "")
	if err := config.SaveTokens(config.Tokens{
		AccessToken: "test-access-token",
		ExpiresAt:   time.Now().Add(time.Hour).Unix(),
	}); err != nil {
		t.Fatalf("SaveTokens() error = %v", err)
	}

	return spotify.NewClient(config.App{ClientID: "client-id", RedirectURI: "http://127.0.0.1/callback"})
}

// withClient overrides newClient for the duration of the test.
func withClient(t *testing.T, c *spotify.Client) {
	t.Helper()
	orig := newClient
	t.Cleanup(func() { newClient = orig })
	newClient = func() (*spotify.Client, error) { return c, nil }
}

// execute runs the root command with the given args and returns everything
// written to its combined stdout/stderr. Flags are reset to their defaults
// first since pflag values otherwise persist across Execute() calls.
func execute(t *testing.T, args ...string) (string, error) {
	t.Helper()
	resetFlags(rootCmd)

	buf := &bytes.Buffer{}
	rootCmd.SetOut(buf)
	rootCmd.SetErr(buf)
	rootCmd.SetArgs(args)
	err := rootCmd.Execute()
	return buf.String(), err
}

// runCLI goes through run, like the real binary, and reports the exit code
// with stdout and stderr captured separately.
func runCLI(t *testing.T, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	resetFlags(rootCmd)

	outBuf, errBuf := &bytes.Buffer{}, &bytes.Buffer{}
	rootCmd.SetOut(outBuf)
	rootCmd.SetErr(errBuf)
	t.Cleanup(func() {
		rootCmd.SetOut(nil)
		rootCmd.SetErr(nil)
	})
	code = run(args)
	return outBuf.String(), errBuf.String(), code
}

func resetFlags(c *cobra.Command) {
	c.Flags().VisitAll(func(f *pflag.Flag) {
		_ = f.Value.Set(f.DefValue)
		f.Changed = false
	})
	for _, sub := range c.Commands() {
		resetFlags(sub)
	}
}
