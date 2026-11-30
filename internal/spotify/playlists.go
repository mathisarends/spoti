package spotify

import (
	"context"
	"net/http"
)

func (c *Client) UserPlaylists(ctx context.Context, limit, offset int) (*Paging[Playlist], error) {
	var out Paging[Playlist]
	err := c.get(ctx, "/me/playlists", pageQuery(limit, offset), &out)
	return &out, err
}

func (c *Client) PlaylistTracks(ctx context.Context, playlistID string, limit, offset int) (*Paging[PlaylistTrackItem], error) {
	var out Paging[PlaylistTrackItem]
	err := c.get(ctx, "/playlists/"+playlistID+"/items", pageQuery(limit, offset), &out)
	return &out, err
}

func (c *Client) CreatePlaylist(ctx context.Context, name, description string, public bool) (*Playlist, error) {
	var out Playlist
	err := c.request(ctx, http.MethodPost, "/me/playlists", nil, map[string]any{
		"name":        name,
		"description": description,
		"public":      public,
	}, &out)
	return &out, err
}

func (c *Client) UpdatePlaylistDetails(ctx context.Context, playlistID, name, description string, public bool) error {
	return c.put(ctx, "/playlists/"+playlistID, nil, map[string]any{
		"name":        name,
		"description": description,
		"public":      public,
	})
}

func (c *Client) AddPlaylistTracks(ctx context.Context, playlistID string, uris []string, position int) error {
	body := map[string]any{"uris": uris}
	if position >= 0 {
		body["position"] = position
	}
	return c.post(ctx, "/playlists/"+playlistID+"/items", nil, body)
}

func (c *Client) ReplacePlaylistTracks(ctx context.Context, playlistID string, uris []string) error {
	return c.put(ctx, "/playlists/"+playlistID+"/items", nil, map[string]any{"uris": uris})
}

func (c *Client) RemovePlaylistTracks(ctx context.Context, playlistID string, uris []string) error {
	tracks := make([]map[string]string, len(uris))
	for i, uri := range uris {
		tracks[i] = map[string]string{"uri": uri}
	}
	return c.delete(ctx, "/playlists/"+playlistID+"/items", nil, map[string]any{"items": tracks})
}

func (c *Client) UnfollowPlaylist(ctx context.Context, playlistID string) error {
	return c.delete(ctx, "/me/library", libraryQuery("playlist", []string{playlistID}), nil)
}

func (c *Client) ReorderPlaylistTracks(ctx context.Context, playlistID string, rangeStart, insertBefore, rangeLength int) error {
	return c.put(ctx, "/playlists/"+playlistID+"/items", nil, map[string]any{
		"range_start":   rangeStart,
		"insert_before": insertBefore,
		"range_length":  rangeLength,
	})
}
