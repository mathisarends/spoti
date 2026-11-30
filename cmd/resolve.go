package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/mathisarends/spoti/internal/spotify"
	"github.com/spf13/cobra"
)

var deviceIDPattern = regexp.MustCompile(`^[0-9a-f]{40}$`)

type resolvedItem struct {
	spotifyRef
	Label string
}

func (r resolvedItem) display() string {
	if r.Label == "" {
		return r.URI
	}
	return r.Label + " (" + r.URI + ")"
}

func (r resolvedItem) fields() map[string]any {
	fields := map[string]any{"uri": r.URI}
	if r.Label != "" {
		fields["name"] = r.Label
	}
	return fields
}

// resolveItems treats args as Spotify references when the first one looks
// like a reference, and otherwise as one search query whose top hit is used.
// Playlist queries prefer your own playlist with exactly that name.
func resolveItems(ctx context.Context, client *spotify.Client, args []string, kind string, allowedKinds ...string) ([]resolvedItem, error) {
	if looksLikeRef(args[0]) {
		items := make([]resolvedItem, len(args))
		for i, arg := range args {
			ref, err := parseSpotifyRef(arg, kind, allowedKinds...)
			if err != nil {
				return nil, err
			}
			items[i] = resolvedItem{spotifyRef: ref}
		}
		return items, nil
	}
	query := strings.Join(args, " ")
	if kind == "playlist" {
		exact, _, err := findOwnPlaylists(ctx, client, query)
		if err != nil {
			return nil, err
		}
		if len(exact) > 0 {
			p := exact[0]
			return []resolvedItem{{spotifyRef{"playlist", p.ID, outputURI("playlist", p.ID, p.URI)}, p.Name}}, nil
		}
	}
	item, err := searchTopHit(ctx, client, query, kind)
	if err != nil {
		return nil, err
	}
	return []resolvedItem{item}, nil
}

func searchTopHit(ctx context.Context, client *spotify.Client, query, kind string) (resolvedItem, error) {
	result, err := client.Search(ctx, query, []string{kind}, 5, 0)
	if err != nil {
		return resolvedItem{}, err
	}
	var candidates []resolvedItem
	add := func(id, uri, label string) {
		candidates = append(candidates, resolvedItem{spotifyRef{kind, id, outputURI(kind, id, uri)}, label})
	}
	switch kind {
	case "track":
		if result.Tracks != nil {
			for _, t := range result.Tracks.Items {
				add(t.ID, t.URI, describeTrack(&t))
			}
		}
	case "album":
		if result.Albums != nil {
			for _, a := range result.Albums.Items {
				add(a.ID, a.URI, a.Name+" — "+artistNames(a.Artists))
			}
		}
	case "artist":
		if result.Artists != nil {
			for _, a := range result.Artists.Items {
				add(a.ID, a.URI, a.Name)
			}
		}
	case "playlist":
		if result.Playlists != nil {
			for _, p := range result.Playlists.Items {
				add(p.ID, p.URI, p.Name+" by "+p.Owner.DisplayName)
			}
		}
	case "show":
		if result.Shows != nil {
			for _, s := range result.Shows.Items {
				add(s.ID, s.URI, s.Name+" — "+s.Publisher)
			}
		}
	case "episode":
		if result.Episodes != nil {
			for _, e := range result.Episodes.Items {
				add(e.ID, e.URI, e.Name)
			}
		}
	}
	// Spotify's search occasionally returns null entries (notably for playlists).
	for _, c := range candidates {
		if c.ID != "" {
			return c, nil
		}
	}
	return resolvedItem{}, fmt.Errorf("no %s found for %q", kind, query)
}

func currentItem(ctx context.Context, client *spotify.Client) (resolvedItem, error) {
	state, err := client.PlaybackState(ctx)
	if err != nil {
		return resolvedItem{}, err
	}
	if state.Item == nil {
		return resolvedItem{}, errors.New("nothing is playing right now")
	}
	if state.Item.Type == "" && state.CurrentlyPlayingType == "episode" {
		state.Item.Type = "episode"
	}
	uri := trackURI(state.Item)
	kind := strings.Split(uri, ":")[1]
	return resolvedItem{spotifyRef{kind, state.Item.ID, uri}, describeTrack(state.Item)}, nil
}

func addDeviceFlag(cmds ...*cobra.Command) {
	for _, c := range cmds {
		c.Flags().String("device", "", "target device name or ID (default: $SPOTI_DEVICE, else the active device)")
	}
}

func deviceTarget(cmd *cobra.Command) string {
	if value, _ := cmd.Flags().GetString("device"); value != "" {
		return value
	}
	return os.Getenv("SPOTI_DEVICE")
}

// resolveDevice turns --device into a device ID. An empty result means
// "let Spotify use the active device".
func resolveDevice(ctx context.Context, cmd *cobra.Command, client *spotify.Client) (string, error) {
	value := deviceTarget(cmd)
	if value == "" || deviceIDPattern.MatchString(value) {
		return value, nil
	}
	devices, err := client.Devices(ctx)
	if err != nil {
		return "", err
	}
	device, err := matchDevice(devices, value)
	return device.ID, err
}

