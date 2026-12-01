package cmd

import "github.com/spf13/cobra"

func newQueueCmd() *cobra.Command {
	return group("queue", "Read the playback queue and append to it", queueListCmd(), queueAddCmd())
}

func queueListCmd() *cobra.Command {
	return leaf(effectRead, &cobra.Command{
		Use:   "list",
		Short: "List the items that play next",
		Long: `List the items that play next.

Spotify returns the whole list at once. The current item is in player status.`,
		Example: "  spoti queue list",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := newClient()
			if err != nil {
				return err
			}
			queue, err := client.Queue(cmd.Context())
			if err != nil {
				return err
			}
			return writeItems(cmd, list[item]{Items: collect(queue, fromTrack)})
		},
	})
}

func queueAddCmd() *cobra.Command {
	cmd := leaf(effectNonIdempotent, &cobra.Command{
		Use:   "add <ref...>",
		Short: "Append tracks or episodes to the queue",
		Long: `Append tracks or episodes to the queue.

Items are queued one by one; if one fails, error.applied lists those already
queued, and error.unconfirmed lists any URI that may already be queued. Check
the queue before resending that URI. Spotify cannot remove items from the queue.`,
		Example: "  spoti queue add spotify:track:4u7EnebtmKWzUH433cf5Qv",
		Args:    cobra.MinimumNArgs(1),
	})
	device := deviceFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		refs, err := parseRefs(args, itemKinds...)
		if err != nil {
			return err
		}
		client, err := newClient()
		if err != nil {
			return err
		}
		ctx := cmd.Context()
		if err := client.AddToQueue(ctx, uris(refs), device.id()); err != nil {
			return withDeviceHint(ctx, client, err)
		}
		return writeChange(cmd, playResult{uris(refs), device.output()}, "Queued "+plural(len(refs), "item")+".")
	}
	return cmd
}
