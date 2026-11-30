package spotify

import (
	"context"
	"net/http"
)

const playlistBatchSize = 100

func (c *Client) UserPlaylists(ctx context.Context, limit, offset int) (*Paging[*Playlist], error) {
	var out Paging[*Playlist]
	err := c.get(ctx, "/me/playlists", pageQuery(limit, offset), &out)
	return &out, err
}

func (c *Client) PlaylistItems(ctx context.Context, playlistID string, limit, offset int) (*Paging[PlaylistItem], error) {
	var out Paging[PlaylistItem]
	q := pageQuery(limit, offset)
	q["additional_types"] = "track,episode"
	err := c.get(ctx, "/playlists/"+playlistID+"/items", q, &out)
	return &out, err
}

func (c *Client) CreatePlaylist(ctx context.Context, name, description string, public bool) (*Playlist, error) {
	var out Playlist
	err := c.post(ctx, "/me/playlists", nil, map[string]any{
		"name":        name,
		"description": description,
		"public":      public,
	}, &out)
	return &out, err
}

// PlaylistDetails leaves fields that are nil unchanged.
type PlaylistDetails struct {
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
	Public      *bool   `json:"public,omitempty"`
}

func (c *Client) UpdatePlaylist(ctx context.Context, playlistID string, details PlaylistDetails) error {
	return c.put(ctx, "/playlists/"+playlistID, nil, details)
}

// AddPlaylistItems appends when position is nil.
func (c *Client) AddPlaylistItems(ctx context.Context, playlistID string, uris []string, position *int) error {
	return inBatches(uris, playlistBatchSize, func(offset int, batch []string) error {
		body := map[string]any{"uris": batch}
		if position != nil {
			body["position"] = *position + offset
		}
		return c.post(ctx, "/playlists/"+playlistID+"/items", nil, body, nil)
	})
}

func (c *Client) ReplacePlaylistItems(ctx context.Context, playlistID string, uris []string) error {
	return inBatches(uris, playlistBatchSize, func(offset int, batch []string) error {
		method := http.MethodPost
		if offset == 0 {
			method = http.MethodPut
		}
		return c.request(ctx, method, "/playlists/"+playlistID+"/items", nil, map[string]any{"uris": batch}, nil)
	})
}

func (c *Client) RemovePlaylistItems(ctx context.Context, playlistID string, uris []string) error {
	return inBatches(uris, playlistBatchSize, func(_ int, batch []string) error {
		items := make([]map[string]string, len(batch))
		for i, uri := range batch {
			items[i] = map[string]string{"uri": uri}
		}
		return c.delete(ctx, "/playlists/"+playlistID+"/items", nil, map[string]any{"items": items})
	})
}

func (c *Client) UnfollowPlaylist(ctx context.Context, playlistURI string) error {
	return c.RemoveItems(ctx, []string{playlistURI})
}
