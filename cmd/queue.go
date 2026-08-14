package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var queueCmd = &cobra.Command{
	Use:   "queue",
	Short: "Manage the playback queue",
}

var queueShowCmd = &cobra.Command{
	Use:   "show",
	Short: "Show the current playback queue",
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := newClient()
		if err != nil {
			return err
		}
		q, err := client.Queue(cmd.Context())
		if err != nil {
			return err
		}
		if q.CurrentlyPlaying != nil {
			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Now playing: %s  %s — %s\n", outputURI("track", q.CurrentlyPlaying.ID, q.CurrentlyPlaying.URI), q.CurrentlyPlaying.Name, artistNames(q.CurrentlyPlaying.Artists))
		}
		for i, t := range q.Queue {
			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%d. %s  %s — %s\n", i+1, outputURI("track", t.ID, t.URI), t.Name, artistNames(t.Artists))
		}
		return nil
	},
}

var queueAddCmd = &cobra.Command{
	Use:   "add <uri>",
	Short: "Add a track or episode to the queue",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		uri, err := spotifyURI(args[0], "track", "track", "episode")
		if err != nil {
			return err
		}
		client, err := newClient()
		if err != nil {
			return err
		}
		if err := client.AddToQueue(cmd.Context(), uri, deviceFlag(cmd)); err != nil {
			return err
		}
		_, _ = fmt.Fprintln(cmd.OutOrStdout(), "Added to queue.")
		return nil
	},
}

func init() {
	queueAddCmd.Flags().String("device", "", "target device ID")
	queueCmd.AddCommand(queueShowCmd, queueAddCmd)
	rootCmd.AddCommand(queueCmd)
}
