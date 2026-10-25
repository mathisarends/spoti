package cmd

import (
	"net/http"
	"strings"
	"testing"

	"github.com/mathisarends/spoti/internal/spotify"
)

func TestPlaylistList(t *testing.T) {
	client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/me/playlists" {
			t.Errorf("path = %q", r.URL.Path)
		}
		writeJSONFixture(t, w, spotify.Paging[spotify.Playlist]{Items: []spotify.Playlist{
			{ID: "p1", Name: "Mix", Tracks: struct {
				Total int `json:"total"`
			}{Total: 5}},
		}})
	})
	withClient(t, client)

	out, err := execute(t, "playlist", "list", "--limit", "20")
	if err != nil {
		t.Fatalf("execute() error = %v", err)
	}
	if !strings.Contains(out, "spotify:playlist:p1  Mix (5 tracks)") {
		t.Errorf("output = %q", out)
	}
}

func TestPlaylistTracks(t *testing.T) {
	client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/playlists/p1/tracks" {
			t.Errorf("path = %q", r.URL.Path)
		}
		writeJSONFixture(t, w, spotify.Paging[spotify.PlaylistTrackItem]{Items: []spotify.PlaylistTrackItem{
			{Track: spotify.Track{ID: "t1", Name: "Song", Artists: []spotify.Artist{{Name: "Artist"}}}},
		}})
	})
	withClient(t, client)

	out, err := execute(t, "playlist", "tracks", "spotify:playlist:p1", "--limit", "50")
	if err != nil {
		t.Fatalf("execute() error = %v", err)
	}
	if !strings.Contains(out, "1. spotify:track:t1  Song — Artist") {
		t.Errorf("output = %q", out)
	}
}

func TestPlaylistCreate(t *testing.T) {
	var gotBody map[string]any
	client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/me":
			writeJSONFixture(t, w, spotify.User{ID: "user1"})
		case "/users/user1/playlists":
			decodeJSONFixture(t, r, &gotBody)
			writeJSONFixture(t, w, spotify.Playlist{ID: "new-id", Name: "My Mix"})
		default:
			t.Errorf("unexpected path %q", r.URL.Path)
		}
	})
	withClient(t, client)

	out, err := execute(t, "playlist", "create", "My Mix", "--public", "--description", "desc")
	if err != nil {
		t.Fatalf("execute() error = %v", err)
	}
	if gotBody["name"] != "My Mix" || gotBody["description"] != "desc" || gotBody["public"] != true {
		t.Errorf("body = %+v", gotBody)
	}
	if !strings.Contains(out, "Created My Mix (spotify:playlist:new-id)") {
		t.Errorf("output = %q", out)
	}
}

func TestPlaylistAddRemoveReplace(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantMethod string
		wantPath   string
		wantOut    string
	}{
		{"add", []string{"playlist", "add", "spotify:playlist:p1", "spotify:track:1"}, http.MethodPost, "/playlists/p1/tracks", "Added spotify:track:1 to spotify:playlist:p1."},
		{"remove", []string{"playlist", "remove", "spotify:playlist:p1", "spotify:track:1"}, http.MethodDelete, "/playlists/p1/tracks", "Removed 1 occurrence of spotify:track:1"},
		{"replace", []string{"playlist", "replace", "spotify:playlist:p1", "spotify:track:1"}, http.MethodPut, "/playlists/p1/tracks", "with 1 item."},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotMethod, gotPath string
			client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
				gotMethod, gotPath = r.Method, r.URL.Path
				if tt.name == "remove" && r.Method == http.MethodGet {
					writeJSONFixture(t, w, spotify.Paging[spotify.PlaylistTrackItem]{
						Items: []spotify.PlaylistTrackItem{{Track: spotify.Track{URI: "spotify:track:1"}}},
						Total: 1,
					})
					return
				}
				w.WriteHeader(http.StatusOK)
			})
			withClient(t, client)

			out, err := execute(t, tt.args...)
			if err != nil {
				t.Fatalf("execute() error = %v", err)
			}
			if gotMethod != tt.wantMethod || gotPath != tt.wantPath {
				t.Errorf("got %s %s, want %s %s", gotMethod, gotPath, tt.wantMethod, tt.wantPath)
			}
			if !strings.Contains(out, tt.wantOut) {
				t.Errorf("output = %q, want it to contain %q", out, tt.wantOut)
			}
		})
	}
}

func TestPlaylistReplaceRequiresAtLeastOneItem(t *testing.T) {
	client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("API should not be called without replacement items")
	})
	withClient(t, client)

	if _, err := execute(t, "playlist", "replace", "spotify:playlist:p1"); err == nil {
		t.Error("execute() error = nil, want missing item error")
	}
}

