package cmd

import (
	"net/http"
	"strings"
	"testing"

	"github.com/mathisarends/spoti/internal/spotify"
)

func TestPlayWithTrackURI(t *testing.T) {
	var gotBody map[string]any
	client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			writeJSONFixture(t, w, spotify.PlaybackState{})
			return
		}
		decodeJSONFixture(t, r, &gotBody)
		w.WriteHeader(http.StatusOK)
	})
	withClient(t, client)

	out, err := execute(t, "play", "spotify:track:1")
	if err != nil {
		t.Fatalf("execute() error = %v", err)
	}
	uris, ok := gotBody["uris"].([]any)
	if !ok || len(uris) != 1 || uris[0] != "spotify:track:1" {
		t.Errorf("body = %+v, want uris=[spotify:track:1]", gotBody)
	}
	if !strings.Contains(out, "Playing spotify:track:1.") {
		t.Errorf("output = %q", out)
	}
}

func TestPlayWithContextURI(t *testing.T) {
	var gotBody map[string]any
	client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			writeJSONFixture(t, w, spotify.PlaybackState{})
			return
		}
		decodeJSONFixture(t, r, &gotBody)
		w.WriteHeader(http.StatusOK)
	})
	withClient(t, client)

	if _, err := execute(t, "play", "spotify:album:1"); err != nil {
		t.Fatalf("execute() error = %v", err)
	}
	if gotBody["context_uri"] != "spotify:album:1" {
		t.Errorf("body = %+v, want context_uri=spotify:album:1", gotBody)
	}
}

func TestPlayWithSpotifyURL(t *testing.T) {
	var gotBody map[string]any
	client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			writeJSONFixture(t, w, spotify.PlaybackState{})
			return
		}
		decodeJSONFixture(t, r, &gotBody)
		w.WriteHeader(http.StatusOK)
	})
	withClient(t, client)

	if _, err := execute(t, "play", "https://open.spotify.com/track/abc?si=test"); err != nil {
		t.Fatalf("execute() error = %v", err)
	}
	uris, ok := gotBody["uris"].([]any)
	if !ok || len(uris) != 1 || uris[0] != "spotify:track:abc" {
		t.Errorf("body = %+v, want normalized track URI", gotBody)
	}
}

func TestPlayBareContextID(t *testing.T) {
	var gotBody map[string]any
	client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			writeJSONFixture(t, w, spotify.PlaybackState{})
			return
		}
		decodeJSONFixture(t, r, &gotBody)
		w.WriteHeader(http.StatusOK)
	})
	withClient(t, client)

	if _, err := execute(t, "play", "4LH4d3cOWNNsVw41Gqt2kv", "--type", "album"); err != nil {
		t.Fatalf("execute() error = %v", err)
	}
	if gotBody["context_uri"] != "spotify:album:4LH4d3cOWNNsVw41Gqt2kv" {
		t.Errorf("body = %+v, want normalized album context URI", gotBody)
	}
}

func TestPlayNoArgs(t *testing.T) {
	var gotBody map[string]any
	client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			writeJSONFixture(t, w, spotify.PlaybackState{})
			return
		}
		decodeJSONFixture(t, r, &gotBody)
		w.WriteHeader(http.StatusOK)
	})
	withClient(t, client)

	if _, err := execute(t, "play"); err != nil {
		t.Fatalf("execute() error = %v", err)
	}
	if _, ok := gotBody["uris"]; ok {
		t.Errorf("body = %+v, want no uris", gotBody)
	}
	if _, ok := gotBody["context_uri"]; ok {
		t.Errorf("body = %+v, want no context_uri", gotBody)
	}
}

func TestPause(t *testing.T) {
	client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			writeJSONFixture(t, w, spotify.PlaybackState{IsPlaying: true})
			return
		}
		if r.URL.Path != "/me/player/pause" {
			t.Errorf("path = %q", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
	})
	withClient(t, client)

	out, err := execute(t, "pause")
	if err != nil {
		t.Fatalf("execute() error = %v", err)
	}
	if !strings.Contains(out, "Paused.") {
		t.Errorf("output = %q", out)
	}
}

