package spotify

import (
	"context"
	"net/http"
	"testing"
)

func TestInfoGetters(t *testing.T) {
	tests := []struct {
		name     string
		wantPath string
		call     func(c *Client) (any, error)
	}{
		{"GetTrack", "/tracks/1", func(c *Client) (any, error) { return c.GetTrack(context.Background(), "1") }},
		{"GetAlbum", "/albums/1", func(c *Client) (any, error) { return c.GetAlbum(context.Background(), "1") }},
		{"GetArtist", "/artists/1", func(c *Client) (any, error) { return c.GetArtist(context.Background(), "1") }},
		{"GetPlaylist", "/playlists/1", func(c *Client) (any, error) { return c.GetPlaylist(context.Background(), "1") }},
		{"GetShow", "/shows/1", func(c *Client) (any, error) { return c.GetShow(context.Background(), "1") }},
		{"GetEpisode", "/episodes/1", func(c *Client) (any, error) { return c.GetEpisode(context.Background(), "1") }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotPath string
			client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				gotPath = r.URL.Path
				writeJSON(t, w, map[string]string{"id": "1"})
			})

			if _, err := tt.call(client); err != nil {
				t.Fatalf("%s error = %v", tt.name, err)
			}
			if gotPath != tt.wantPath {
				t.Errorf("path = %q, want %q", gotPath, tt.wantPath)
			}
		})
	}
}
