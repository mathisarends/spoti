package cmd

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/mathisarends/spoti/internal/spotify"
	"github.com/spf13/cobra"
)

var playableKinds = []string{"track", "episode", "album", "artist", "playlist"}

var playCmd = &cobra.Command{
	Use:     "play [uri|url|id|search text...]",
	Aliases: []string{"resume"},
	Short:   "Resume playback, or play an item or the top search hit",
	Long: `Resume playback, or play an item or the top search hit.

Without arguments, playback resumes (a no-op if already playing). A track or
episode plays on its own; an album, artist, or playlist plays as a
context. Anything that is not a URI, URL, or 22-character ID is searched for
(as --type, default track) and the top hit is played. Several track/episode
references play as one list.

If no device is active and exactly one is online, playback starts there.`,
	Example: `  spoti play
  spoti play bohemian rhapsody
  spoti play abbey road --type album
  spoti play lofi beats --type playlist --shuffle
  spoti play spotify:album:4LH4d3cOWNNsVw41Gqt2kv
  spoti play https://open.spotify.com/track/4u7EnebtmKWzUH433cf5Qv --device kitchen`,
	Args: cobra.ArbitraryArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		requestedKind, _ := cmd.Flags().GetString("type")
		kind, ok := normalizeKind(requestedKind, playableKinds...)
		if !ok {
			return usageErrorf("invalid --type %q (want %s)", requestedKind, strings.Join(playableKinds, "|"))
		}
		shuffle, _ := cmd.Flags().GetBool("shuffle")
		client, err := newClient()
		if err != nil {
			return err
		}
		ctx := cmd.Context()
		deviceID, err := resolveDevice(ctx, cmd, client)
		if err != nil {
			return err
		}
		opts := spotify.PlayOptions{DeviceID: deviceID}

		var items []resolvedItem
		if len(args) == 0 {
			state, err := client.PlaybackState(ctx)
			if err != nil {
				return err
			}
			if state.IsPlaying && matchesPlaybackDevice(state, deviceID) && !shuffle {
				return writeResult(cmd, "Already playing.", map[string]any{"already": true})
			}
		} else {
			if items, err = resolveItems(ctx, client, args, kind, playableKinds...); err != nil {
				return err
			}
			if opts, err = playOptionsFor(items, deviceID); err != nil {
				return err
			}
		}

		// Shuffle is set first so a new context starts shuffled; without an
		// active device that fails, so it is retried once playback runs.
		shuffleErr := errors.New("shuffle not set")
		if shuffle {
			shuffleErr = client.SetShuffle(ctx, true, deviceID)
		}
		fallbackDevice, err := startPlayback(ctx, client, opts)
		if err != nil {
			var apiErr *spotify.APIError
			if errors.As(err, &apiErr) && apiErr.IsRestrictionViolated() {
				if state, stateErr := client.PlaybackState(ctx); stateErr == nil && matchesPlaybackDevice(state, deviceID) && state.IsPlaying && len(items) == 0 && (!shuffle || shuffleErr == nil) {
					return writeResult(cmd, "Already playing.", map[string]any{"already": true})
				}
				return &hintError{"cannot start playback: Spotify restricted this command on the selected device", err}
			}
			return err
		}
		if shuffle && shuffleErr != nil {
			if fallbackDevice != nil {
				deviceID = fallbackDevice.ID
			}
			if err := client.SetShuffle(ctx, true, deviceID); err != nil {
				return err
			}
		}

		message, fields := "Playing", map[string]any{}
		switch len(items) {
		case 0:
		case 1:
			message += " " + items[0].display()
			fields = items[0].fields()
		default:
			message += fmt.Sprintf(" %d items", len(items))
			fields["uris"] = opts.URIs
		}
		if fallbackDevice != nil {
			message += " on " + fallbackDevice.Name
			fields["device"] = fallbackDevice.Name
		}
		if shuffle {
			message += " (shuffle on)"
			fields["shuffle"] = true
		}
		return writeResult(cmd, message+".", fields)
	},
}

func matchesPlaybackDevice(state *spotify.PlaybackState, deviceID string) bool {
	return deviceID == "" || state.Device.ID == deviceID
}

// Spotify exposes playback state only for the active device.
func playbackStateFor(ctx context.Context, client *spotify.Client, deviceID string) (*spotify.PlaybackState, error) {
	state, err := client.PlaybackState(ctx)
	if err != nil {
		return nil, err
	}
	if !matchesPlaybackDevice(state, deviceID) {
		return nil, fmt.Errorf("playback state is unavailable for inactive device %q", deviceID)
	}
	return state, nil
}

