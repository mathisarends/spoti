package spotify

import (
	"context"
	"strings"
)

func (c *Client) Me(ctx context.Context) (*User, error) {
	var out User
	err := c.get(ctx, "/me", nil, &out)
	return &out, err
}

func (c *Client) GetUser(ctx context.Context, userID string) (*User, error) {
	var out User
	err := c.get(ctx, "/users/"+userID, nil, &out)
	return &out, err
}

func (c *Client) Follow(ctx context.Context, kind string, ids []string) error {
	return c.put(ctx, "/me/following", map[string]string{"type": kind}, map[string]any{"ids": ids})
}

func (c *Client) Unfollow(ctx context.Context, kind string, ids []string) error {
	return c.delete(ctx, "/me/following", map[string]string{"type": kind}, map[string]any{"ids": ids})
}

func (c *Client) CheckFollowing(ctx context.Context, kind string, ids []string) ([]bool, error) {
	var out []bool
	err := c.get(ctx, "/me/following/contains", map[string]string{
		"type": kind,
		"ids":  strings.Join(ids, ","),
	}, &out)
	return out, err
}