func matchDevice(devices []spotify.Device, value string) (spotify.Device, error) {
	var exact, partial []spotify.Device
	for _, d := range devices {
		if value != "" && d.ID == value {
			return addressableDevice(d)
		}
		if strings.EqualFold(d.Name, value) {
			exact = append(exact, d)
		} else if strings.Contains(strings.ToLower(d.Name), strings.ToLower(value)) {
			partial = append(partial, d)
		}
	}
	matches := partial
	if len(exact) > 0 {
		matches = exact
	}
	switch {
	case len(matches) == 1:
		return addressableDevice(matches[0])
	case len(matches) > 1:
		return spotify.Device{}, fmt.Errorf("device %q is ambiguous: %s", value, deviceNames(matches))
	case len(devices) == 0:
		return spotify.Device{}, errNoDevicesOnline
	}
	return spotify.Device{}, fmt.Errorf("no device matches %q (available: %s)", value, deviceNames(devices))
}

func addressableDevice(device spotify.Device) (spotify.Device, error) {
	if device.ID == "" {
		return spotify.Device{}, fmt.Errorf("Spotify did not supply a device ID for %q", device.Name)
	}
	return device, nil
}

var errNoDevicesOnline = errors.New("no Spotify devices are online: open Spotify on a phone, computer, or speaker first")

func deviceNames(devices []spotify.Device) string {
	names := make([]string, len(devices))
	for i, d := range devices {
		names[i] = fmt.Sprintf("%q", d.Name)
	}
	return strings.Join(names, ", ")
}

// startPlayback plays on the requested or active device. When nothing is
// active and no device was requested, it falls back to the only online
// device, since Spotify refuses to pick an idle device on its own. The
// fallback device is returned, or nil if none was needed.
func startPlayback(ctx context.Context, client *spotify.Client, opts spotify.PlayOptions) (*spotify.Device, error) {
	err := client.Play(ctx, opts)
	var apiErr *spotify.APIError
	if opts.DeviceID != "" || !errors.As(err, &apiErr) || !apiErr.IsNoActiveDevice() {
		return nil, err
	}
	devices, listErr := client.Devices(ctx)
	if listErr != nil {
		return nil, err
	}
	switch len(devices) {
	case 0:
		return nil, &hintError{errNoDevicesOnline.Error(), err}
	case 1:
		device, err := addressableDevice(devices[0])
		if err != nil {
			return nil, err
		}
		opts.DeviceID = device.ID
		return &device, client.Play(ctx, opts)
	}
	return nil, &hintError{"no active Spotify device; pick one with --device: " + deviceNames(devices), err}
}

type playlistRef struct {
	ID   string
	Name string
}

func (p playlistRef) URI() string {
	return "spotify:playlist:" + p.ID
}

func (p playlistRef) display() string {
	if p.Name == "" {
		return p.URI()
	}
	return p.Name + " (" + p.URI() + ")"
}

// resolvePlaylist accepts a playlist reference or the exact (case-insensitive)
// name of one of your playlists. Partial matches are only suggested, never
// used, because most commands that take a playlist modify it.
func resolvePlaylist(ctx context.Context, client *spotify.Client, value string) (playlistRef, error) {
	if looksLikeRef(value) {
		id, err := spotifyID(value, "playlist")
		return playlistRef{ID: id}, err
	}
	exact, partial, err := findOwnPlaylists(ctx, client, value)
	switch {
	case err != nil:
		return playlistRef{}, err
	case len(exact) == 1:
		return playlistRef{ID: exact[0].ID, Name: exact[0].Name}, nil
	case len(exact) > 1:
		return playlistRef{}, fmt.Errorf("several playlists are named %q, pass a URI instead: %s", value, playlistChoices(exact))
	case len(partial) > 0:
		return playlistRef{}, fmt.Errorf("no playlist named %q; did you mean: %s", value, playlistChoices(partial))
	}
	return playlistRef{}, fmt.Errorf("no playlist named %q (see `spoti playlist list`)", value)
}

func findOwnPlaylists(ctx context.Context, client *spotify.Client, name string) (exact, partial []spotify.Playlist, err error) {
	for offset := 0; ; {
		page, err := client.UserPlaylists(ctx, 50, offset)
		if err != nil {
			return nil, nil, err
		}
		for _, p := range page.Items {
			switch {
			case p.ID == "":
			case strings.EqualFold(p.Name, name):
				exact = append(exact, p)
			case strings.Contains(strings.ToLower(p.Name), strings.ToLower(name)):
				partial = append(partial, p)
			}
		}
		offset += len(page.Items)
		if len(page.Items) == 0 || offset >= page.Total {
			return exact, partial, nil
		}
	}
}

func playlistChoices(playlists []spotify.Playlist) string {
	choices := make([]string, len(playlists))
	for i, p := range playlists {
		choices[i] = fmt.Sprintf("%q (%s)", p.Name, outputURI("playlist", p.ID, p.URI))
	}
	return strings.Join(choices, ", ")
}