func playOptionsFor(items []resolvedItem, deviceID string) (spotify.PlayOptions, error) {
	opts := spotify.PlayOptions{DeviceID: deviceID}
	for _, item := range items {
		if item.Kind != "track" && item.Kind != "episode" {
			if len(items) > 1 {
				return opts, usageErrorf("%s is a %s; only tracks and episodes can be played as a list", item.URI, item.Kind)
			}
			opts.ContextURI = item.URI
			return opts, nil
		}
		opts.URIs = append(opts.URIs, item.URI)
	}
	return opts, nil
}

var pauseCmd = &cobra.Command{
	Use:   "pause",
	Short: "Pause playback",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := newClient()
		if err != nil {
			return err
		}
		ctx := cmd.Context()
		deviceID, err := resolveDevice(ctx, cmd, client)
		if err != nil {
			return err
		}
		return pause(cmd, client, deviceID)
	},
}

func pause(cmd *cobra.Command, client *spotify.Client, deviceID string) error {
	ctx := cmd.Context()
	if err := client.Pause(ctx, deviceID); err != nil {
		var apiErr *spotify.APIError
		if errors.As(err, &apiErr) && apiErr.IsRestrictionViolated() {
			if state, stateErr := client.PlaybackState(ctx); stateErr == nil && matchesPlaybackDevice(state, deviceID) && !state.IsPlaying {
				return writeResult(cmd, "Already paused.", map[string]any{"already": true})
			}
			return &hintError{"cannot pause playback: Spotify restricted this command on the selected device", err}
		}
		return err
	}
	return writeResult(cmd, "Paused.", nil)
}

var toggleCmd = &cobra.Command{
	Use:   "toggle",
	Short: "Pause if playing, otherwise resume",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := newClient()
		if err != nil {
			return err
		}
		ctx := cmd.Context()
		deviceID, err := resolveDevice(ctx, cmd, client)
		if err != nil {
			return err
		}
		state, err := client.PlaybackState(ctx)
		if err != nil {
			return err
		}
		if state.IsPlaying && matchesPlaybackDevice(state, deviceID) {
			return pause(cmd, client, deviceID)
		}
		fallbackDevice, err := startPlayback(ctx, client, spotify.PlayOptions{DeviceID: deviceID})
		if err != nil {
			return err
		}
		if fallbackDevice != nil {
			return writeResult(cmd, "Playing on "+fallbackDevice.Name+".", map[string]any{"device": fallbackDevice.Name})
		}
		return writeResult(cmd, "Playing.", nil)
	},
}

var nextCmd = &cobra.Command{
	Use:     "next",
	Aliases: []string{"skip"},
	Short:   "Skip to the next track",
	Args:    cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return deviceAction(cmd, func(ctx context.Context, client *spotify.Client, deviceID string) error {
			return client.Next(ctx, deviceID)
		}, "Skipped to next track.")
	},
}

var prevCmd = &cobra.Command{
	Use:     "prev",
	Aliases: []string{"previous", "back"},
	Short:   "Skip to the previous track",
	Args:    cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return deviceAction(cmd, func(ctx context.Context, client *spotify.Client, deviceID string) error {
			return client.Previous(ctx, deviceID)
		}, "Skipped to previous track.")
	},
}

func deviceAction(cmd *cobra.Command, action func(context.Context, *spotify.Client, string) error, message string) error {
	client, err := newClient()
	if err != nil {
		return err
	}
	deviceID, err := resolveDevice(cmd.Context(), cmd, client)
	if err != nil {
		return err
	}
	if err := action(cmd.Context(), client, deviceID); err != nil {
		return err
	}
	return writeResult(cmd, message, nil)
}

var seekCmd = &cobra.Command{
	Use:   "seek <position>",
	Short: "Seek within the current item",
	Long: `Seek within the current item.

<position> is milliseconds (90000), clock time (1:30, 1:02:03), or a duration
(90s, 1m30s). A leading + or - seeks relative to the current position.`,
	Example: `  spoti seek 1:30
  spoti seek +30s
  spoti seek -10s
  spoti seek 0`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		ms, sign, err := parsePosition(args[0])
		if err != nil {
			return err
		}
		client, err := newClient()
		if err != nil {
			return err
		}
		ctx := cmd.Context()
		deviceID, err := resolveDevice(ctx, cmd, client)
		if err != nil {
			return err
		}
		if sign != 0 {
			state, err := playbackStateFor(ctx, client, deviceID)
			if err != nil {
				return err
			}
			if state.Item == nil {
				return errors.New("nothing is playing right now")
			}
			ms = min(max(state.ProgressMs+sign*ms, 0), state.Item.DurationMs)
		}
		if err := client.Seek(ctx, ms, deviceID); err != nil {
			return err
		}
		return writeResult(cmd, "Position set to "+formatDuration(ms)+".", map[string]any{"position_ms": ms})
	},
}

