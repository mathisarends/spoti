package cmd

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/mathisarends/spoti/internal/spotify"
)

func TestRunExitCodes(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		status   int
		body     string
		wantCode int
	}{
		{"success", []string{"device", "list"}, http.StatusOK, `{"devices":[]}`, 0},
		{"unknown command", []string{"plya"}, 0, "", exitUsage},
		{"unknown subcommand", []string{"device", "lst"}, 0, "", exitUsage},
		{"missing argument", []string{"queue", "add"}, 0, "", exitUsage},
		{"invalid value", []string{"volume", "loud"}, 0, "", exitUsage},
		{"unauthorized", []string{"device", "list"}, http.StatusUnauthorized, `{"error":{"status":401,"message":"expired"}}`, exitAuth},
		{"api failure", []string{"next"}, http.StatusForbidden, `{"error":{"status":403,"message":"Player command failed: Premium required","reason":"PREMIUM_REQUIRED"}}`, exitFailure},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
				if tt.status == 0 {
					t.Error("API should not be called")
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			})
			withClient(t, client)

			_, stderr, code := runCLI(t, tt.args...)
			if code != tt.wantCode {
				t.Errorf("exit code = %d, want %d (stderr %q)", code, tt.wantCode, stderr)
			}
			if code != 0 && !strings.HasPrefix(stderr, "error: ") {
				t.Errorf("stderr = %q, want an error line", stderr)
			}
		})
	}
}

func TestRunUsageErrorPointsToHelp(t *testing.T) {
	withClient(t, newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {}))

	_, stderr, _ := runCLI(t, "device", "lst")
	if !strings.Contains(stderr, "did you mean list?") || !strings.Contains(stderr, "Run 'spoti device --help' for usage.") {
		t.Errorf("stderr = %q", stderr)
	}
}

func TestRunJSONError(t *testing.T) {
	withClient(t, newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":{"status":404,"message":"Player command failed: No active device found","reason":"NO_ACTIVE_DEVICE"}}`))
	}))

	stdout, stderr, code := runCLI(t, "next", "--json")
	if stdout != "" {
		t.Errorf("stdout = %q, want nothing on failure", stdout)
	}
	var got struct {
		OK    bool `json:"ok"`
		Error struct {
			Message  string `json:"message"`
			ExitCode int    `json:"exit_code"`
			Reason   string `json:"reason"`
			Status   int    `json:"status"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(stderr), &got); err != nil {
		t.Fatalf("stderr is not JSON: %v (%q)", err, stderr)
	}
	if got.OK || got.Error.Reason != "no_active_device" || got.Error.Status != 404 || got.Error.ExitCode != code || code != exitFailure {
		t.Errorf("error = %+v, code = %d", got, code)
	}
	if !strings.Contains(got.Error.Message, "--device") {
		t.Errorf("message = %q, want a hint about --device", got.Error.Message)
	}
}

func TestRunJSONResult(t *testing.T) {
	withClient(t, newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))

	stdout, _, code := runCLI(t, "next", "--json")
	var got map[string]any
	if err := json.Unmarshal([]byte(stdout), &got); err != nil || code != 0 {
		t.Fatalf("stdout = %q, code = %d, err = %v", stdout, code, err)
	}
	if got["ok"] != true || got["message"] == "" {
		t.Errorf("result = %+v", got)
	}
}

func TestQuietSuppressesConfirmation(t *testing.T) {
	withClient(t, newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))

	stdout, _, code := runCLI(t, "next", "-q")
	if stdout != "" || code != 0 {
		t.Errorf("stdout = %q, code = %d", stdout, code)
	}
}

func TestProtectNegativeValues(t *testing.T) {
	tests := []struct {
		args, want []string
	}{
		{[]string{"volume", "-10"}, []string{"volume", "--", "-10"}},
		{[]string{"--json", "seek", "-15s", "--device", "x"}, []string{"--json", "seek", "--device", "x", "--", "-15s"}},
		{[]string{"vol", "+5"}, []string{"vol", "+5"}},
		{[]string{"play", "-1"}, []string{"play", "-1"}},
		{[]string{"volume", "--", "-3"}, []string{"volume", "--", "-3"}},
	}
	for _, tt := range tests {
		if got := protectNegativeValues(tt.args); !slices.Equal(got, tt.want) {
			t.Errorf("protectNegativeValues(%v) = %v, want %v", tt.args, got, tt.want)
		}
	}
}

func TestRelativeVolumeThroughRun(t *testing.T) {
	var gotVolume string
	withClient(t, newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			writeJSONFixture(t, w, map[string]any{"devices": []spotify.Device{{ID: "d1", Name: "Phone", IsActive: true, VolumePercent: 45}}})
			return
		}
		gotVolume = r.URL.Query().Get("volume_percent")
		w.WriteHeader(http.StatusNoContent)
	}))

	if _, stderr, code := runCLI(t, "volume", "-10"); code != 0 {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	if gotVolume != "35" {
		t.Errorf("volume_percent = %q, want 35", gotVolume)
	}
}

func TestPlaySearchText(t *testing.T) {
	var gotQuery, gotType string
	var gotBody map[string]any
	withClient(t, newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/search":
			gotQuery, gotType = r.URL.Query().Get("q"), r.URL.Query().Get("type")
			writeJSONFixture(t, w, map[string]any{"artists": map[string]any{"items": []spotify.Artist{
				{ID: "a1", Name: "Daft Punk", URI: "spotify:artist:a1"},
			}}})
		case r.Method == http.MethodGet:
			writeJSONFixture(t, w, spotify.PlaybackState{})
		default:
			decodeJSONFixture(t, r, &gotBody)
			w.WriteHeader(http.StatusNoContent)
		}
	}))

	out, err := execute(t, "play", "daft", "punk", "-t", "artists")
	if err != nil {
		t.Fatalf("execute() error = %v", err)
	}
	if gotQuery != "daft punk" || gotType != "artist" {
		t.Errorf("search q = %q, type = %q", gotQuery, gotType)
	}
	if gotBody["context_uri"] != "spotify:artist:a1" {
		t.Errorf("body = %+v", gotBody)
	}
	if !strings.Contains(out, "Playing Daft Punk (spotify:artist:a1).") {
		t.Errorf("output = %q", out)
	}
}

func TestPlayFallsBackToOnlyOnlineDevice(t *testing.T) {
	var playDevices []string
	withClient(t, newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/me/player/devices":
			writeJSONFixture(t, w, map[string]any{"devices": []spotify.Device{{ID: "d9", Name: "Laptop"}}})
		case "/me/player/play":
			device := r.URL.Query().Get("device_id")
			playDevices = append(playDevices, device)
			if device == "" {
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"error":{"status":404,"message":"No active device found","reason":"NO_ACTIVE_DEVICE"}}`))
				return
			}
			w.WriteHeader(http.StatusNoContent)
		default:
			writeJSONFixture(t, w, spotify.PlaybackState{})
		}
	}))

	out, err := execute(t, "play", "spotify:album:4LH4d3cOWNNsVw41Gqt2kv")
	if err != nil {
		t.Fatalf("execute() error = %v", err)
	}
	if !slices.Equal(playDevices, []string{"", "d9"}) {
		t.Errorf("play device ids = %v, want retry on d9", playDevices)
	}
	if !strings.Contains(out, "on Laptop") {
		t.Errorf("output = %q", out)
	}
}

