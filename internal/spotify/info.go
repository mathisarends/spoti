package spotify

import "context"

func (c *Client) GetTrack(ctx context.Context, id string) (*Track, error) {
	var out Track
	err := c.get(ctx, "/tracks/"+id, nil, &out)
	return &out, err
}

func (c *Client) GetAlbum(ctx context.Context, id string) (*Album, error) {
	var out Album
	err := c.get(ctx, "/albums/"+id, nil, &out)
	return &out, err
}

func (c *Client) GetArtist(ctx context.Context, id string) (*Artist, error) {
	var out Artist
	err := c.get(ctx, "/artists/"+id, nil, &out)
	return &out, err
}

func (c *Client) GetPlaylist(ctx context.Context, id string) (*Playlist, error) {
	var out Playlist
	err := c.get(ctx, "/playlists/"+id, nil, &out)
	return &out, err
}

func (c *Client) GetShow(ctx context.Context, id string) (*Show, error) {
	var out Show
	err := c.get(ctx, "/shows/"+id, nil, &out)
	return &out, err
}

func (c *Client) GetEpisode(ctx context.Context, id string) (*Episode, error) {
	var out Episode
	err := c.get(ctx, "/episodes/"+id, nil, &out)
	return &out, err
}