func TestPlayAndPauseAreIdempotent(t *testing.T) {
	t.Run("play", func(t *testing.T) {
		client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet {
				t.Errorf("unexpected mutation %s %s", r.Method, r.URL.Path)
			}
			writeJSONFixture(t, w, spotify.PlaybackState{IsPlaying: true})
		})
		withClient(t, client)

		out, err := execute(t, "play")
		if err != nil || !strings.Contains(out, "Already playing.") {
			t.Errorf("output = %q, error = %v", out, err)
		}
	})

	t.Run("pause", func(t *testing.T) {
		client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodPut {
				w.WriteHeader(http.StatusForbidden)
				writeJSONFixture(t, w, map[string]any{"error": map[string]any{"message": "Restriction violated"}})
				return
			}
			writeJSONFixture(t, w, spotify.PlaybackState{IsPlaying: false})
		})
		withClient(t, client)

		out, err := execute(t, "pause")
		if err != nil || !strings.Contains(out, "Already paused.") {
			t.Errorf("output = %q, error = %v", out, err)
		}
	})
}

func TestNextAndPrev(t *testing.T) {
	tests := []struct {
		cmd  string
		path string
	}{
		{"next", "/me/player/next"},
		{"prev", "/me/player/previous"},
	}
	for _, tt := range tests {
		t.Run(tt.cmd, func(t *testing.T) {
			var gotPath string
			client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
				gotPath = r.URL.Path
				w.WriteHeader(http.StatusOK)
			})
			withClient(t, client)

			if _, err := execute(t, tt.cmd); err != nil {
				t.Fatalf("execute() error = %v", err)
			}
			if gotPath != tt.path {
				t.Errorf("path = %q, want %q", gotPath, tt.path)
			}
		})
	}
}

func TestSeek(t *testing.T) {
	var gotPos string
	client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotPos = r.URL.Query().Get("position_ms")
		w.WriteHeader(http.StatusOK)
	})
	withClient(t, client)

	if _, err := execute(t, "seek", "1500"); err != nil {
		t.Fatalf("execute() error = %v", err)
	}
	if gotPos != "1500" {
		t.Errorf("position_ms = %q", gotPos)
	}
}

func TestSeekInvalidPosition(t *testing.T) {
	client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("API should not be called for an invalid position")
	})
	withClient(t, client)

	for _, value := range []string{"not-a-number", "5000abc", "-1"} {
		if _, err := execute(t, "seek", value); err == nil {
			t.Errorf("execute(%q) error = nil, want error for invalid position", value)
		}
	}
}

func TestVolume(t *testing.T) {
	var gotVolume string
	client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotVolume = r.URL.Query().Get("volume_percent")
		w.WriteHeader(http.StatusOK)
	})
	withClient(t, client)

	if _, err := execute(t, "volume", "42"); err != nil {
		t.Fatalf("execute() error = %v", err)
	}
	if gotVolume != "42" {
		t.Errorf("volume_percent = %q", gotVolume)
	}
}

func TestVolumeInvalid(t *testing.T) {
	client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("API should not be called for an invalid volume")
	})
	withClient(t, client)

	for _, value := range []string{"not-a-number", "101", "150%", "+x"} {
		if _, err := execute(t, "volume", value); err == nil {
			t.Errorf("execute(%q) error = nil, want error for invalid volume", value)
		}
	}
}

func TestPlaybackEnumsRejectInvalidValues(t *testing.T) {
	client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("API should not be called for an invalid enum")
	})
	withClient(t, client)

	for _, args := range [][]string{{"shuffle", "maybe"}, {"repeat", "forever"}} {
		if _, err := execute(t, args...); err == nil {
			t.Errorf("execute(%v) error = nil, want validation error", args)
		}
	}
}

