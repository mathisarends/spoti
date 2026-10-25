package spotify

import (
	"context"
	"strconv"
	"strings"
)

type savedTrackItem struct {
	Track Track `json:"track"`
}

type savedAlbumItem struct {
	Album Album `json:"album"`
}

func (c *Client) SavedTracks(ctx context.Context, limit, offset int) (*Paging[Track], error) {
	var out Paging[savedTrackItem]
	if err := c.get(ctx, "/me/tracks", pageQuery(limit, offset), &out); err != nil {
		return nil, err
	}
	return unwrapPage(out, func(item savedTrackItem) Track { return item.Track }), nil
}

func (c *Client) SavedAlbums(ctx context.Context, limit, offset int) (*Paging[Album], error) {
	var out Paging[savedAlbumItem]
	if err := c.get(ctx, "/me/albums", pageQuery(limit, offset), &out); err != nil {
		return nil, err
	}
	return unwrapPage(out, func(item savedAlbumItem) Album { return item.Album }), nil
}

func unwrapPage[W, T any](page Paging[W], unwrap func(W) T) *Paging[T] {
	items := make([]T, len(page.Items))
	for i, item := range page.Items {
		items[i] = unwrap(item)
	}
	return &Paging[T]{Items: items, Total: page.Total, Limit: page.Limit, Offset: page.Offset}
}

func (c *Client) SavedShows(ctx context.Context, limit, offset int) (*Paging[Show], error) {
	var out Paging[Show]
	err := c.get(ctx, "/me/shows", pageQuery(limit, offset), &out)
	return &out, err
}

func (c *Client) SavedEpisodes(ctx context.Context, limit, offset int) (*Paging[Episode], error) {
	var out Paging[Episode]
	err := c.get(ctx, "/me/episodes", pageQuery(limit, offset), &out)
	return &out, err
}

func (c *Client) SaveTracks(ctx context.Context, ids []string) error {
	return c.put(ctx, "/me/tracks", map[string]string{"ids": strings.Join(ids, ",")}, nil)
}

func (c *Client) RemoveTracks(ctx context.Context, ids []string) error {
	return c.delete(ctx, "/me/tracks", map[string]string{"ids": strings.Join(ids, ",")}, nil)
}

func (c *Client) SaveAlbums(ctx context.Context, ids []string) error {
	return c.put(ctx, "/me/albums", map[string]string{"ids": strings.Join(ids, ",")}, nil)
}

func (c *Client) RemoveAlbums(ctx context.Context, ids []string) error {
	return c.delete(ctx, "/me/albums", map[string]string{"ids": strings.Join(ids, ",")}, nil)
}

func (c *Client) CheckSavedTracks(ctx context.Context, ids []string) ([]bool, error) {
	var out []bool
	err := c.get(ctx, "/me/tracks/contains", map[string]string{"ids": strings.Join(ids, ",")}, &out)
	return out, err
}

func (c *Client) TopTracks(ctx context.Context, timeRange string, limit, offset int) (*Paging[Track], error) {
	var out Paging[Track]
	q := pageQuery(limit, offset)
	q["time_range"] = timeRange
	err := c.get(ctx, "/me/top/tracks", q, &out)
	return &out, err
}

func (c *Client) TopArtists(ctx context.Context, timeRange string, limit, offset int) (*Paging[Artist], error) {
	var out Paging[Artist]
	q := pageQuery(limit, offset)
	q["time_range"] = timeRange
	err := c.get(ctx, "/me/top/artists", q, &out)
	return &out, err
}

func pageQuery(limit, offset int) map[string]string {
	return map[string]string{
		"limit":  strconv.Itoa(limit),
		"offset": strconv.Itoa(offset),
	}
}
