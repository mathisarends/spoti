package spotify

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

func TestUserPlaylistsAndPlaylistTracks(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/me/playlists":
			_, _ = w.Write([]byte(`{"items":[{"id":"p1","items":{"total":3}}]}`))
		case "/playlists/p1/items":
			_, _ = w.Write([]byte(`{"items":[{"item":{"id":"t1"}},{"track":{"id":"old"}}]}`))
		default:
			t.Errorf("unexpected path %q", r.URL.Path)
		}
	})

	playlists, err := client.UserPlaylists(context.Background(), 20, 0)
	if err != nil || len(playlists.Items) != 1 || playlists.Items[0].Tracks == nil || playlists.Items[0].Tracks.Total != 3 {
		t.Errorf("UserPlaylists() = %+v, err = %v", playlists, err)
	}

	tracks, err := client.PlaylistTracks(context.Background(), "p1", 20, 0)
	if err != nil || len(tracks.Items) != 2 || tracks.Items[0].Track.ID != "t1" || tracks.Items[1].Track.ID != "old" {
		t.Errorf("PlaylistTracks() = %+v, err = %v", tracks, err)
	}
}

func TestCreatePlaylist(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/me/playlists" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if body["name"] != "My Mix" || body["description"] != "desc" || body["public"] != true {
			t.Errorf("body = %+v", body)
		}
		writeJSON(t, w, Playlist{ID: "new-id", Name: "My Mix"})
	})

	pl, err := client.CreatePlaylist(context.Background(), "My Mix", "desc", true)
	if err != nil {
		t.Fatalf("CreatePlaylist() error = %v", err)
	}
	if pl.ID != "new-id" {
		t.Errorf("CreatePlaylist() = %+v", pl)
	}
}

func TestUpdatePlaylistDetails(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || r.URL.Path != "/playlists/p1" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
	})

	if err := client.UpdatePlaylistDetails(context.Background(), "p1", "New Name", "desc", false); err != nil {
		t.Fatalf("UpdatePlaylistDetails() error = %v", err)
	}
}

func TestAddPlaylistTracksOmitsNegativePosition(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if _, ok := body["position"]; ok {
			t.Errorf("position should be omitted, got %v", body["position"])
		}
		w.WriteHeader(http.StatusOK)
	})

	if err := client.AddPlaylistTracks(context.Background(), "p1", []string{"spotify:track:1"}, -1); err != nil {
		t.Fatalf("AddPlaylistTracks() error = %v", err)
	}
}

func TestAddPlaylistTracksIncludesPosition(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if pos, ok := body["position"].(float64); !ok || pos != 3 {
			t.Errorf("position = %v", body["position"])
		}
		w.WriteHeader(http.StatusOK)
	})

	if err := client.AddPlaylistTracks(context.Background(), "p1", []string{"spotify:track:1"}, 3); err != nil {
		t.Fatalf("AddPlaylistTracks() error = %v", err)
	}
}

func TestReplacePlaylistTracks(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || r.URL.Path != "/playlists/p1/items" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
	})

	if err := client.ReplacePlaylistTracks(context.Background(), "p1", []string{"spotify:track:1"}); err != nil {
		t.Fatalf("ReplacePlaylistTracks() error = %v", err)
	}
}

func TestRemovePlaylistTracks(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete || r.URL.Path != "/playlists/p1/items" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode: %v", err)
		}
		tracks, ok := body["items"].([]any)
		if !ok || len(tracks) != 2 {
			t.Fatalf("tracks = %v", body["items"])
		}
		first := tracks[0].(map[string]any)
		if first["uri"] != "spotify:track:1" {
			t.Errorf("tracks[0] = %v", first)
		}
		w.WriteHeader(http.StatusOK)
	})

	err := client.RemovePlaylistTracks(context.Background(), "p1", []string{"spotify:track:1", "spotify:track:2"})
	if err != nil {
		t.Fatalf("RemovePlaylistTracks() error = %v", err)
	}
}

func TestReorderPlaylistTracks(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if body["range_start"] != float64(1) || body["insert_before"] != float64(4) || body["range_length"] != float64(2) {
			t.Errorf("body = %+v", body)
		}
		w.WriteHeader(http.StatusOK)
	})

	if err := client.ReorderPlaylistTracks(context.Background(), "p1", 1, 4, 2); err != nil {
		t.Fatalf("ReorderPlaylistTracks() error = %v", err)
	}
}

func TestUnfollowPlaylist(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete || r.URL.Path != "/me/library" || r.URL.Query().Get("uris") != "spotify:playlist:p1" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	})

	if err := client.UnfollowPlaylist(context.Background(), "p1"); err != nil {
		t.Fatalf("UnfollowPlaylist() error = %v", err)
	}
}
