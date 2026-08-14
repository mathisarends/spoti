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
		_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s (%s)\n", me.DisplayName, outputURI("user", me.ID, me.URI))
		return nil
	},
}

var userTopTracksCmd = &cobra.Command{
	Use:   "top-tracks",
	Short: "Show your top tracks",
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := newClient()
		if err != nil {
			return err
		}
		timeRange, _ := cmd.Flags().GetString("time-range")
		limit, _ := cmd.Flags().GetInt("limit")
		page, err := client.TopTracks(cmd.Context(), timeRange, limit, 0)
		if err != nil {
			return err
		}
		for i, t := range page.Items {
			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%d. %s  %s — %s\n", i+1, outputURI("track", t.ID, t.URI), t.Name, artistNames(t.Artists))
		}
		return nil
	},
}

var userTopArtistsCmd = &cobra.Command{
	Use:   "top-artists",
	Short: "Show your top artists",
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := newClient()
		if err != nil {
			return err
		}
		timeRange, _ := cmd.Flags().GetString("time-range")
		limit, _ := cmd.Flags().GetInt("limit")
		page, err := client.TopArtists(cmd.Context(), timeRange, limit, 0)
		if err != nil {
			return err
		}
		for i, a := range page.Items {
			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%d. %s  %s\n", i+1, outputURI("artist", a.ID, a.URI), a.Name)
		}
		return nil
	},
}

var userHistoryCmd = &cobra.Command{
	Use:   "history",
	Short: "Show your recently played tracks",
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := newClient()
		if err != nil {
			return err
		}
		limit, _ := cmd.Flags().GetInt("limit")
		page, err := client.RecentlyPlayed(cmd.Context(), limit)
		if err != nil {
			return err
		}
		for _, item := range page.Items {
			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s  %s — %s\n", outputURI("track", item.Track.ID, item.Track.URI), item.Track.Name, artistNames(item.Track.Artists))
		}
		return nil
	},
}

func init() {
	for _, c := range []*cobra.Command{userTopTracksCmd, userTopArtistsCmd} {
		c.Flags().String("time-range", "medium_term", "short_term, medium_term, or long_term")
		c.Flags().Int("limit", 20, "max results")
	}
	userHistoryCmd.Flags().Int("limit", 20, "max results")

	userCmd.AddCommand(userMeCmd, userTopTracksCmd, userTopArtistsCmd, userHistoryCmd)
	rootCmd.AddCommand(userCmd)
}
