package cmd

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/mathisarends/spoti/internal/spotify"
	"github.com/spf13/cobra"
)

func newPlayerCmd() *cobra.Command {
	return group("player", "Read and control playback",
		playerStatusCmd(), playerPlayCmd(), playerResumeCmd(), playerPauseCmd(),
		playerSkipCmd("next", "Skip to the next item", (*spotify.Client).Next),
		playerSkipCmd("prev", "Skip to the previous item", (*spotify.Client).Previous),
		playerSeekCmd(), playerSetCmd())
}

// playbackStatus keeps unknown values null, so an idle player is never
// mistaken for one with shuffle off or volume 0.
type playbackStatus struct {
	IsPlaying  bool            `json:"is_playing"`
	Item       item            `json:"item"`
	ProgressMs *int            `json:"progress_ms"`
	ContextURI *string         `json:"context_uri"`
	Shuffle    *string         `json:"shuffle"`
	Repeat     *string         `json:"repeat"`
	Device     *spotify.Device `json:"device"`
}

func newPlaybackStatus(state *spotify.PlaybackState) playbackStatus {
	if state == nil {
		return playbackStatus{}
	}
	status := playbackStatus{
		IsPlaying: state.IsPlaying,
		Item:      currentItem(state),
		Shuffle:   ptr(onOff(state.ShuffleState)),
		Repeat:    &state.RepeatState,
		Device:    &state.Device,
	}
	if status.Item != nil {
		status.ProgressMs = &state.ProgressMs
	}
	if state.Context != nil && state.Context.URI != "" {
		status.ContextURI = &state.Context.URI
	}
	return status
}

func onOff(on bool) string {
	if on {
		return "on"
	}
	return "off"
}

func (s playbackStatus) text() string {
	if s.Device == nil {
		return "No active player."
	}
	verb := "Paused"
	if s.IsPlaying {
		verb = "Playing"
	}
	var b strings.Builder
	if s.Item == nil {
		fmt.Fprintf(&b, "%s: unknown item\n", verb)
	} else {
		fmt.Fprintf(&b, "%s: %s\nPosition: %s\n", verb, itemLine(s.Item), formatDuration(*s.ProgressMs))
	}
	fmt.Fprintf(&b, "Device: %s\nShuffle: %s\nRepeat: %s", deviceLine(*s.Device), *s.Shuffle, *s.Repeat)
	if s.ContextURI != nil {
		fmt.Fprintf(&b, "\nContext: %s", *s.ContextURI)
	}
	return b.String()
}

func playerStatusCmd() *cobra.Command {
	return leaf(effectRead, &cobra.Command{
		Use:   "status",
		Short: "Show what is playing, where, and with which settings",
		Long: `Show what is playing, where, and with which settings.

Without an active player every field but is_playing is null.`,
		Example: "  spoti player status --json",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := newClient()
			if err != nil {
				return err
			}
			state, err := client.PlaybackState(cmd.Context())
			if err != nil {
				return err
			}
			status := newPlaybackStatus(state)
			return writeRead(cmd, status, status.text())
		},
	})
}

type playResult struct {
	URIs     []string `json:"uris"`
	DeviceID *string  `json:"device_id"`
}

func playerPlayCmd() *cobra.Command {
	cmd := leaf(effectIdempotent, &cobra.Command{
		Use:   "play <ref...>",
		Short: "Play tracks and episodes, or one album, artist, or playlist",
		Long: `Play tracks and episodes, or one album, artist, or playlist.

Several references must all be tracks or episodes. Use player resume to
continue what was playing before.`,
		Example: `  spoti player play spotify:album:4LH4d3cOWNNsVw41Gqt2kv
  spoti player play https://open.spotify.com/track/4u7EnebtmKWzUH433cf5Qv`,
		Args: cobra.MinimumNArgs(1),
	})
	device := deviceFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		refs, err := parseRefs(args, playableKinds...)
		if err != nil {
			return err
		}
		opts, err := playOptions(refs, device.id())
		if err != nil {
			return err
		}
		client, err := newClient()
		if err != nil {
			return err
		}
		ctx := cmd.Context()
		if err := client.Play(ctx, opts); err != nil {
			return withDeviceHint(ctx, client, err)
		}
		return writeChange(cmd, playResult{uris(refs), device.output()}, "Playing "+strings.Join(uris(refs), ", ")+".")
	}
	return cmd
}

