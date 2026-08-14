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
		{"track", "/tracks/1", spotify.Track{Name: "Song", Artists: []spotify.Artist{{Name: "Artist"}}, Album: spotify.Album{Name: "Album"}}, "Song — Artist (Album)"},
		{"album", "/albums/1", spotify.Album{Name: "Album", Artists: []spotify.Artist{{Name: "Artist"}}, ReleaseDate: "2020"}, "Album — Artist (2020)"},
		{"artist", "/artists/1", spotify.Artist{Name: "Artist"}, "Artist"},
		{"playlist", "/playlists/1", spotify.Playlist{Name: "PL"}, "PL by  (0 tracks)"},
		{"show", "/shows/1", spotify.Show{Name: "Show", Publisher: "Pub"}, "Show — Pub"},
		{"episode", "/episodes/1", spotify.Episode{Name: "Ep"}, "Ep"},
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
