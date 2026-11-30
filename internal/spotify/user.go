package spotify

import (
	"context"
	"strconv"
)

func (c *Client) Me(ctx context.Context) (*User, error) {
	var out User
	err := c.get(ctx, "/me", nil, &out)
	return &out, err
}

func (c *Client) TopTracks(ctx context.Context, timeRange string, limit, offset int) (*Paging[*Track], error) {
	var out Paging[*Track]
	q := pageQuery(limit, offset)
	q["time_range"] = timeRange
	err := c.get(ctx, "/me/top/tracks", q, &out)
	return &out, err
}

func (c *Client) TopArtists(ctx context.Context, timeRange string, limit, offset int) (*Paging[*Artist], error) {
	var out Paging[*Artist]
	q := pageQuery(limit, offset)
	q["time_range"] = timeRange
	err := c.get(ctx, "/me/top/artists", q, &out)
	return &out, err
}

// RecentlyPlayed returns plays before the given cursor, or the latest ones if
// it is empty.
func (c *Client) RecentlyPlayed(ctx context.Context, limit int, before string) (*PlayHistory, error) {
	var out PlayHistory
	err := c.get(ctx, "/me/player/recently-played", map[string]string{
		"limit":  strconv.Itoa(limit),
		"before": before,
	}, &out)
	return &out, err
}
