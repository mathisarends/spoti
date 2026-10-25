package cmd

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/mathisarends/spoti/internal/spotify"
)

func TestReadCommandsSupportJSON(t *testing.T) {
	client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/search":
			writeJSONFixture(t, w, spotify.SearchResult{Tracks: &spotify.Paging[spotify.Track]{Items: []spotify.Track{{ID: "t1"}}}})
		case "/me/playlists":
			writeJSONFixture(t, w, spotify.Paging[spotify.Playlist]{Items: []spotify.Playlist{{ID: "p1"}}})
		case "/playlists/p1/tracks":
			writeJSONFixture(t, w, spotify.Paging[spotify.PlaylistTrackItem]{Items: []spotify.PlaylistTrackItem{{Track: spotify.Track{ID: "t1"}}}})
		case "/me/tracks":
			writeJSONFixture(t, w, map[string]any{"items": []any{map[string]any{"track": spotify.Track{ID: "t1"}}}})
		case "/me/albums":
			writeJSONFixture(t, w, map[string]any{"items": []any{map[string]any{"album": spotify.Album{ID: "a1"}}}})
		case "/me/shows":
			writeJSONFixture(t, w, spotify.Paging[spotify.Show]{Items: []spotify.Show{{ID: "s1"}}})
		case "/me/episodes":
			writeJSONFixture(t, w, spotify.Paging[spotify.Episode]{Items: []spotify.Episode{{ID: "e1"}}})
		case "/me":
			writeJSONFixture(t, w, spotify.User{ID: "me"})
		case "/me/top/tracks":
			writeJSONFixture(t, w, spotify.Paging[spotify.Track]{Items: []spotify.Track{{ID: "t1"}}})
		case "/me/top/artists":
			writeJSONFixture(t, w, spotify.Paging[spotify.Artist]{Items: []spotify.Artist{{ID: "a1"}}})
		case "/me/player/recently-played":
			writeJSONFixture(t, w, spotify.Paging[spotify.PlaylistTrackItem]{})
		case "/me/player/queue":
			writeJSONFixture(t, w, spotify.QueueResponse{})
		case "/me/player/devices":
			writeJSONFixture(t, w, map[string]any{"devices": []spotify.Device{}})
		case "/me/player":
			writeJSONFixture(t, w, spotify.PlaybackState{})
		case "/tracks/t1":
			writeJSONFixture(t, w, spotify.Track{ID: "t1"})
		default:
			t.Errorf("unexpected path %q", r.URL.Path)
		}
	})
	withClient(t, client)

	commands := [][]string{
		{"auth", "status", "--json"},
		{"search", "track", "query", "--json"},
		{"playlist", "list", "--json"},
		{"playlist", "tracks", "spotify:playlist:p1", "--json"},
		{"library", "list", "tracks", "--json"},
		{"library", "list", "albums", "--json"},
		{"library", "list", "shows", "--json"},
		{"library", "list", "episodes", "--json"},
		{"user", "me", "--json"},
		{"user", "top-tracks", "--json"},
		{"user", "top-artists", "--json"},
		{"user", "history", "--json"},
		{"queue", "show", "--json"},
		{"device", "list", "--json"},
		{"info", "track", "t1", "--json"},
		{"status", "--json"},
	}
	for _, args := range commands {
		out, err := execute(t, args...)
		if err != nil {
			t.Fatalf("execute(%v) error = %v", args, err)
		}
		var value any
		if err := json.Unmarshal([]byte(out), &value); err != nil {
			t.Errorf("execute(%v) output is not exactly one JSON value: %q (%v)", args, out, err)
		}
	}
}
