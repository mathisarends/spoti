package cmd

import "github.com/spf13/cobra"

func newUserCmd() *cobra.Command {
	return group("user", "Show your listening habits", userTopCmd(), userHistoryCmd())
}

func userTopCmd() *cobra.Command {
	cmd := leaf(effectRead, &cobra.Command{
		Use:     "top --type <type>",
		Short:   "List your most played tracks or artists",
		Example: "  spoti user top --type artist --time-range long",
		Args:    cobra.NoArgs,
	})
	kind := requiredEnumFlag(cmd, "type", "kind of item to rank", "track", "artist")
	timeRange := enumFlag(cmd, "time-range", "medium", "about 4 weeks, 6 months, or 1 year", "short", "medium", "long")
	limit := limitFlag(cmd, 20, 50)
	cursor := cursorFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		client, err := newClient()
		if err != nil {
			return err
		}
		ctx, n, offset := cmd.Context(), *limit.value, cursor.offset()
		term := timeRange.value + "_term"
		if kind.value == "artist" {
			page, err := client.TopArtists(ctx, term, n, offset)
			if err != nil {
				return err
			}
			return writeItems(cmd, offsetPage(page, n, offset, fromArtist))
		}
		page, err := client.TopTracks(ctx, term, n, offset)
		if err != nil {
			return err
		}
		return writeItems(cmd, offsetPage(page, n, offset, fromTrack))
	}
	return cmd
}

func userHistoryCmd() *cobra.Command {
	cmd := leaf(effectRead, &cobra.Command{
		Use:     "history",
		Short:   "List recently played tracks, newest first",
		Example: "  spoti user history --limit 50",
		Args:    cobra.NoArgs,
	})
	limit := limitFlag(cmd, 20, 50)
	cursor := cursorFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		client, err := newClient()
		if err != nil {
			return err
		}
		history, err := client.RecentlyPlayed(cmd.Context(), *limit.value, cursor.raw)
		if err != nil {
			return err
		}
		page := list[item]{Items: collect(history.Items, fromPlay)}
		if history.Next != nil && history.Cursors != nil && history.Cursors.Before != "" {
			page.Next = &history.Cursors.Before
		}
		return writeItems(cmd, page)
	}
	return cmd
}
