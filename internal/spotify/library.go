package spotify

import (
	"context"
	"fmt"
	"net/http"
	"slices"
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
	type saved struct {
		Value Show `json:"show"`
	}
	var out Paging[saved]
	if err := c.get(ctx, "/me/shows", pageQuery(limit, offset), &out); err != nil {
		return nil, err
	}
	return unwrapPage(out, func(v saved) Show { return v.Value }), nil
}

func (c *Client) SavedEpisodes(ctx context.Context, limit, offset int) (*Paging[Episode], error) {
	type saved struct {
		Value Episode `json:"episode"`
	}
	var out Paging[saved]
	if err := c.get(ctx, "/me/episodes", pageQuery(limit, offset), &out); err != nil {
		return nil, err
	}
	return unwrapPage(out, func(v saved) Episode { return v.Value }), nil
}

func libraryQuery(kind string, ids []string) map[string]string {
	uris := make([]string, len(ids))
	for i, id := range ids {
		uris[i] = "spotify:" + kind + ":" + id
	}
	return map[string]string{"uris": strings.Join(uris, ",")}
}

const libraryBatchSize = 40

func (c *Client) mutateLibrary(ctx context.Context, method, kind string, ids []string) error {
	completed := 0
	for batch := range slices.Chunk(ids, libraryBatchSize) {
		if err := c.request(ctx, method, "/me/library", libraryQuery(kind, batch), nil, nil); err != nil {
			if completed > 0 {
				return fmt.Errorf("updated %d of %d library items: %w", completed, len(ids), err)
			}
			return err
		}
		completed += len(batch)
	}
	return nil
}

func (c *Client) SaveTracks(ctx context.Context, ids []string) error {
	return c.mutateLibrary(ctx, http.MethodPut, "track", ids)
}

func (c *Client) RemoveTracks(ctx context.Context, ids []string) error {
	return c.mutateLibrary(ctx, http.MethodDelete, "track", ids)
}

func (c *Client) SaveAlbums(ctx context.Context, ids []string) error {
	return c.mutateLibrary(ctx, http.MethodPut, "album", ids)
}

func (c *Client) RemoveAlbums(ctx context.Context, ids []string) error {
	return c.mutateLibrary(ctx, http.MethodDelete, "album", ids)
}

func (c *Client) CheckSavedTracks(ctx context.Context, ids []string) ([]bool, error) {
	out := make([]bool, 0, len(ids))
	for batch := range slices.Chunk(ids, libraryBatchSize) {
		var saved []bool
		if err := c.get(ctx, "/me/library/contains", libraryQuery("track", batch), &saved); err != nil {
			return nil, err
		}
		out = append(out, saved...)
	}
	return out, nil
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