func TestLikeCurrentTrack(t *testing.T) {
	var gotIDs string
	withClient(t, newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			writeJSONFixture(t, w, spotify.PlaybackState{IsPlaying: true, Item: &spotify.Track{ID: "t1", Name: "Song", Artists: []spotify.Artist{{Name: "A"}}}})
			return
		}
		gotIDs = r.URL.Query().Get("uris")
		w.WriteHeader(http.StatusOK)
	}))

	out, err := execute(t, "like")
	if err != nil {
		t.Fatalf("execute() error = %v", err)
	}
	if gotIDs != "spotify:track:t1" || !strings.Contains(out, "Saved Song — A (spotify:track:t1) to your library.") {
		t.Errorf("ids = %q, output = %q", gotIDs, out)
	}
}

func TestSeekPositions(t *testing.T) {
	tests := []struct {
		arg  string
		want string
	}{
		{"90000", "90000"},
		{"1:30", "90000"},
		{"1:02:03", "3723000"},
		{"45s", "45000"},
		{"+30s", "130000"},
		{"-200s", "0"},
	}
	for _, tt := range tests {
		t.Run(tt.arg, func(t *testing.T) {
			var gotPosition string
			withClient(t, newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodGet {
					writeJSONFixture(t, w, spotify.PlaybackState{IsPlaying: true, ProgressMs: 100000, Item: &spotify.Track{ID: "t1", DurationMs: 4000000}})
					return
				}
				gotPosition = r.URL.Query().Get("position_ms")
				w.WriteHeader(http.StatusNoContent)
			}))

			if _, stderr, code := runCLI(t, "seek", tt.arg); code != 0 {
				t.Fatalf("code = %d, stderr = %q", code, stderr)
			}
			if gotPosition != tt.want {
				t.Errorf("position_ms = %q, want %q", gotPosition, tt.want)
			}
		})
	}
}

func TestUndispatchedCommandJSON(t *testing.T) {
	for _, tc := range []struct {
		args []string
		json bool
	}{
		{[]string{"typo", "--json"}, true}, {[]string{"--json", "typo"}, true},
		{[]string{"--json", "typo", "--json=false"}, false}, {[]string{"typo", "--", "--json"}, false},
	} {
		_, stderr, code := runCLI(t, tc.args...)
		if code != exitUsage || json.Valid([]byte(stderr)) != tc.json {
			t.Errorf("%v: exit %d %q", tc.args, code, stderr)
		}
	}
}

func TestQuotaExceededAndUnsuccessfulRedirect(t *testing.T) {
	for _, tc := range []struct {
		status   int
		fragment string
	}{{429, "quota_exceeded"}, {302, `"status":302`}} {
		calls := 0
		withClient(t, newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
			calls++
			if tc.status == 302 {
				w.Header().Set("Location", "/other")
			}
			w.WriteHeader(tc.status)
			if tc.status == 429 {
				_, _ = w.Write([]byte(`{"error":{"reason":"QUOTA_EXCEEDED","message":"Too many requests"}}`))
			}
		}))
		out, stderr, code := runCLI(t, "next", "--json")
		if calls != 1 || code != exitFailure || out != "" || !strings.Contains(stderr, tc.fragment) {
			t.Errorf("status=%d calls=%d code=%d stdout=%s stderr=%s", tc.status, calls, code, out, stderr)
		}
	}
}

func TestQueueReportsConfirmedPrefix(t *testing.T) {
	calls := 0
	withClient(t, newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls == 2 {
			w.WriteHeader(403)
			return
		}
		w.WriteHeader(204)
	}))
	_, stderr, code := runCLI(t, "queue", "add", "spotify:track:a", "spotify:track:b", "spotify:track:c", "--json")
	if code != exitFailure || calls != 2 || !strings.Contains(stderr, `"queued_uris":["spotify:track:a"]`) || !strings.Contains(stderr, `"failed_uri":"spotify:track:b"`) || !strings.Contains(stderr, `"status":403`) {
		t.Fatalf("calls=%d code=%d error=%s", calls, code, stderr)
	}
}