func playOptions(refs []ref, deviceID string) (spotify.PlayOptions, error) {
	opts := spotify.PlayOptions{DeviceID: deviceID}
	if len(refs) == 1 && !isSingleItem(refs[0]) {
		opts.ContextURI = refs[0].URI()
		return opts, nil
	}
	for _, r := range refs {
		if !isSingleItem(r) {
			return opts, usageErrorf("%s is a %s; only tracks and episodes can be played as a list", r.URI(), r.Kind)
		}
	}
	opts.URIs = uris(refs)
	return opts, nil
}

func isSingleItem(r ref) bool { return r.Kind == "track" || r.Kind == "episode" }

type playStateResult struct {
	Already  bool    `json:"already"`
	DeviceID *string `json:"device_id"`
}

func playerResumeCmd() *cobra.Command {
	return playStateCmd("resume", "Resume playback (no-op if already playing)", true, "playing",
		func(client *spotify.Client, ctx context.Context, deviceID string) error {
			return client.Play(ctx, spotify.PlayOptions{DeviceID: deviceID})
		})
}

func playerPauseCmd() *cobra.Command {
	return playStateCmd("pause", "Pause playback (no-op if already paused)", false, "paused", (*spotify.Client).Pause)
}

// playStateCmd builds a command that reaches a playing or paused state and
// reports whether the player already was in it.
func playStateCmd(name, short string, wantPlaying bool, stateName string, apply func(*spotify.Client, context.Context, string) error) *cobra.Command {
	cmd := leaf(effectIdempotent, &cobra.Command{
		Use:     name,
		Short:   short,
		Example: "  spoti player " + name,
		Args:    cobra.NoArgs,
	})
	device := deviceFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		client, err := newClient()
		if err != nil {
			return err
		}
		ctx := cmd.Context()
		state, err := client.PlaybackState(ctx)
		if err != nil {
			return err
		}
		onTarget := state != nil && (device.id() == "" || state.Device.ID == device.id())
		if onTarget && state.IsPlaying == wantPlaying {
			return writeChange(cmd, playStateResult{true, device.output()}, "Already "+stateName+".")
		}
		if err := apply(client, ctx, device.id()); err != nil {
			return withDeviceHint(ctx, client, err)
		}
		return writeChange(cmd, playStateResult{false, device.output()}, "Now "+stateName+".")
	}
	return cmd
}

type deviceResult struct {
	DeviceID *string `json:"device_id"`
}

func playerSkipCmd(name, short string, skip func(*spotify.Client, context.Context, string) error) *cobra.Command {
	cmd := leaf(effectNonIdempotent, &cobra.Command{
		Use:     name,
		Short:   short,
		Example: "  spoti player " + name,
		Args:    cobra.NoArgs,
	})
	device := deviceFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		client, err := newClient()
		if err != nil {
			return err
		}
		ctx := cmd.Context()
		if err := skip(client, ctx, device.id()); err != nil {
			return withDeviceHint(ctx, client, err)
		}
		return writeChange(cmd, deviceResult{device.output()}, "Skipped.")
	}
	return cmd
}

type seekResult struct {
	PositionMs int     `json:"position_ms"`
	DeviceID   *string `json:"device_id"`
}

func playerSeekCmd() *cobra.Command {
	cmd := leaf(effectIdempotent, &cobra.Command{
		Use:   "seek <position>",
		Short: "Jump to an absolute position in the current item",
		Long: `Jump to an absolute position in the current item.

<position> is a duration with units, such as 90s, 1m30s, or 1500ms.`,
		Example: "  spoti player seek 1m30s",
		Args:    cobra.ExactArgs(1),
	})
	device := deviceFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		ms, err := parsePosition(args[0])
		if err != nil {
			return err
		}
		client, err := newClient()
		if err != nil {
			return err
		}
		ctx := cmd.Context()
		if err := client.Seek(ctx, ms, device.id()); err != nil {
			return withDeviceHint(ctx, client, err)
		}
		return writeChange(cmd, seekResult{ms, device.output()}, "Position set to "+formatDuration(ms)+".")
	}
	return cmd
}

