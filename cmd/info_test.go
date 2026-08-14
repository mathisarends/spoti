package cmd

import (
	"net/http"
	"strings"
	"testing"

	"github.com/mathisarends/spoti/internal/spotify"
)

func TestInfoCmd(t *testing.T) {
	tests := []struct {
		kind    string
		path    string
		payload any
		want    string
	}{
		{"track", "/tracks/1", spotify.Track{ID: "1", Name: "Song", Artists: []spotify.Artist{{Name: "Artist"}}, Album: spotify.Album{Name: "Album"}}, "spotify:track:1  Song — Artist"},
		{"album", "/albums/1", spotify.Album{ID: "1", Name: "Album", Artists: []spotify.Artist{{Name: "Artist"}}, ReleaseDate: "2020"}, "spotify:album:1  Album — Artist (2020)"},
		{"artist", "/artists/1", spotify.Artist{ID: "1", Name: "Artist"}, "spotify:artist:1  Artist"},
		{"playlist", "/playlists/1", spotify.Playlist{ID: "1", Name: "PL"}, "spotify:playlist:1  PL by  (0 tracks)"},
		{"show", "/shows/1", spotify.Show{ID: "1", Name: "Show", Publisher: "Pub"}, "spotify:show:1  Show — Pub"},
		{"episode", "/episodes/1", spotify.Episode{ID: "1", Name: "Ep"}, "spotify:episode:1  Ep"},
	}

	for _, tt := range tests {
		t.Run(tt.kind, func(t *testing.T) {
			var gotPath string
			client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
				gotPath = r.URL.Path
				writeJSONFixture(t, w, tt.payload)
			})
			withClient(t, client)

			out, err := execute(t, "info", tt.kind, "1")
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

func TestInfoCmdUnknownKind(t *testing.T) {
	client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("API should not be called for an unknown kind")
	})
	withClient(t, client)

	if _, err := execute(t, "info", "bogus", "1"); err == nil {
		t.Error("execute() error = nil, want error for unknown item type")
	}
}
