package spotify

import (
	"context"
	"net/http"
	"testing"
)

func TestReadsHitTheirEndpoint(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		want string
		call func(c *Client) (any, error)
	}{
		{"/tracks/1", func(c *Client) (any, error) { return c.GetTrack(ctx, "1") }},
		{"/albums/1", func(c *Client) (any, error) { return c.GetAlbum(ctx, "1") }},
		{"/artists/1", func(c *Client) (any, error) { return c.GetArtist(ctx, "1") }},
		{"/playlists/1", func(c *Client) (any, error) { return c.GetPlaylist(ctx, "1") }},
		{"/shows/1", func(c *Client) (any, error) { return c.GetShow(ctx, "1") }},
		{"/episodes/1", func(c *Client) (any, error) { return c.GetEpisode(ctx, "1") }},
		{"/albums/1/tracks?limit=20&offset=40", func(c *Client) (any, error) { return c.AlbumTracks(ctx, "1", 20, 40) }},
		{"/artists/1/albums?limit=20&offset=40", func(c *Client) (any, error) { return c.ArtistAlbums(ctx, "1", 20, 40) }},
		{"/shows/1/episodes?limit=20&offset=40", func(c *Client) (any, error) { return c.ShowEpisodes(ctx, "1", 20, 40) }},
		{"/search?limit=5&offset=0&q=a+b&type=album", func(c *Client) (any, error) { return c.Search(ctx, "a b", "album", 5, 0) }},
		{"/me", func(c *Client) (any, error) { return c.Me(ctx) }},
		{"/me/top/tracks?limit=20&offset=0&time_range=short_term", func(c *Client) (any, error) { return c.TopTracks(ctx, "short_term", 20, 0) }},
		{"/me/top/artists?limit=20&offset=0&time_range=long_term", func(c *Client) (any, error) { return c.TopArtists(ctx, "long_term", 20, 0) }},
		{"/me/player/recently-played?limit=20", func(c *Client) (any, error) { return c.RecentlyPlayed(ctx, 20, "") }},
		{"/me/player/recently-played?before=17&limit=20", func(c *Client) (any, error) { return c.RecentlyPlayed(ctx, 20, "17") }},
		{"/me/player/devices", func(c *Client) (any, error) { return c.Devices(ctx) }},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			var got string
			client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				got = r.Method + " " + r.URL.String()
				_, _ = w.Write([]byte(`{}`))
			})
			if _, err := tt.call(client); err != nil {
				t.Fatal(err)
			}
			if got != "GET "+tt.want {
				t.Errorf("request = %q", got)
			}
		})
	}
}

func TestPlayerMutationsHitTheirEndpoint(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		want string
		call func(c *Client) error
	}{
		{"PUT /me/player/pause", func(c *Client) error { return c.Pause(ctx, "") }},
		{"POST /me/player/next?device_id=d", func(c *Client) error { return c.Next(ctx, "d") }},
		{"POST /me/player/previous", func(c *Client) error { return c.Previous(ctx, "") }},
		{"PUT /me/player/seek?position_ms=1500", func(c *Client) error { return c.Seek(ctx, 1500, "") }},
		{"PUT /me/player/repeat?state=track", func(c *Client) error { return c.SetRepeat(ctx, "track", "") }},
		{"PUT /me/player/shuffle?state=true", func(c *Client) error { return c.SetShuffle(ctx, true, "") }},
		{"PUT /me/player/volume?volume_percent=0", func(c *Client) error { return c.SetVolume(ctx, 0, "") }},
		{"PUT /me/player", func(c *Client) error { return c.TransferPlayback(ctx, "d", true) }},
		{"DELETE /me/library?uris=spotify%3Aplaylist%3Ap1", func(c *Client) error { return c.UnfollowPlaylist(ctx, "spotify:playlist:p1") }},
		{"POST /me/playlists", func(c *Client) error { _, err := c.CreatePlaylist(ctx, "n", "d", true); return err }},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			var got string
			client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) { got = r.Method + " " + r.URL.String() })
			if err := tt.call(client); err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("request = %q", got)
			}
		})
	}
}
