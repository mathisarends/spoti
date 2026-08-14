package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var userCmd = &cobra.Command{
	Use:   "user",
	Short: "Read your listening data",
}

var userMeCmd = &cobra.Command{
	Use:   "me",
	Short: "Show your Spotify profile",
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
		_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s (%s)\n", me.DisplayName, outputURI("user", me.ID, me.URI))
		return nil
	},
}

var userTopTracksCmd = &cobra.Command{
	Use:   "top-tracks",
	Short: "Show your top tracks",
	RunE: func(cmd *cobra.Command, args []string) error {
		limit, offset, err := pageValues(cmd)
		if err != nil {
			return err
		}
		timeRange, _ := cmd.Flags().GetString("time-range")
		if !contains([]string{"short_term", "medium_term", "long_term"}, timeRange) {
			return fmt.Errorf("invalid time range %q (want short_term|medium_term|long_term)", timeRange)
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
			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%d. %s  %s — %s\n", i+1, outputURI("track", t.ID, t.URI), t.Name, artistNames(t.Artists))
		}
		reportEmpty(cmd, len(page.Items))
		return nil
	},
}

var userTopArtistsCmd = &cobra.Command{
	Use:   "top-artists",
	Short: "Show your top artists",
	RunE: func(cmd *cobra.Command, args []string) error {
		limit, offset, err := pageValues(cmd)
		if err != nil {
			return err
		}
		timeRange, _ := cmd.Flags().GetString("time-range")
		if !contains([]string{"short_term", "medium_term", "long_term"}, timeRange) {
			return fmt.Errorf("invalid time range %q (want short_term|medium_term|long_term)", timeRange)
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
			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%d. %s  %s\n", i+1, outputURI("artist", a.ID, a.URI), a.Name)
		}
		reportEmpty(cmd, len(page.Items))
		return nil
	},
}

var userHistoryCmd = &cobra.Command{
	Use:   "history",
	Short: "Show your recently played tracks",
	RunE: func(cmd *cobra.Command, args []string) error {
		limit, err := limitValue(cmd)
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
			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s  %s — %s\n", outputURI("track", item.Track.ID, item.Track.URI), item.Track.Name, artistNames(item.Track.Artists))
		}
		reportEmpty(cmd, len(page.Items))
		return nil
	},
}

func init() {
	for _, c := range []*cobra.Command{userTopTracksCmd, userTopArtistsCmd} {
		c.Flags().String("time-range", "medium_term", "short_term, medium_term, or long_term")
		addPageFlags(c, 20)
	}
	userHistoryCmd.Flags().Int("limit", 20, "maximum results (1-50)")

	userCmd.AddCommand(userMeCmd, userTopTracksCmd, userTopArtistsCmd, userHistoryCmd)
	rootCmd.AddCommand(userCmd)
}