func TestShuffle(t *testing.T) {
	tests := []struct {
		arg  string
		want string
	}{
		{"on", "true"},
		{"off", "false"},
	}
	for _, tt := range tests {
		t.Run(tt.arg, func(t *testing.T) {
			var gotState string
			client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
				gotState = r.URL.Query().Get("state")
				w.WriteHeader(http.StatusOK)
			})
			withClient(t, client)

			if _, err := execute(t, "shuffle", tt.arg); err != nil {
				t.Fatalf("execute() error = %v", err)
			}
			if gotState != tt.want {
				t.Errorf("state = %q, want %q", gotState, tt.want)
			}
		})
	}
}

func TestRepeat(t *testing.T) {
	var gotState string
	client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotState = r.URL.Query().Get("state")
		w.WriteHeader(http.StatusOK)
	})
	withClient(t, client)

	if _, err := execute(t, "repeat", "track"); err != nil {
		t.Fatalf("execute() error = %v", err)
	}
	if gotState != "track" {
		t.Errorf("state = %q", gotState)
	}
}

func TestStateNothingPlaying(t *testing.T) {
	client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSONFixture(t, w, spotify.PlaybackState{})
	})
	withClient(t, client)

	out, err := execute(t, "status")
	if err != nil {
		t.Fatalf("execute() error = %v", err)
	}
	if !strings.Contains(out, "Nothing playing.") {
		t.Errorf("output = %q", out)
	}
}

func TestStatePlaying(t *testing.T) {
	client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSONFixture(t, w, spotify.PlaybackState{
			IsPlaying:    true,
			ProgressMs:   1500,
			Item:         &spotify.Track{ID: "t1", Name: "Song", DurationMs: 205000, Artists: []spotify.Artist{{Name: "Artist"}}},
			Device:       spotify.Device{ID: "d1", Name: "Phone", VolumePercent: 42},
			ShuffleState: true,
			RepeatState:  "track",
		})
	})
	withClient(t, client)

	out, err := execute(t, "status")
	if err != nil {
		t.Fatalf("execute() error = %v", err)
	}
	for _, want := range []string{
		"Playing:  Song — Artist",
		"Time:     0:01 / 3:25",
		"Device:   Phone | Volume: 42%",
		"Shuffle:  on | Repeat: track",
		"URI:      spotify:track:t1",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output = %q, want it to contain %q", out, want)
		}
	}
}

func TestExplicitPlaybackTarget(t *testing.T) {
	for _, tc := range []struct {
		args     []string
		wantPlay bool
	}{
		{[]string{"play"}, true}, {[]string{"toggle"}, true},
		{[]string{"seek", "+10s"}, false}, {[]string{"shuffle", "toggle"}, false}, {[]string{"repeat"}, false},
	} {
		t.Run(strings.Join(tc.args, " "), func(t *testing.T) {
			var played bool
			withClient(t, newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/me/player/devices":
					writeJSONFixture(t, w, devicesFixture())
				case "/me/player":
					writeJSONFixture(t, w, spotify.PlaybackState{IsPlaying: true, Device: spotify.Device{ID: "d2"}})
				case "/me/player/play":
					played = true
					if r.URL.Query().Get("device_id") != "d1" {
						t.Error("wrong playback target")
					}
					w.WriteHeader(http.StatusNoContent)
				default:
					t.Errorf("unexpected request %s", r.URL.Path)
				}
			}))
			_, err := execute(t, append(tc.args, "--device", "kitchen")...)
			if (err == nil) != tc.wantPlay || played != tc.wantPlay {
				t.Fatalf("played=%v err=%v", played, err)
			}
		})
	}
}

func TestUnavailablePlaybackTargets(t *testing.T) {
	withClient(t, newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/me/player/devices" {
			t.Fatalf("unexpected request %s", r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"devices":[{"id":null,"name":"TV"}]}`))
	}))
	for _, args := range [][]string{{"next", "--device", "TV"}, {"device", "transfer", "TV"}, {"play", "--type", "show", "podcast"}, {"play", "spotify:show:abc"}} {
		if _, err := execute(t, args...); err == nil {
			t.Errorf("%v unexpectedly succeeded", args)
		}
	}
}