func parsePosition(value string) (int, error) {
	d, err := time.ParseDuration(value)
	isUnsigned := value != "" && value[0] >= '0' && value[0] <= '9'
	// time.ParseDuration accepts "0" without a unit.
	if err != nil || !isUnsigned || value == "0" || d.Milliseconds() > math.MaxInt32 {
		return 0, usageErrorf("invalid position %q: pass an absolute duration with units, such as 90s or 1m30s", value)
	}
	return int(d.Milliseconds()), nil
}

type setResult struct {
	Volume   *int    `json:"volume"`
	Shuffle  *string `json:"shuffle"`
	Repeat   *string `json:"repeat"`
	DeviceID *string `json:"device_id"`
}

type playerChange struct {
	name  string
	apply func() error
}

func playerSetCmd() *cobra.Command {
	cmd := leaf(effectIdempotent, &cobra.Command{
		Use:   "set",
		Short: "Set volume, shuffle, or repeat",
		Long: `Set volume, shuffle, or repeat.

At least one setting is required. They are applied in the order volume,
shuffle, repeat; if one fails, error.applied names the ones already in effect.
Read the current values with player status.`,
		Example: "  spoti player set --volume 40 --shuffle on --repeat context",
	})
	volume := optionalIntFlag(cmd, "volume", "volume in percent", 0, 100)
	shuffle := enumFlag(cmd, "shuffle", "", "shuffle mode", "on", "off")
	repeat := enumFlag(cmd, "repeat", "", "repeat mode", "off", "track", "context")
	device := deviceFlag(cmd)
	cmd.Args = func(cmd *cobra.Command, args []string) error {
		if err := cobra.NoArgs(cmd, args); err != nil {
			return err
		}
		if volume.value == nil && shuffle.value == "" && repeat.value == "" {
			return usageErrorf("pass at least one of --volume, --shuffle, --repeat")
		}
		return nil
	}
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		client, err := newClient()
		if err != nil {
			return err
		}
		ctx := cmd.Context()
		result := setResult{DeviceID: device.output()}
		var changes []playerChange
		if volume.value != nil {
			result.Volume = volume.value
			changes = append(changes, playerChange{"volume", func() error { return client.SetVolume(ctx, *volume.value, device.id()) }})
		}
		if shuffle.value != "" {
			result.Shuffle = &shuffle.value
			changes = append(changes, playerChange{"shuffle", func() error { return client.SetShuffle(ctx, shuffle.value == "on", device.id()) }})
		}
		if repeat.value != "" {
			result.Repeat = &repeat.value
			changes = append(changes, playerChange{"repeat", func() error { return client.SetRepeat(ctx, repeat.value, device.id()) }})
		}
		var applied []string
		for _, change := range changes {
			if err := change.apply(); err != nil {
				err = withDeviceHint(ctx, client, err)
				if len(applied) > 0 {
					return &spotify.PartialError{Applied: applied, Total: len(changes), Err: err}
				}
				return err
			}
			applied = append(applied, change.name)
		}
		return writeChange(cmd, result, "Set "+strings.Join(applied, ", ")+".")
	}
	return cmd
}

// withDeviceHint lists the online devices when no device was active, since
// picking one on the caller's behalf would be a guess.
func withDeviceHint(ctx context.Context, client *spotify.Client, err error) error {
	var apiErr *spotify.APIError
	if !errors.As(err, &apiErr) || !apiErr.IsNoActiveDevice() {
		return err
	}
	devices, listErr := client.Devices(ctx)
	if listErr != nil {
		return err
	}
	if len(devices) == 0 {
		return &codedError{codeNoActiveDevice, "no Spotify device is online: open Spotify on a phone, computer, or speaker first", err}
	}
	choices := make([]string, len(devices))
	for i, d := range devices {
		choices[i] = fmt.Sprintf("%s (%s)", d.ID, d.Name)
	}
	return &codedError{codeNoActiveDevice, "no Spotify device is active; pass --device with one of: " + strings.Join(choices, ", "), err}
}