func TestPlaylistRemoveReportsActualOccurrences(t *testing.T) {
	deleteCalls := 0
	client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			writeJSONFixture(t, w, spotify.Paging[spotify.PlaylistTrackItem]{
				Items: []spotify.PlaylistTrackItem{
					{Track: spotify.Track{URI: "spotify:track:t1"}},
					{Track: spotify.Track{URI: "spotify:track:t1"}},
					{Track: spotify.Track{URI: "spotify:track:other"}},
				},
				Total: 3,
			})
			return
		}
		deleteCalls++
		w.WriteHeader(http.StatusNoContent)
	})
	withClient(t, client)

	out, err := execute(t, "playlist", "remove", "spotify:playlist:p1", "spotify:track:t1")
	if err != nil {
		t.Fatalf("execute() error = %v", err)
	}
	if !strings.Contains(out, "Removed 2 occurrences of spotify:track:t1") || deleteCalls != 1 {
		t.Errorf("output = %q, deleteCalls = %d", out, deleteCalls)
	}
}

func TestPlaylistRemoveMissingItemIsNoOp(t *testing.T) {
	client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("unexpected mutation %s", r.Method)
		}
		writeJSONFixture(t, w, spotify.Paging[spotify.PlaylistTrackItem]{})
	})
	withClient(t, client)

	out, err := execute(t, "playlist", "remove", "spotify:playlist:p1", "spotify:track:missing")
	if err != nil {
		t.Fatalf("execute() error = %v", err)
	}
	if !strings.Contains(out, "nothing removed") {
		t.Errorf("output = %q", out)
	}
}

func TestPlaylistDeleteRequiresConfirmation(t *testing.T) {
	client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("API should not be called without --yes")
	})
	withClient(t, client)

	if _, err := execute(t, "playlist", "delete", "spotify:playlist:p1"); err == nil {
		t.Error("execute() error = nil, want confirmation error")
	}
}

func TestPlaylistDelete(t *testing.T) {
	var gotMethod, gotPath string
	client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		w.WriteHeader(http.StatusNoContent)
	})
	withClient(t, client)

	if _, err := execute(t, "playlist", "delete", "spotify:playlist:p1", "--yes"); err != nil {
		t.Fatalf("execute() error = %v", err)
	}
	if gotMethod != http.MethodDelete || gotPath != "/playlists/p1/followers" {
		t.Errorf("got %s %s", gotMethod, gotPath)
	}
}

func ownPlaylistsFixture() spotify.Paging[spotify.Playlist] {
	return spotify.Paging[spotify.Playlist]{Items: []spotify.Playlist{
		{ID: "p1", Name: "Road Trip"},
		{ID: "p2", Name: "Road Trip Classics"},
		{ID: "p3", Name: "Focus"},
	}, Total: 3}
}

func TestPlaylistAddByNameDefaultsToCurrentTrack(t *testing.T) {
	var gotPath string
	var gotBody map[string]any
	client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/me/playlists":
			writeJSONFixture(t, w, ownPlaylistsFixture())
		case r.URL.Path == "/me/player":
			writeJSONFixture(t, w, spotify.PlaybackState{IsPlaying: true, Item: &spotify.Track{ID: "t1", Name: "Song", Artists: []spotify.Artist{{Name: "A"}}}})
		default:
			gotPath = r.URL.Path
			decodeJSONFixture(t, r, &gotBody)
			w.WriteHeader(http.StatusCreated)
		}
	})
	withClient(t, client)

	out, err := execute(t, "playlist", "add", "road trip")
	if err != nil {
		t.Fatalf("execute() error = %v", err)
	}
	uris, _ := gotBody["uris"].([]any)
	if gotPath != "/playlists/p1/tracks" || len(uris) != 1 || uris[0] != "spotify:track:t1" {
		t.Errorf("path = %q, body = %+v", gotPath, gotBody)
	}
	if !strings.Contains(out, "Added Song — A (spotify:track:t1) to Road Trip (spotify:playlist:p1).") {
		t.Errorf("output = %q", out)
	}
}

func TestPlaylistNameMustMatchExactly(t *testing.T) {
	client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/me/playlists" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		writeJSONFixture(t, w, ownPlaylistsFixture())
	})
	withClient(t, client)

	_, err := execute(t, "playlist", "tracks", "road")
	if err == nil || !strings.Contains(err.Error(), "did you mean") || !strings.Contains(err.Error(), "Road Trip Classics") {
		t.Errorf("err = %v, want suggestions", err)
	}
}

func TestPlaylistRemoveRejectsSearchText(t *testing.T) {
	client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/me/playlists" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		writeJSONFixture(t, w, ownPlaylistsFixture())
	})
	withClient(t, client)

	if _, err := execute(t, "playlist", "remove", "Focus", "some", "song"); err == nil {
		t.Error("execute() error = nil, want usage error for search text")
	}
}

func TestPlayPrefersOwnPlaylistByName(t *testing.T) {
	var gotBody map[string]any
	client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/me/playlists":
			writeJSONFixture(t, w, ownPlaylistsFixture())
		case r.URL.Path == "/search":
			t.Error("catalog search should not run when an own playlist matches")
		case r.Method == http.MethodGet:
			writeJSONFixture(t, w, spotify.PlaybackState{})
		default:
			decodeJSONFixture(t, r, &gotBody)
			w.WriteHeader(http.StatusNoContent)
		}
	})
	withClient(t, client)

	if _, err := execute(t, "play", "-t", "playlist", "focus"); err != nil {
		t.Fatalf("execute() error = %v", err)
	}
	if gotBody["context_uri"] != "spotify:playlist:p3" {
		t.Errorf("body = %+v", gotBody)
	}
}
