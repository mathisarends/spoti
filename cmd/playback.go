package cmd

import (
	"fmt"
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
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := newClient()
		if err != nil {
			return err
		}
		opts := spotify.PlayOptions{DeviceID: deviceFlag(cmd)}
		if len(args) > 0 {
			uri := args[0]
			if strings.Contains(uri, ":track:") {
				opts.URIs = []string{uri}
			} else {
				opts.ContextURI = uri
			}
		}
		if err := client.Play(cmd.Context(), opts); err != nil {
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
		return client.Next(cmd.Context(), deviceFlag(cmd))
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
		return client.Previous(cmd.Context(), deviceFlag(cmd))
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
		var ms int
		if _, err := fmt.Sscanf(args[0], "%d", &ms); err != nil {
			return fmt.Errorf("invalid position %q: %w", args[0], err)
		}
		return client.Seek(cmd.Context(), ms, deviceFlag(cmd))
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
		var percent int
		if _, err := fmt.Sscanf(args[0], "%d", &percent); err != nil {
			return fmt.Errorf("invalid volume %q: %w", args[0], err)
		}
		return client.SetVolume(cmd.Context(), percent, deviceFlag(cmd))
	},
}

var shuffleCmd = &cobra.Command{
	Use:       "shuffle <on|off>",
	Short:     "Toggle shuffle mode",
	Args:      cobra.ExactArgs(1),
	ValidArgs: []string{"on", "off"},
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := newClient()
		if err != nil {
			return err
		}
		return client.SetShuffle(cmd.Context(), args[0] == "on", deviceFlag(cmd))
	},
}

var repeatCmd = &cobra.Command{
	Use:       "repeat <track|context|off>",
	Short:     "Set repeat mode",
	Args:      cobra.ExactArgs(1),
	ValidArgs: []string{"track", "context", "off"},
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := newClient()
		if err != nil {
			return err
		}
		return client.SetRepeat(cmd.Context(), args[0], deviceFlag(cmd))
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
		if state.Item == nil {
			_, _ = fmt.Fprintln(cmd.OutOrStdout(), "Nothing playing.")
			return nil
		}
		status := "Paused"
		if state.IsPlaying {
			status = "Playing"
		}
		_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s: %s — %s\n", status, state.Item.Name, artistNames(state.Item.Artists))
		_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Device: %s | Shuffle: %v | Repeat: %s\n", state.Device.Name, state.ShuffleState, state.RepeatState)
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

func init() {
	for _, c := range []*cobra.Command{playCmd, pauseCmd, nextCmd, prevCmd, seekCmd, volumeCmd, shuffleCmd, repeatCmd} {
		c.Flags().String("device", "", "target device ID")
	}
	rootCmd.AddCommand(playCmd, pauseCmd, nextCmd, prevCmd, seekCmd, volumeCmd, shuffleCmd, repeatCmd, stateCmd)
}
