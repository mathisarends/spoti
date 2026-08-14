package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var playlistCmd = &cobra.Command{
	Use:   "playlist",
	Short: "Create and modify playlists",
}

var playlistListCmd = &cobra.Command{
	Use:   "list",
	Short: "List your playlists",
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := newClient()
		if err != nil {
			return err
		}
		limit, _ := cmd.Flags().GetInt("limit")
		page, err := client.UserPlaylists(cmd.Context(), limit, 0)
		if err != nil {
			return err
		}
		for _, p := range page.Items {
			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s  %s (%d tracks)\n", outputURI("playlist", p.ID, p.URI), p.Name, p.Tracks.Total)
		}
		return nil
	},
}

var playlistTracksCmd = &cobra.Command{
	Use:   "tracks <playlist-id>",
	Short: "List tracks in a playlist",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		playlistID, err := spotifyID(args[0], "playlist")
		if err != nil {
			return err
		}
		client, err := newClient()
		if err != nil {
			return err
		}
		limit, _ := cmd.Flags().GetInt("limit")
		page, err := client.PlaylistTracks(cmd.Context(), playlistID, limit, 0)
		if err != nil {
			return err
		}
		for i, item := range page.Items {
			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%d. %s  %s — %s\n", i+1, outputURI("track", item.Track.ID, item.Track.URI), item.Track.Name, artistNames(item.Track.Artists))
		}
		return nil
	},
}

var playlistCreateCmd = &cobra.Command{
	Use:   "create <name>",
	Short: "Create a playlist",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := newClient()
		if err != nil {
			return err
		}
		me, err := client.Me(cmd.Context())
		if err != nil {
			return err
		}
		public, _ := cmd.Flags().GetBool("public")
		description, _ := cmd.Flags().GetString("description")

		playlist, err := client.CreatePlaylist(cmd.Context(), me.ID, args[0], description, public)
		if err != nil {
			return err
		}
		_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Created %s (%s)\n", playlist.Name, outputURI("playlist", playlist.ID, playlist.URI))
		return nil
	},
}

var playlistAddCmd = &cobra.Command{
	Use:   "add <playlist-id> <uri...>",
	Short: "Add tracks to a playlist",
	Args:  cobra.MinimumNArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		playlistID, err := spotifyID(args[0], "playlist")
		if err != nil {
			return err
		}
		uris, err := spotifyURIs(args[1:], "track", "track", "episode")
		if err != nil {
			return err
		}
		client, err := newClient()
		if err != nil {
			return err
		}
		if err := client.AddPlaylistTracks(cmd.Context(), playlistID, uris, -1); err != nil {
			return err
		}
		_, _ = fmt.Fprintln(cmd.OutOrStdout(), "Added.")
		return nil
	},
}

var playlistRemoveCmd = &cobra.Command{
	Use:   "remove <playlist-id> <uri...>",
	Short: "Remove tracks from a playlist",
	Args:  cobra.MinimumNArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		playlistID, err := spotifyID(args[0], "playlist")
		if err != nil {
			return err
		}
		uris, err := spotifyURIs(args[1:], "track", "track", "episode")
		if err != nil {
			return err
		}
		client, err := newClient()
		if err != nil {
			return err
		}
		if err := client.RemovePlaylistTracks(cmd.Context(), playlistID, uris); err != nil {
			return err
		}
		_, _ = fmt.Fprintln(cmd.OutOrStdout(), "Removed.")
		return nil
	},
}

var playlistReplaceCmd = &cobra.Command{
	Use:   "replace <playlist-id> <uri...>",
	Short: "Replace all tracks in a playlist",
	Args:  cobra.MinimumNArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		playlistID, err := spotifyID(args[0], "playlist")
		if err != nil {
			return err
		}
		uris, err := spotifyURIs(args[1:], "track", "track", "episode")
		if err != nil {
			return err
		}
		client, err := newClient()
		if err != nil {
			return err
		}
		if err := client.ReplacePlaylistTracks(cmd.Context(), playlistID, uris); err != nil {
			return err
		}
		_, _ = fmt.Fprintln(cmd.OutOrStdout(), "Replaced.")
		return nil
	},
}

func init() {
	playlistListCmd.Flags().Int("limit", 20, "max results")
	playlistTracksCmd.Flags().Int("limit", 50, "max results")
	playlistCreateCmd.Flags().Bool("public", false, "make the playlist public")
	playlistCreateCmd.Flags().String("description", "", "playlist description")

	playlistCmd.AddCommand(playlistListCmd, playlistTracksCmd, playlistCreateCmd, playlistAddCmd, playlistRemoveCmd, playlistReplaceCmd)
	rootCmd.AddCommand(playlistCmd)
}
