package spotify

import (
	"context"
	"strconv"
)

// PlaybackState returns nil when Spotify has no active player.
func (c *Client) PlaybackState(ctx context.Context) (*PlaybackState, error) {
	var out *PlaybackState
	err := c.get(ctx, "/me/player", map[string]string{"additional_types": "track,episode"}, &out)
	return out, err
}

type PlayOptions struct {
	DeviceID   string
	ContextURI string
	URIs       []string
}

// Play resumes playback when neither a context nor URIs are given.
func (c *Client) Play(ctx context.Context, opts PlayOptions) error {
	body := map[string]any{}
	if opts.ContextURI != "" {
		body["context_uri"] = opts.ContextURI
	}
	if len(opts.URIs) > 0 {
		body["uris"] = opts.URIs
	}
	return c.put(ctx, "/me/player/play", deviceQuery(opts.DeviceID), body)
}

func (c *Client) Pause(ctx context.Context, deviceID string) error {
	return c.put(ctx, "/me/player/pause", deviceQuery(deviceID), nil)
}

func (c *Client) Next(ctx context.Context, deviceID string) error {
	return c.post(ctx, "/me/player/next", deviceQuery(deviceID), nil, nil)
}

func (c *Client) Previous(ctx context.Context, deviceID string) error {
	return c.post(ctx, "/me/player/previous", deviceQuery(deviceID), nil, nil)
}

func (c *Client) Seek(ctx context.Context, positionMs int, deviceID string) error {
	q := deviceQuery(deviceID)
	q["position_ms"] = strconv.Itoa(positionMs)
	return c.put(ctx, "/me/player/seek", q, nil)
}

func (c *Client) SetRepeat(ctx context.Context, state, deviceID string) error {
	q := deviceQuery(deviceID)
	q["state"] = state
	return c.put(ctx, "/me/player/repeat", q, nil)
}

func (c *Client) SetShuffle(ctx context.Context, on bool, deviceID string) error {
	q := deviceQuery(deviceID)
	q["state"] = strconv.FormatBool(on)
	return c.put(ctx, "/me/player/shuffle", q, nil)
}

func (c *Client) SetVolume(ctx context.Context, percent int, deviceID string) error {
	q := deviceQuery(deviceID)
	q["volume_percent"] = strconv.Itoa(percent)
	return c.put(ctx, "/me/player/volume", q, nil)
}

func (c *Client) Queue(ctx context.Context) ([]*Track, error) {
	var out struct {
		Queue []*Track `json:"queue"`
	}
	err := c.get(ctx, "/me/player/queue", nil, &out)
	return out.Queue, err
}

func (c *Client) AddToQueue(ctx context.Context, uris []string, deviceID string) error {
	return inBatches(uris, 1, func(_ int, batch []string) error {
		q := deviceQuery(deviceID)
		q["uri"] = batch[0]
		return c.post(ctx, "/me/player/queue", q, nil, nil)
	})
}

func (c *Client) Devices(ctx context.Context) ([]Device, error) {
	var out struct {
		Devices []Device `json:"devices"`
	}
	err := c.get(ctx, "/me/player/devices", nil, &out)
	return out.Devices, err
}

func (c *Client) TransferPlayback(ctx context.Context, deviceID string, play bool) error {
	return c.put(ctx, "/me/player", nil, map[string]any{
		"device_ids": []string{deviceID},
		"play":       play,
	})
}

func deviceQuery(deviceID string) map[string]string {
	if deviceID == "" {
		return map[string]string{}
	}
	return map[string]string{"device_id": deviceID}
}
