package cmd

import (
	"context"
	"fmt"
	"strings"

	"github.com/mathisarends/spoti/internal/spotify"
	"github.com/spf13/cobra"
)

var playlistCmd = groupCommand("playlist", "List, create, and edit your playlists", "playlists", "pl")

const playlistArgHelp = `A playlist is given as a URI, URL, or ID, or by the exact name of one of
your playlists (case-insensitive; quote names with spaces).`

var playlistListCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"ls"},
	Short:   "List your playlists",
	Args:    cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		limit, offset, err := pageValues(cmd, 50)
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
			printf(cmd, "%s  %s%s\n", outputURI("playlist", p.ID, p.URI), p.Name, playlistCount(p))
		}
		reportEmpty(cmd, len(page.Items))
		return nil
	},
}

func playlistCount(p spotify.Playlist) string {
	if p.Tracks == nil {
		return ""
	}
	return fmt.Sprintf(" (%d tracks)", p.Tracks.Total)
}

var playlistTracksCmd = &cobra.Command{
	Use:     "tracks <playlist...>",
	Aliases: []string{"show", "items"},
	Short:   "List the tracks in a playlist",
	Long:    "List the tracks in a playlist.\n\n" + playlistArgHelp,
	Example: `  spoti playlist tracks "Road Trip"
  spoti playlist tracks spotify:playlist:37i9dQZF1DXcBWIGoYBM5M --limit 10 --offset 10`,
	Args: cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		limit, offset, err := pageValues(cmd, 50)
		if err != nil {
			return err
		}
		client, err := newClient()
		if err != nil {
			return err
		}
		ctx := cmd.Context()
		playlist, err := resolvePlaylist(ctx, client, strings.Join(args, " "))
		if err != nil {
			return err
		}
		page, err := client.PlaylistTracks(ctx, playlist.ID, limit, offset)
		if err != nil {
			return err
		}
		if written, err := writeJSON(cmd, page); written || err != nil {
			return err
		}
		for i, item := range page.Items {
			if item.Track.ID == "" {
				continue
			}
			printf(cmd, "%d. %s  %s\n", offset+i+1, trackURI(&item.Track), describeTrack(&item.Track))
		}
		reportEmpty(cmd, len(page.Items))
		return nil
	},
}

var playlistCreateCmd = &cobra.Command{
	Use:   "create <name...>",
	Short: "Create a playlist (private unless --public)",
	Example: `  spoti playlist create Road Trip
  spoti playlist create "Focus" --description "Deep work" --public`,
	Args: cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := newClient()
		if err != nil {
			return err
		}
		ctx := cmd.Context()
		public, _ := cmd.Flags().GetBool("public")
		description, _ := cmd.Flags().GetString("description")

		playlist, err := client.CreatePlaylist(ctx, strings.Join(args, " "), description, public)
		if err != nil {
			return err
		}
		uri := outputURI("playlist", playlist.ID, playlist.URI)
		return writeResult(cmd, fmt.Sprintf("Created %s (%s).", playlist.Name, uri), map[string]any{"id": playlist.ID, "uri": uri, "name": playlist.Name})
	},
}

var playlistAddCmd = &cobra.Command{
	Use:   "add <playlist> [uri...|search text...]",
	Short: "Add tracks or episodes to a playlist",
	Long: `Add tracks or episodes to a playlist.

Without items, the currently playing track or episode is added. Otherwise the
items are references, or search text whose top track hit is added.

` + playlistArgHelp,
	Example: `  spoti playlist add "Road Trip"
  spoti playlist add "Road Trip" mr brightside
  spoti playlist add spotify:playlist:abc spotify:track:4u7EnebtmKWzUH433cf5Qv --position 0`,
	Args: cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		position, _ := cmd.Flags().GetInt("position")
		if position < -1 {
			return usageErrorf("--position must be 0 or greater")
		}
		client, err := newClient()
		if err != nil {
			return err
		}
		ctx := cmd.Context()
		playlist, err := resolvePlaylist(ctx, client, args[0])
		if err != nil {
			return err
		}
		items, err := playlistItems(ctx, client, args[1:], true)
		if err != nil {
			return err
		}
		if err := client.AddPlaylistTracks(ctx, playlist.ID, itemURIs(items), position); err != nil {
			return err
		}
		return writeResult(cmd, "Added "+describeItems(items)+" to "+playlist.display()+".", playlistResultFields(playlist, items))
	},
}

