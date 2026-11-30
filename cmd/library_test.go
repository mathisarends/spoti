package cmd

import (
	"net/http"
	"strings"
	"testing"

	"github.com/mathisarends/spoti/internal/spotify"
)

func TestLibraryList(t *testing.T) {
	tests := []struct {
		kind    string
		path    string
		payload any
		want    string
	}{
		{"tracks", "/me/tracks", spotify.Paging[struct {
			Track spotify.Track `json:"track"`
		}]{Items: []struct {
			Track spotify.Track `json:"track"`
		}{{Track: spotify.Track{URI: "spotify:track:1", Name: "Song", Artists: []spotify.Artist{{Name: "A"}}}}}}, "spotify:track:1  Song — A"},
		{"albums", "/me/albums", spotify.Paging[struct {
			Album spotify.Album `json:"album"`
		}]{Items: []struct {
			Album spotify.Album `json:"album"`
		}{{Album: spotify.Album{URI: "spotify:album:1", Name: "Rec", Artists: []spotify.Artist{{Name: "A"}}}}}}, "spotify:album:1  Rec — A"},
		{"shows", "/me/shows", map[string]any{"items": []any{map[string]any{"show": spotify.Show{URI: "spotify:show:1", Name: "Show"}}}}, "spotify:show:1  Show"},
		{"episodes", "/me/episodes", map[string]any{"items": []any{map[string]any{"episode": spotify.Episode{URI: "spotify:episode:1", Name: "Ep"}}}}, "spotify:episode:1  Ep"},
	}

	for _, tt := range tests {
		t.Run(tt.kind, func(t *testing.T) {
			var gotPath string
			client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
				gotPath = r.URL.Path
				writeJSONFixture(t, w, tt.payload)
			})
			withClient(t, client)

			out, err := execute(t, "library", "list", tt.kind, "--limit", "20")
			if err != nil {
				t.Fatalf("execute() error = %v", err)
			}
			if gotPath != tt.path {
				t.Errorf("path = %q, want %q", gotPath, tt.path)
			}
			if !strings.Contains(out, tt.want) {
				t.Errorf("output = %q, want it to contain %q", out, tt.want)
			}
		})
	}
}

func TestLibrarySaveAndRemove(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantMethod string
		wantPath   string
		wantOut    string
	}{
		{"save tracks", []string{"library", "save", "tracks", "1", "2"}, http.MethodPut, "/me/library", "Saved 2 tracks."},
		{"save albums", []string{"library", "save", "albums", "1"}, http.MethodPut, "/me/library", "Saved 1 album."},
		{"remove tracks", []string{"library", "remove", "tracks", "1"}, http.MethodDelete, "/me/library", "Removed 1 track."},
		{"remove albums", []string{"library", "remove", "albums", "1"}, http.MethodDelete, "/me/library", "Removed 1 album."},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotMethod, gotPath string
			client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
				gotMethod, gotPath = r.Method, r.URL.Path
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

func TestLibrarySaveNormalizesSpotifyURI(t *testing.T) {
	var gotIDs string
	client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotIDs = r.URL.Query().Get("uris")
		w.WriteHeader(http.StatusOK)
	})
	withClient(t, client)

	if _, err := execute(t, "library", "save", "tracks", "spotify:track:t1", "https://open.spotify.com/track/t2"); err != nil {
		t.Fatalf("execute() error = %v", err)
	}
	if gotIDs != "spotify:track:t1,spotify:track:t2" {
		t.Errorf("ids = %q, want t1,t2", gotIDs)
	}
}

func TestLibrarySaveUnsupportedKind(t *testing.T) {
	client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("API should not be called for an unsupported kind")
	})
	withClient(t, client)

	if _, err := execute(t, "library", "save", "shows", "1"); err == nil {
		t.Error("execute() error = nil, want error for unsupported library item type")
	}
}

func TestLibraryListUnsupportedKind(t *testing.T) {
	client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("API should not be called for an unsupported kind")
	})
	withClient(t, client)

	if _, err := execute(t, "library", "list", "bogus"); err == nil {
		t.Error("execute() error = nil, want error for unsupported library item type")
	}
}

func TestLibraryRemoveUnsupportedKind(t *testing.T) {
	client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("API should not be called for an unsupported kind")
	})
	withClient(t, client)

	if _, err := execute(t, "library", "remove", "shows", "1"); err == nil {
		t.Error("execute() error = nil, want error for unsupported library item type")
	}
}
