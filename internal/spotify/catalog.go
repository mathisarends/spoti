package spotify

import (
	"context"
	"strconv"
)

func (c *Client) Search(ctx context.Context, query, kind string, limit, offset int) (*SearchResult, error) {
	var out SearchResult
	q := pageQuery(limit, offset)
	q["q"], q["type"] = query, kind
	err := c.get(ctx, "/search", q, &out)
	return &out, err
}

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

func (c *Client) AlbumTracks(ctx context.Context, id string, limit, offset int) (*Paging[*Track], error) {
	var out Paging[*Track]
	err := c.get(ctx, "/albums/"+id+"/tracks", pageQuery(limit, offset), &out)
	return &out, err
}

func (c *Client) ArtistAlbums(ctx context.Context, id string, limit, offset int) (*Paging[*Album], error) {
	var out Paging[*Album]
	err := c.get(ctx, "/artists/"+id+"/albums", pageQuery(limit, offset), &out)
	return &out, err
}

func (c *Client) ShowEpisodes(ctx context.Context, id string, limit, offset int) (*Paging[*Episode], error) {
	var out Paging[*Episode]
	err := c.get(ctx, "/shows/"+id+"/episodes", pageQuery(limit, offset), &out)
	return &out, err
}

func pageQuery(limit, offset int) map[string]string {
	return map[string]string{
		"limit":  strconv.Itoa(limit),
		"offset": strconv.Itoa(offset),
	}
}