// parsePosition returns the position in ms and a sign: 0 for absolute,
// +1/-1 for a relative seek.
func parsePosition(value string) (int, int, error) {
	raw := strings.TrimSpace(value)
	sign := 0
	if strings.HasPrefix(raw, "+") || strings.HasPrefix(raw, "-") {
		sign = map[byte]int{'+': 1, '-': -1}[raw[0]]
		raw = raw[1:]
	}
	invalid := usageErrorf("invalid position %q: use milliseconds (90000), clock time (1:30), or a duration (90s); prefix + or - to seek relatively", value)

	if ms, err := strconv.Atoi(raw); err == nil {
		if ms < 0 {
			return 0, 0, invalid
		}
		return ms, sign, nil
	}
	if strings.Contains(raw, ":") {
		parts := strings.Split(raw, ":")
		if len(parts) > 3 {
			return 0, 0, invalid
		}
		total := 0
		for i, part := range parts {
			n, err := strconv.Atoi(part)
			if err != nil || n < 0 || (i > 0 && n >= 60) {
				return 0, 0, invalid
			}
			total = total*60 + n
		}
		return total * 1000, sign, nil
	}
	d, err := time.ParseDuration(raw)
	if err != nil || d < 0 {
		return 0, 0, invalid
	}
	return int(d.Milliseconds()), sign, nil
}

var volumeCmd = &cobra.Command{
	Use:     "volume [0-100|+N|-N]",
	Aliases: []string{"vol"},
	Short:   "Show or set the playback volume",
	Long: `Show or set the playback volume.

Without an argument, prints the current volume. A leading + or - changes the
volume relative to the current level, clamped to 0-100.`,
	Example: `  spoti volume
  spoti volume 40
  spoti volume +10
  spoti volume -10`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		var level, sign int
		if len(args) == 1 {
			var err error
			if level, sign, err = parseVolume(args[0]); err != nil {
				return err
			}
		}
		client, err := newClient()
		if err != nil {
			return err
		}
		ctx := cmd.Context()
		deviceID, err := resolveDevice(ctx, cmd, client)
		if err != nil {
			return err
		}
		if len(args) == 0 || sign != 0 {
			device, err := targetDevice(ctx, client, deviceID)
			if err != nil {
				return err
			}
			if len(args) == 0 {
				if written, err := writeJSON(cmd, map[string]any{"volume_percent": device.VolumePercent, "device": device}); written || err != nil {
					return err
				}
				printf(cmd, "Volume: %d%% (%s)\n", device.VolumePercent, device.Name)
				return nil
			}
			level = min(max(device.VolumePercent+sign*level, 0), 100)
		}
		if err := client.SetVolume(ctx, level, deviceID); err != nil {
			return err
		}
		return writeResult(cmd, fmt.Sprintf("Volume set to %d%%.", level), map[string]any{"volume_percent": level})
	},
}

func parseVolume(value string) (int, int, error) {
	raw := strings.TrimSuffix(strings.TrimSpace(value), "%")
	sign := 0
	if strings.HasPrefix(raw, "+") || strings.HasPrefix(raw, "-") {
		sign = map[byte]int{'+': 1, '-': -1}[raw[0]]
		raw = raw[1:]
	}
	level, err := strconv.Atoi(raw)
	if err != nil || level < 0 || level > 100 {
		return 0, 0, usageErrorf("invalid volume %q: must be 0-100, or +N/-N to change it relatively", value)
	}
	return level, sign, nil
}

func targetDevice(ctx context.Context, client *spotify.Client, deviceID string) (spotify.Device, error) {
	devices, err := client.Devices(ctx)
	if err != nil {
		return spotify.Device{}, err
	}
	for _, d := range devices {
		if (deviceID != "" && d.ID == deviceID) || (deviceID == "" && d.IsActive) {
			return d, nil
		}
	}
	if deviceID != "" {
		return spotify.Device{}, fmt.Errorf("device %s is not online", deviceID)
	}
	return spotify.Device{}, &spotify.APIError{StatusCode: 404, Message: "No active device found", Reason: "NO_ACTIVE_DEVICE"}
}

