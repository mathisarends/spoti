package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

var queueCmd = groupCommand("queue", "Show and add to the playback queue", "q")

var queueShowCmd = &cobra.Command{
	Use:     "show",
	Aliases: []string{"list", "ls"},
	Short:   "Show the currently playing item and the upcoming queue",
	Args:    cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		limit, err := limitValue(cmd, 50)
		if err != nil {
			return err
		}
		client, err := newClient()
		if err != nil {
			return err
		}
		q, err := client.Queue(cmd.Context())
		if err != nil {
			return err
		}
		if limit < len(q.Queue) {
			q.Queue = q.Queue[:limit]
		}
		if written, err := writeJSON(cmd, q); written || err != nil {
			return err
		}
		if q.CurrentlyPlaying != nil {
			printf(cmd, "Now playing: %s  %s\n", trackURI(q.CurrentlyPlaying), describeTrack(q.CurrentlyPlaying))
		}
		for i, t := range q.Queue {
			printf(cmd, "%d. %s  %s\n", i+1, trackURI(&t), describeTrack(&t))
		}
		if q.CurrentlyPlaying == nil {
			reportEmpty(cmd, len(q.Queue))
		}
		return nil
	},
}

type queueAddError struct {
	confirmed []string
	failed    string
	cause     error
}

func (e *queueAddError) Error() string {
	if len(e.confirmed) == 0 {
		return fmt.Sprintf("could not queue %s: %v", e.failed, e.cause)
	}
	return fmt.Sprintf("queued %s; could not confirm %s: %v", strings.Join(e.confirmed, ", "), e.failed, e.cause)
}

func (e *queueAddError) Unwrap() error { return e.cause }

var queueAddCmd = &cobra.Command{
	Use:   "add <uri...|search text...>",
	Short: "Add tracks or episodes to the end of the queue",
	Long: `Add tracks or episodes to the end of the queue.

Arguments are track/episode references, or search text whose top track hit
is queued. Spotify's API cannot remove items from or clear the queue.`,
	Example: `  spoti queue add spotify:track:4u7EnebtmKWzUH433cf5Qv spotify:track:3n3Ppam7vgaVa1iaRUc9Lp
  spoti queue add mr brightside`,
	Args: cobra.MinimumNArgs(1),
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
		items, err := resolveItems(ctx, client, args, "track", "track", "episode")
		if err != nil {
			return err
		}
		uris := make([]string, len(items))
		for i, item := range items {
			if err := client.AddToQueue(ctx, item.URI, deviceID); err != nil {
				return &queueAddError{confirmed: uris[:i], failed: item.URI, cause: err}
			}
			uris[i] = item.URI
		}
		if len(items) == 1 {
			return writeResult(cmd, "Queued "+items[0].display()+".", items[0].fields())
		}
		return writeResult(cmd, fmt.Sprintf("Queued %d items.", len(items)), map[string]any{"uris": uris})
	},
}

func init() {
	queueShowCmd.Flags().Int("limit", 20, "maximum queued items to show (1-50)")
	addDeviceFlag(queueAddCmd)
	queueCmd.AddCommand(queueShowCmd, queueAddCmd)
	rootCmd.AddCommand(queueCmd)
}
