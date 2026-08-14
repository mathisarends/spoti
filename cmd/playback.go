package cmd

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/mathisarends/spoti/internal/spotify"
	"github.com/spf13/cobra"
)

func deviceFlag(cmd *cobra.Command) string {
	d, _ := cmd.Flags().GetString("device")
	return d
}

var playCmd = &cobra.Command{
	Use:   "play [uri]",
	Short: "Start or resume playback, optionally on a track/album/playlist URI",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := newClient()
		if err != nil {
			return err
		}
		opts := spotify.PlayOptions{DeviceID: deviceFlag(cmd)}
		requestedURI := ""
		if len(args) > 0 {
			defaultKind, _ := cmd.Flags().GetString("type")
			ref, err := parseSpotifyRef(args[0], defaultKind, "track", "episode", "album", "artist", "playlist", "show")
			if err != nil {
				return err
			}
			if ref.Kind == "track" || ref.Kind == "episode" {
				opts.URIs = []string{ref.URI}
			} else {
				opts.ContextURI = ref.URI
			}
			requestedURI = ref.URI
		}
		if requestedURI == "" {
			state, err := client.PlaybackState(cmd.Context())
			if err != nil {
				return err
			}
			if state.IsPlaying {
				_, _ = fmt.Fprintln(cmd.OutOrStdout(), "Already playing.")
				return nil
			}
		}
		if err := client.Play(cmd.Context(), opts); err != nil {
			if isRestrictionViolation(err) {
				state, stateErr := client.PlaybackState(cmd.Context())
				if stateErr == nil && state.IsPlaying {
					_, _ = fmt.Fprintln(cmd.OutOrStdout(), "Already playing.")
					return nil
				}
				return fmt.Errorf("cannot start playback: Spotify restricted this command on the selected device")
			}
			return err
		}
		_, _ = fmt.Fprintln(cmd.OutOrStdout(), "Playing.")
		return nil
	},
}

var pauseCmd = &cobra.Command{
	Use:   "pause",
	Short: "Pause playback",
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := newClient()
		if err != nil {
			return err
		}
		if err := client.Pause(cmd.Context(), deviceFlag(cmd)); err != nil {
			if isRestrictionViolation(err) {
				state, stateErr := client.PlaybackState(cmd.Context())
				if stateErr == nil && !state.IsPlaying {
					_, _ = fmt.Fprintln(cmd.OutOrStdout(), "Already paused.")
					return nil
				}
				return fmt.Errorf("cannot pause playback: Spotify restricted this command on the selected device")
			}
			return err
		}
		_, _ = fmt.Fprintln(cmd.OutOrStdout(), "Paused.")
		return nil
	},
}

var nextCmd = &cobra.Command{
	Use:   "next",
	Short: "Skip to the next track",
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := newClient()
		if err != nil {
			return err
		}
		if err := client.Next(cmd.Context(), deviceFlag(cmd)); err != nil {
			return err
		}
		_, _ = fmt.Fprintln(cmd.OutOrStdout(), "Skipped to next track.")
		return nil
	},
}

var prevCmd = &cobra.Command{
	Use:   "prev",
	Short: "Skip to the previous track",
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := newClient()
		if err != nil {
			return err
		}
		if err := client.Previous(cmd.Context(), deviceFlag(cmd)); err != nil {
			return err
		}
		_, _ = fmt.Fprintln(cmd.OutOrStdout(), "Skipped to previous track.")
		return nil
	},
}

var seekCmd = &cobra.Command{
	Use:   "seek <ms>",
	Short: "Seek to a position in the current track, in milliseconds",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := newClient()
		if err != nil {
			return err
		}
		ms, err := strconv.Atoi(args[0])
		if err != nil || ms < 0 {
			return fmt.Errorf("invalid position %q: must be a non-negative integer", args[0])
		}
		if err := client.Seek(cmd.Context(), ms, deviceFlag(cmd)); err != nil {
			return err
		}
		_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Position set to %d ms.\n", ms)
		return nil
	},
}

var volumeCmd = &cobra.Command{
	Use:   "volume <0-100>",
	Short: "Set the playback volume",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := newClient()
		if err != nil {
			return err
		}
		percent, err := strconv.Atoi(args[0])
		if err != nil || percent < 0 || percent > 100 {
			return fmt.Errorf("invalid volume %q: must be an integer from 0 to 100", args[0])
		}
		if err := client.SetVolume(cmd.Context(), percent, deviceFlag(cmd)); err != nil {
			return err
		}
		_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Volume set to %d.\n", percent)
		return nil
	},
}

var shuffleCmd = &cobra.Command{
	Use:       "shuffle <on|off>",
	Short:     "Toggle shuffle mode",
	Args:      cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs),
	ValidArgs: []string{"on", "off"},
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := newClient()
		if err != nil {
			return err
		}
		if err := client.SetShuffle(cmd.Context(), args[0] == "on", deviceFlag(cmd)); err != nil {
			return err
		}
		_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Shuffle %s.\n", args[0])
		return nil
	},
}

var repeatCmd = &cobra.Command{
	Use:       "repeat <track|context|off>",
	Short:     "Set repeat mode",
	Args:      cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs),
	ValidArgs: []string{"track", "context", "off"},
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := newClient()
		if err != nil {
			return err
		}
		if err := client.SetRepeat(cmd.Context(), args[0], deviceFlag(cmd)); err != nil {
			return err
		}
		_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Repeat set to %s.\n", args[0])
		return nil
	},
}

var stateCmd = &cobra.Command{
	Use:   "status",
	Short: "Show current playback state",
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
			_, _ = fmt.Fprintln(cmd.OutOrStdout(), "Nothing playing.")
			return nil
		}
		status := "Paused"
		if state.IsPlaying {
			status = "Playing"
		}
		_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s: %s  %s — %s\n", status, outputURI("track", state.Item.ID, state.Item.URI), state.Item.Name, artistNames(state.Item.Artists))
		_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Position: %d/%d ms\n", state.ProgressMs, state.Item.DurationMs)
		_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Device: %s (%s) | Volume: %d%% | Shuffle: %v | Repeat: %s\n", state.Device.Name, state.Device.ID, state.Device.VolumePercent, state.ShuffleState, state.RepeatState)
		return nil
	},
}

func artistNames(artists []spotify.Artist) string {
	names := make([]string, len(artists))
	for i, a := range artists {
		names[i] = a.Name
	}
	return strings.Join(names, ", ")
}

func isRestrictionViolation(err error) bool {
	var apiErr *spotify.APIError
	return errors.As(err, &apiErr) && apiErr.StatusCode == 403 && strings.Contains(strings.ToLower(apiErr.Message), "restriction")
}

func init() {
	playCmd.Flags().String("type", "track", "type for a bare ID: track, episode, album, artist, playlist, or show")
	for _, c := range []*cobra.Command{playCmd, pauseCmd, nextCmd, prevCmd, seekCmd, volumeCmd, shuffleCmd, repeatCmd} {
		c.Flags().String("device", "", "target device ID")
	}
	rootCmd.AddCommand(playCmd, pauseCmd, nextCmd, prevCmd, seekCmd, volumeCmd, shuffleCmd, repeatCmd, stateCmd)
}
