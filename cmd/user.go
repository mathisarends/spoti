package cmd

import (
	"strings"

	"github.com/spf13/cobra"
)

var userCmd = groupCommand("user", "Show your profile, top tracks and artists, and listening history")

var userMeCmd = &cobra.Command{
	Use:     "me",
	Aliases: []string{"profile"},
	Short:   "Show your Spotify profile",
	Args:    cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := newClient()
		if err != nil {
			return err
		}
		me, err := client.Me(cmd.Context())
		if err != nil {
			return err
		}
		if written, err := writeJSON(cmd, me); written || err != nil {
			return err
		}
		printf(cmd, "%s (%s)\n", me.DisplayName, outputURI("user", me.ID, me.URI))
		return nil
	},
}

var timeRanges = map[string]string{
	"short": "short_term", "short_term": "short_term", "4w": "short_term",
	"medium": "medium_term", "medium_term": "medium_term", "6m": "medium_term",
	"long": "long_term", "long_term": "long_term", "all": "long_term",
}

func timeRangeValue(cmd *cobra.Command) (string, error) {
	value, _ := cmd.Flags().GetString("time-range")
	if timeRange, ok := timeRanges[strings.ToLower(value)]; ok {
		return timeRange, nil
	}
	return "", usageErrorf("invalid time range %q (want short|medium|long)", value)
}

var userTopTracksCmd = &cobra.Command{
	Use:     "top-tracks",
	Aliases: []string{"tracks"},
	Short:   "Show your most played tracks",
	Example: `  spoti user top-tracks --time-range short --limit 10`,
	Args:    cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		limit, offset, err := pageValues(cmd, 50)
		if err != nil {
			return err
		}
		timeRange, err := timeRangeValue(cmd)
		if err != nil {
			return err
		}
		client, err := newClient()
		if err != nil {
			return err
		}
		page, err := client.TopTracks(cmd.Context(), timeRange, limit, offset)
		if err != nil {
			return err
		}
		if written, err := writeJSON(cmd, page); written || err != nil {
			return err
		}
		for i, t := range page.Items {
			printf(cmd, "%d. %s  %s\n", offset+i+1, outputURI("track", t.ID, t.URI), describeTrack(&t))
		}
		reportEmpty(cmd, len(page.Items))
		return nil
	},
}

var userTopArtistsCmd = &cobra.Command{
	Use:     "top-artists",
	Aliases: []string{"artists"},
	Short:   "Show your most played artists",
	Example: `  spoti user top-artists --time-range long`,
	Args:    cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		limit, offset, err := pageValues(cmd, 50)
		if err != nil {
			return err
		}
		timeRange, err := timeRangeValue(cmd)
		if err != nil {
			return err
		}
		client, err := newClient()
		if err != nil {
			return err
		}
		page, err := client.TopArtists(cmd.Context(), timeRange, limit, offset)
		if err != nil {
			return err
		}
		if written, err := writeJSON(cmd, page); written || err != nil {
			return err
		}
		for i, a := range page.Items {
			printf(cmd, "%d. %s  %s\n", offset+i+1, outputURI("artist", a.ID, a.URI), a.Name)
		}
		reportEmpty(cmd, len(page.Items))
		return nil
	},
}

var userHistoryCmd = &cobra.Command{
	Use:     "history",
	Aliases: []string{"recent"},
	Short:   "Show your recently played tracks, newest first",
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
		page, err := client.RecentlyPlayed(cmd.Context(), limit)
		if err != nil {
			return err
		}
		if written, err := writeJSON(cmd, page); written || err != nil {
			return err
		}
		for _, item := range page.Items {
			printf(cmd, "%s  %s\n", outputURI("track", item.Track.ID, item.Track.URI), describeTrack(&item.Track))
		}
		reportEmpty(cmd, len(page.Items))
		return nil
	},
}

func init() {
	for _, c := range []*cobra.Command{userTopTracksCmd, userTopArtistsCmd} {
		c.Flags().String("time-range", "medium", "short (~4 weeks), medium (~6 months), or long (~1 year)")
		addPageFlags(c, 20, 50)
	}
	userHistoryCmd.Flags().Int("limit", 20, "maximum results (1-50)")

	userCmd.AddCommand(userMeCmd, userTopTracksCmd, userTopArtistsCmd, userHistoryCmd)
	rootCmd.AddCommand(userCmd)
}