var shuffleCmd = &cobra.Command{
	Use:       "shuffle [on|off|toggle]",
	Short:     "Show or set shuffle mode",
	Args:      cobra.MatchAll(cobra.MaximumNArgs(1), cobra.OnlyValidArgs),
	ValidArgs: []string{"on", "off", "toggle"},
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := newClient()
		if err != nil {
			return err
		}
		ctx := cmd.Context()
		deviceID, err := resolveDevice(ctx, cmd, client)
		if err != nil {
			return err
		}
		var on bool
		if len(args) == 0 || args[0] == "toggle" {
			state, err := playbackStateFor(ctx, client, deviceID)
			if err != nil {
				return err
			}
			if len(args) == 0 {
				if written, err := writeJSON(cmd, map[string]any{"shuffle": state.ShuffleState}); written || err != nil {
					return err
				}
				printf(cmd, "Shuffle: %s\n", onOff(state.ShuffleState))
				return nil
			}
			on = !state.ShuffleState
		} else {
			on = args[0] == "on"
		}
		if err := client.SetShuffle(ctx, on, deviceID); err != nil {
			return err
		}
		return writeResult(cmd, "Shuffle "+onOff(on)+".", map[string]any{"shuffle": on})
	},
}

func onOff(on bool) string {
	if on {
		return "on"
	}
	return "off"
}

var repeatAliases = map[string]string{"one": "track", "all": "context"}

var repeatCmd = &cobra.Command{
	Use:   "repeat [off|track|context]",
	Short: "Show or set repeat mode",
	Long: `Show or set repeat mode.

"one" is accepted for track and "all" for context.`,
	Args:      cobra.MatchAll(cobra.MaximumNArgs(1), cobra.OnlyValidArgs),
	ValidArgs: []string{"off", "track", "context", "one", "all"},
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := newClient()
		if err != nil {
			return err
		}
		ctx := cmd.Context()
		deviceID, err := resolveDevice(ctx, cmd, client)
		if err != nil {
			return err
		}
		if len(args) == 0 {
			state, err := playbackStateFor(ctx, client, deviceID)
			if err != nil {
				return err
			}
			if written, err := writeJSON(cmd, map[string]any{"repeat": state.RepeatState}); written || err != nil {
				return err
			}
			printf(cmd, "Repeat: %s\n", state.RepeatState)
			return nil
		}
		mode := args[0]
		if alias, ok := repeatAliases[mode]; ok {
			mode = alias
		}

		if err := client.SetRepeat(ctx, mode, deviceID); err != nil {
			return err
		}
		return writeResult(cmd, "Repeat set to "+mode+".", map[string]any{"repeat": mode})
	},
}

var statusCmd = &cobra.Command{
	Use:     "status",
	Aliases: []string{"now", "current", "np"},
	Short:   "Show what is playing, where, and how",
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
		if written, err := writeJSON(cmd, state); written || err != nil {
			return err
		}
		if state.Item == nil {
			printf(cmd, "Nothing playing.\n")
			return nil
		}
		if state.Item.Type == "" && state.CurrentlyPlayingType == "episode" {
			state.Item.Type = "episode"
		}
		status := "Paused"
		if state.IsPlaying {
			status = "Playing"
		}
		field := func(label, value string) { printf(cmd, "%-9s %s\n", label+":", value) }
		field(status, describeTrack(state.Item))
		if state.Item.Album.Name != "" {
			field("Album", state.Item.Album.Name)
		}
		field("Time", formatDuration(state.ProgressMs)+" / "+formatDuration(state.Item.DurationMs))
		device := state.Device.Name
		if state.Device.Type != "" {
			device += " (" + state.Device.Type + ")"
		}
		field("Device", fmt.Sprintf("%s | Volume: %d%%", device, state.Device.VolumePercent))
		field("Shuffle", onOff(state.ShuffleState)+" | Repeat: "+state.RepeatState)
		field("URI", trackURI(state.Item))
		if state.Context != nil && state.Context.URI != "" {
			field("Context", state.Context.URI)
		}
		return nil
	},
}

func init() {
	playCmd.Flags().StringP("type", "t", "track", "kind for a bare ID or search text: "+strings.Join(playableKinds, ", "))
	playCmd.Flags().Bool("shuffle", false, "turn shuffle on before playing")
	addDeviceFlag(playCmd, pauseCmd, toggleCmd, nextCmd, prevCmd, seekCmd, volumeCmd, shuffleCmd, repeatCmd)
	rootCmd.AddCommand(playCmd, pauseCmd, toggleCmd, nextCmd, prevCmd, seekCmd, volumeCmd, shuffleCmd, repeatCmd, statusCmd)
}