var playlistRemoveCmd = &cobra.Command{
	Use:     "remove <playlist> [uri...]",
	Aliases: []string{"rm"},
	Short:   "Remove every occurrence of tracks from a playlist",
	Long: `Remove every occurrence of tracks or episodes from a playlist.

Without items, the currently playing track or episode is removed. Items must be
references (see ` + "`spoti playlist tracks`" + `); search text is not accepted here.

` + playlistArgHelp,
	Example: `  spoti playlist remove "Road Trip"
  spoti playlist rm "Road Trip" spotify:track:4u7EnebtmKWzUH433cf5Qv`,
	Args: cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := newClient()
		if err != nil {
			return err
		}
		ctx := cmd.Context()
		playlist, err := resolvePlaylist(ctx, client, args[0])
		if err != nil {
			return err
		}
		items, err := playlistItems(ctx, client, args[1:], false)
		if err != nil {
			return err
		}
		uris := itemURIs(items)
		removed, err := countPlaylistItems(ctx, client, playlist.ID, uris)
		if err != nil {
			return err
		}
		if removed > 0 {
			if err := client.RemovePlaylistTracks(ctx, playlist.ID, uris); err != nil {
				return err
			}
		}
		fields := playlistResultFields(playlist, items)
		fields["removed"] = removed
		if removed == 0 {
			return writeResult(cmd, describeItems(items)+" not found in "+playlist.display()+"; nothing removed.", fields)
		}
		return writeResult(cmd, fmt.Sprintf("Removed %d %s of %s from %s.", removed, pluralize("occurrence", removed), describeItems(items), playlist.display()), fields)
	},
}

var playlistReplaceCmd = &cobra.Command{
	Use:   "replace <playlist> <uri...>",
	Short: "Replace all items in a playlist",
	Long:  "Replace all items in a playlist with the given track or episode references.\n\n" + playlistArgHelp,
	Args:  cobra.MinimumNArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		uris, err := spotifyURIs(args[1:], "track", "track", "episode")
		if err != nil {
			return err
		}
		client, err := newClient()
		if err != nil {
			return err
		}
		ctx := cmd.Context()
		playlist, err := resolvePlaylist(ctx, client, args[0])
		if err != nil {
			return err
		}
		if err := client.ReplacePlaylistTracks(ctx, playlist.ID, uris); err != nil {
			return err
		}
		return writeResult(cmd, fmt.Sprintf("Replaced the contents of %s with %d %s.", playlist.display(), len(uris), pluralize("item", len(uris))),
			map[string]any{"playlist": playlist.URI(), "uris": uris})
	},
}

var playlistDeleteCmd = &cobra.Command{
	Use:     "delete <playlist> --yes",
	Aliases: []string{"unfollow"},
	Short:   "Delete an owned playlist or unfollow someone else's",
	Long: `Delete an owned playlist or unfollow someone else's.

Spotify has no hard delete: this unfollows the playlist, which removes it from
your library. --yes is required.

` + playlistArgHelp,
	Args: cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if yes, _ := cmd.Flags().GetBool("yes"); !yes {
			return usageErrorf("refusing to delete a playlist without --yes")
		}
		client, err := newClient()
		if err != nil {
			return err
		}
		ctx := cmd.Context()
		playlist, err := resolvePlaylist(ctx, client, strings.Join(args, " "))
		if err != nil {
			return err
		}
		if err := client.UnfollowPlaylist(ctx, playlist.ID); err != nil {
			return err
		}
		return writeResult(cmd, "Deleted "+playlist.display()+".", map[string]any{"playlist": playlist.URI()})
	},
}

// playlistItems resolves the item arguments of add/remove, defaulting to the
// currently playing item. Only add accepts search text, because removing a
// guessed search hit could remove the wrong track.
func playlistItems(ctx context.Context, client *spotify.Client, args []string, allowSearch bool) ([]resolvedItem, error) {
	if len(args) == 0 {
		item, err := currentItem(ctx, client)
		if err != nil {
			return nil, err
		}
		return []resolvedItem{item}, nil
	}
	if !allowSearch && !looksLikeRef(args[0]) {
		return nil, usageErrorf("%q is not a track reference: pass a URI, URL, or ID (see `spoti playlist tracks`)", args[0])
	}
	return resolveItems(ctx, client, args, "track", "track", "episode")
}

func itemURIs(items []resolvedItem) []string {
	uris := make([]string, len(items))
	for i, item := range items {
		uris[i] = item.URI
	}
	return uris
}

func describeItems(items []resolvedItem) string {
	if len(items) == 1 {
		return items[0].display()
	}
	return fmt.Sprintf("%d items", len(items))
}

func playlistResultFields(playlist playlistRef, items []resolvedItem) map[string]any {
	return map[string]any{"playlist": playlist.URI(), "uris": itemURIs(items)}
}

func countPlaylistItems(ctx context.Context, client *spotify.Client, playlistID string, uris []string) (int, error) {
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
			if _, ok := wanted[trackURI(&item.Track)]; ok {
				count++
			}
		}
		offset += len(page.Items)
		if len(page.Items) == 0 || offset >= page.Total {
			return count, nil
		}
	}
}

func init() {
	addPageFlags(playlistListCmd, 20, 50)
	addPageFlags(playlistTracksCmd, 50, 50)
	playlistCreateCmd.Flags().Bool("public", false, "make the playlist public")
	playlistCreateCmd.Flags().String("description", "", "playlist description")
	playlistAddCmd.Flags().Int("position", -1, "zero-based insert position (default: append)")
	playlistDeleteCmd.Flags().Bool("yes", false, "confirm deletion")

	playlistCmd.AddCommand(playlistListCmd, playlistTracksCmd, playlistCreateCmd, playlistAddCmd, playlistRemoveCmd, playlistReplaceCmd, playlistDeleteCmd)
	rootCmd.AddCommand(playlistCmd)
}
