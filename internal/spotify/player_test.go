package spotify

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"testing"
)

func TestPlaybackState(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/me/player" {
			t.Errorf("path = %q", r.URL.Path)
		}
		writeJSON(t, w, PlaybackState{IsPlaying: true, Item: &Track{ID: "t1"}})
	})

	state, err := client.PlaybackState(context.Background())
	if err != nil {
		t.Fatalf("PlaybackState() error = %v", err)
	}
	if !state.IsPlaying || state.Item.ID != "t1" {
		t.Errorf("PlaybackState() = %+v", state)
	}
}

func TestPlaySendsOnlySetFields(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("device_id"); got != "dev1" {
			t.Errorf("device_id = %q", got)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if _, ok := body["context_uri"]; ok {
			t.Errorf("context_uri should be omitted, got %v", body["context_uri"])
		}
		if uris, ok := body["uris"].([]any); !ok || len(uris) != 1 || uris[0] != "spotify:track:1" {
			t.Errorf("uris = %v", body["uris"])
		}
		if pos, ok := body["position_ms"].(float64); !ok || pos != 5000 {
			t.Errorf("position_ms = %v", body["position_ms"])
		}
		w.WriteHeader(http.StatusOK)
	})

	err := client.Play(context.Background(), PlayOptions{
		DeviceID:   "dev1",
		URIs:       []string{"spotify:track:1"},
		PositionMs: 5000,
	})
	if err != nil {
		t.Fatalf("Play() error = %v", err)
	}
}

func TestSimplePlayerActions(t *testing.T) {
	tests := []struct {
		name       string
		wantMethod string
		wantPath   string
		call       func(c *Client) error
	}{
		{"Pause", http.MethodPut, "/me/player/pause", func(c *Client) error { return c.Pause(context.Background(), "") }},
		{"Next", http.MethodPost, "/me/player/next", func(c *Client) error { return c.Next(context.Background(), "") }},
		{"Previous", http.MethodPost, "/me/player/previous", func(c *Client) error { return c.Previous(context.Background(), "") }},
		{"TransferPlayback", http.MethodPut, "/me/player", func(c *Client) error {
			return c.TransferPlayback(context.Background(), "dev1", true)
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotMethod, gotPath string
			client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				gotMethod, gotPath = r.Method, r.URL.Path
				w.WriteHeader(http.StatusOK)
			})
			if err := tt.call(client); err != nil {
				t.Fatalf("%s error = %v", tt.name, err)
			}
			if gotMethod != tt.wantMethod || gotPath != tt.wantPath {
				t.Errorf("got %s %s, want %s %s", gotMethod, gotPath, tt.wantMethod, tt.wantPath)
			}
		})
	}
}

func TestSeekSetShuffleSetVolumeSetRepeat(t *testing.T) {
	tests := []struct {
		name      string
		wantQuery map[string]string
		call      func(c *Client) error
	}{
		{"Seek", map[string]string{"position_ms": "1500"}, func(c *Client) error {
			return c.Seek(context.Background(), 1500, "")
		}},
		{"SetRepeat", map[string]string{"state": "track"}, func(c *Client) error {
			return c.SetRepeat(context.Background(), "track", "")
		}},
		{"SetShuffle", map[string]string{"state": "true"}, func(c *Client) error {
			return c.SetShuffle(context.Background(), true, "")
		}},
		{"SetVolume", map[string]string{"volume_percent": "42"}, func(c *Client) error {
			return c.SetVolume(context.Background(), 42, "")
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				for k, want := range tt.wantQuery {
					if got := r.URL.Query().Get(k); got != want {
						t.Errorf("query %q = %q, want %q", k, got, want)
					}
				}
				w.WriteHeader(http.StatusOK)
			})
			if err := tt.call(client); err != nil {
				t.Fatalf("%s error = %v", tt.name, err)
			}
		})
	}
}

func TestQueueAndAddToQueue(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/me/player/queue":
			if r.Method == http.MethodGet {
				writeJSON(t, w, QueueResponse{CurrentlyPlaying: &Track{ID: "now"}, Queue: []Track{{ID: "next"}}})
				return
			}
			if got := r.URL.Query().Get("uri"); got != "spotify:track:9" {
				t.Errorf("uri = %q", got)
			}
			w.WriteHeader(http.StatusOK)
		default:
			t.Errorf("unexpected path %q", r.URL.Path)
		}
	})

	q, err := client.Queue(context.Background())
	if err != nil || q.CurrentlyPlaying.ID != "now" || len(q.Queue) != 1 {
		t.Errorf("Queue() = %+v, err = %v", q, err)
	}

	if err := client.AddToQueue(context.Background(), "spotify:track:9", ""); err != nil {
		t.Fatalf("AddToQueue() error = %v", err)
	}
}

func TestDevices(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(t, w, map[string]any{"devices": []Device{{ID: "d1", Name: "Phone"}}})
	})

	devices, err := client.Devices(context.Background())
	if err != nil {
		t.Fatalf("Devices() error = %v", err)
	}
	if len(devices) != 1 || devices[0].ID != "d1" {
		t.Errorf("Devices() = %+v", devices)
	}
}

func TestRecentlyPlayed(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("limit"); got != strconv.Itoa(15) {
			t.Errorf("limit = %q", got)
		}
		writeJSON(t, w, Paging[PlaylistTrackItem]{Items: []PlaylistTrackItem{{Track: Track{ID: "t1"}}}})
	})

	page, err := client.RecentlyPlayed(context.Background(), 15)
	if err != nil || len(page.Items) != 1 {
		t.Errorf("RecentlyPlayed() = %+v, err = %v", page, err)
	}
}

func TestDeviceQuery(t *testing.T) {
	if got := deviceQuery(""); len(got) != 0 {
		t.Errorf("deviceQuery(\"\") = %v, want empty map", got)
	}
	if got := deviceQuery("dev1"); got["device_id"] != "dev1" {
		t.Errorf("deviceQuery(\"dev1\") = %v", got)
	}
}
