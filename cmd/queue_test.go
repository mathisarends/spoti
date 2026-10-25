package cmd

import (
	"net/http"
	"strings"
	"testing"

	"github.com/mathisarends/spoti/internal/spotify"
)

func TestQueueShow(t *testing.T) {
	client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSONFixture(t, w, spotify.QueueResponse{
			CurrentlyPlaying: &spotify.Track{ID: "now", Name: "Now", Artists: []spotify.Artist{{Name: "A"}}},
			Queue:            []spotify.Track{{ID: "next", Name: "Next", Artists: []spotify.Artist{{Name: "B"}}}},
		})
	})
	withClient(t, client)

	out, err := execute(t, "queue", "show")
	if err != nil {
		t.Fatalf("execute() error = %v, output = %q", err, out)
	}
	if !strings.Contains(out, "Now playing: spotify:track:now  Now — A") {
		t.Errorf("output = %q, want it to mention now playing", out)
	}
	if !strings.Contains(out, "1. spotify:track:next  Next — B") {
		t.Errorf("output = %q, want it to list the queue", out)
	}
}

func TestQueueAdd(t *testing.T) {
	var gotURI, gotDevice string
	client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/me/player/devices" {
			writeJSONFixture(t, w, map[string]any{"devices": []spotify.Device{{ID: "dev1", Name: "Phone"}}})
			return
		}
		gotURI = r.URL.Query().Get("uri")
		gotDevice = r.URL.Query().Get("device_id")
		w.WriteHeader(http.StatusOK)
	})
	withClient(t, client)

	_, err := execute(t, "queue", "add", "spotify:track:1", "--device", "phone")
	if err != nil {
		t.Fatalf("execute() error = %v", err)
	}
	if gotURI != "spotify:track:1" || gotDevice != "dev1" {
		t.Errorf("gotURI = %q, gotDevice = %q", gotURI, gotDevice)
	}
}

func TestQueueAddRequiresArg(t *testing.T) {
	client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("API should not be called when args are invalid")
	})
	withClient(t, client)

	if _, err := execute(t, "queue", "add"); err == nil {
		t.Error("execute() error = nil, want error for missing argument")
	}
}
