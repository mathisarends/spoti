package spotify

import (
	"context"
	"strconv"
	"strings"
)

func (c *Client) Search(ctx context.Context, query string, types []string, limit, offset int) (*SearchResult, error) {
	var out SearchResult
	err := c.get(ctx, "/search", map[string]string{
		"q":      query,
		"type":   strings.Join(types, ","),
		"limit":  strconv.Itoa(limit),
		"offset": strconv.Itoa(offset),
	}, &out)
	return &out, err
}
