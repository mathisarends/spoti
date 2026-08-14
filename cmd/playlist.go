package cmd

import (
	"context"
	"fmt"

	"github.com/mathisarends/spoti/internal/spotify"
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
		limit, offset, err := pageValues(cmd)
		if err != nil {
			return err
		}
		client, err := newClient()
		if err != nil {
			return err
		}
		page, err := client.UserPlaylists(cmd.Context(), limit, offset)
		if err != nil {
			return err
		}
		if written, err := writeJSON(cmd, page); written || err != nil {
			return err
		}
		for _, p := range page.Items {
			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s  %s (%d tracks)\n", outputURI("playlist", p.ID, p.URI), p.Name, p.Tracks.Total)
		}
		reportEmpty(cmd, len(page.Items))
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
		limit, offset, err := pageValues(cmd)
		if err != nil {
			return err
		}
		client, err := newClient()
		if err != nil {
			return err
		}
		page, err := client.PlaylistTracks(cmd.Context(), playlistID, limit, offset)
		if err != nil {
			return err
		}
		if written, err := writeJSON(cmd, page); written || err != nil {
			return err
		}
		for i, item := range page.Items {
			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%d. %s  %s — %s\n", i+1, outputURI("track", item.Track.ID, item.Track.URI), item.Track.Name, artistNames(item.Track.Artists))
		}
		reportEmpty(cmd, len(page.Items))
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
		removed, err := countPlaylistItems(cmd.Context(), client, playlistID, uris)
		if err != nil {
			return err
		}
		if removed > 0 {
			if err := client.RemovePlaylistTracks(cmd.Context(), playlistID, uris); err != nil {
				return err
			}
		}
		_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Removed %d occurrence(s) for %d requested item(s).\n", removed, len(uris))
		return nil
	},
}

func countPlaylistItems(ctx context.Context, client interface {
	PlaylistTracks(context.Context, string, int, int) (*spotify.Paging[spotify.PlaylistTrackItem], error)
}, playlistID string, uris []string,
) (int, error) {
	wanted := make(map[string]struct{}, len(uris))
	for _, uri := range uris {
		wanted[uri] = struct{}{}
	}
	count := 0
	for offset := 0; ; {
		page, err := client.PlaylistTracks(ctx, playlistID, 50, offset)
		if err != nil {
			return 0, err
		}
		for _, item := range page.Items {
			if _, ok := wanted[outputURI("track", item.Track.ID, item.Track.URI)]; ok {
				count++
			}
		}
		offset += len(page.Items)
		if len(page.Items) == 0 || offset >= page.Total {
			return count, nil
		}
	}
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

var playlistDeleteCmd = &cobra.Command{
	Use:   "delete <playlist-id>",
	Short: "Delete an owned playlist or unfollow another playlist",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		yes, _ := cmd.Flags().GetBool("yes")
		if !yes {
			return fmt.Errorf("refusing to delete playlist without --yes")
		}
		playlistID, err := spotifyID(args[0], "playlist")
		if err != nil {
			return err
		}
		client, err := newClient()
		if err != nil {
			return err
		}
		if err := client.UnfollowPlaylist(cmd.Context(), playlistID); err != nil {
			return err
		}
		_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Deleted or unfollowed spotify:playlist:%s.\n", playlistID)
		return nil
	},
}

func init() {
	addPageFlags(playlistListCmd, 20)
	addPageFlags(playlistTracksCmd, 50)
	playlistCreateCmd.Flags().Bool("public", false, "make the playlist public")
	playlistCreateCmd.Flags().String("description", "", "playlist description")
	playlistDeleteCmd.Flags().Bool("yes", false, "confirm playlist deletion or unfollow")

	playlistCmd.AddCommand(playlistListCmd, playlistTracksCmd, playlistCreateCmd, playlistAddCmd, playlistRemoveCmd, playlistReplaceCmd, playlistDeleteCmd)
	rootCmd.AddCommand(playlistCmd)
}
