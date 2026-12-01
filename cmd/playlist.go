package cmd

import (
	"context"
	"fmt"
	"math"
	"strings"

	"github.com/mathisarends/spoti/internal/spotify"
	"github.com/spf13/cobra"
)

const (
	visibilityPublic  = "public"
	visibilityPrivate = "private"
)

func newPlaylistCmd() *cobra.Command {
	return group("playlist", "Manage playlists and their contents",
		playlistListCmd(), playlistCreateCmd(), playlistUpdateCmd(), playlistAddCmd(),
		playlistRemoveCmd(), playlistReplaceCmd(), playlistDeleteCmd())
}

// playlistResult is shared by every command that changes a playlist.
type playlistResult struct {
	PlaylistURI string   `json:"playlist_uri"`
	URIs        []string `json:"uris"`
}

func playlistListCmd() *cobra.Command {
	cmd := leaf(effectRead, &cobra.Command{
		Use:     "list",
		Short:   "List playlists you own or follow",
		Long:    "List playlists you own or follow. Use catalog items to list what one contains.",
		Example: "  spoti playlist list --limit 50",
		Args:    cobra.NoArgs,
	})
	limit := limitFlag(cmd, 20, 50)
	cursor := cursorFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		client, err := newClient()
		if err != nil {
			return err
		}
		n, offset := *limit.value, cursor.offset()
		page, err := client.UserPlaylists(cmd.Context(), n, offset)
		if err != nil {
			return err
		}
		return writeItems(cmd, offsetPage(page, n, offset, fromPlaylist))
	}
	return cmd
}

func playlistCreateCmd() *cobra.Command {
	cmd := leaf(effectNonIdempotent, &cobra.Command{
		Use:     "create <name>",
		Short:   "Create an empty playlist",
		Example: `  spoti playlist create "Road Trip" --description "Summer" --visibility public`,
		Args:    cobra.ExactArgs(1),
	})
	description := cmd.Flags().String("description", "", "playlist description")
	visibility := enumFlag(cmd, "visibility", visibilityPrivate, "who can see the playlist", visibilityPublic, visibilityPrivate)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		if strings.TrimSpace(args[0]) == "" {
			return usageErrorf("the playlist name must not be empty")
		}
		client, err := newClient()
		if err != nil {
			return err
		}
		playlist, err := client.CreatePlaylist(cmd.Context(), args[0], *description, visibility.value == visibilityPublic)
		if err != nil {
			return err
		}
		uri := newBase("playlist", playlist.ID, playlist.URI, "").URI
		return writeChange(cmd, playlistResult{uri, []string{}}, "Created "+uri+".")
	}
	return cmd
}

func playlistUpdateCmd() *cobra.Command {
	cmd := leaf(effectIdempotent, &cobra.Command{
		Use:     "update <playlist>",
		Short:   "Change a playlist's name, description, or visibility",
		Long:    "Change a playlist's name, description, or visibility.\n\nAt least one of them is required; the others stay unchanged.",
		Example: `  spoti playlist update spotify:playlist:37i9dQZF1DXcBWIGoYBM5M --name "Road Trip 2"`,
	})
	name := textFlag(cmd, "name", "new name")
	description := cmd.Flags().String("description", "", "new description (use --description= to clear it)")
	visibility := enumFlag(cmd, "visibility", "", "who can see the playlist", visibilityPublic, visibilityPrivate)
	cmd.Args = func(cmd *cobra.Command, args []string) error {
		if err := cobra.ExactArgs(1)(cmd, args); err != nil {
			return err
		}
		if name.value == nil && !cmd.Flags().Changed("description") && visibility.value == "" {
			return usageErrorf("pass at least one of --name, --description, --visibility")
		}
		return nil
	}
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		playlist, err := parseRef(args[0], "playlist")
		if err != nil {
			return err
		}
		client, err := newClient()
		if err != nil {
			return err
		}
		details := spotify.PlaylistDetails{Name: name.value}
		if cmd.Flags().Changed("description") {
			details.Description = description
		}
		if visibility.value != "" {
			details.Public = ptr(visibility.value == visibilityPublic)
		}
		if err := client.UpdatePlaylist(cmd.Context(), playlist.ID, details); err != nil {
			return err
		}
		return writeChange(cmd, playlistResult{playlist.URI(), []string{}}, "Updated "+playlist.URI()+".")
	}
	return cmd
}

func playlistAddCmd() *cobra.Command {
	cmd := leaf(effectNonIdempotent, &cobra.Command{
		Use:   "add <playlist> <ref...>|--current",
		Short: "Add tracks or episodes to a playlist",
		Long: `Add tracks or episodes to a playlist.

Either references or --current is required. Adding an item twice creates a
duplicate.`,
		Example: `  spoti playlist add spotify:playlist:37i9dQZF1DXcBWIGoYBM5M spotify:track:4u7EnebtmKWzUH433cf5Qv
  spoti playlist add spotify:playlist:37i9dQZF1DXcBWIGoYBM5M --current --position 0`,
		Args: refsOrCurrent(1),
	})
	currentFlag(cmd)
	position := optionalIntFlag(cmd, "position", "zero-based insert position (default: append)", 0, math.MaxInt32)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		client, playlist, items, err := playlistSelection(cmd, args)
		if err != nil {
			return err
		}
		if err := client.AddPlaylistItems(cmd.Context(), playlist.ID, items, position.value); err != nil {
			return err
		}
		return writeChange(cmd, playlistResult{playlist.URI(), items}, fmt.Sprintf("Added %s to %s.", plural(len(items), "item"), playlist.URI()))
	}
	return cmd
}

type playlistRemoveResult struct {
	playlistResult
	// Removed counts occurrences, which can differ from the number of URIs.
	Removed int `json:"removed"`
}

func playlistRemoveCmd() *cobra.Command {
	cmd := leaf(effectIdempotent, &cobra.Command{
		Use:   "remove <playlist> <ref...>|--current",
		Short: "Remove every occurrence of tracks or episodes from a playlist",
		Long: `Remove every occurrence of tracks or episodes from a playlist.

Either references or --current is required. Removing an absent item succeeds
with removed set to 0.`,
		Example: "  spoti playlist remove spotify:playlist:37i9dQZF1DXcBWIGoYBM5M spotify:track:4u7EnebtmKWzUH433cf5Qv",
		Args:    refsOrCurrent(1),
	})
	currentFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		client, playlist, items, err := playlistSelection(cmd, args)
		if err != nil {
			return err
		}
		ctx := cmd.Context()
		removed, err := countPlaylistItems(ctx, client, playlist.ID, items)
		if err != nil {
			return err
		}
		if removed > 0 {
			if err := client.RemovePlaylistItems(ctx, playlist.ID, items); err != nil {
				return err
			}
		}
		return writeChange(cmd, playlistRemoveResult{playlistResult{playlist.URI(), items}, removed},
			fmt.Sprintf("Removed %s from %s.", plural(removed, "occurrence"), playlist.URI()))
	}
	return cmd
}

func countPlaylistItems(ctx context.Context, client *spotify.Client, playlistID string, items []string) (int, error) {
	wanted := make(map[string]bool, len(items))
	for _, uri := range items {
		wanted[uri] = true
	}
	count := 0
	for offset := 0; ; {
		page, err := client.PlaylistItems(ctx, playlistID, 50, offset)
		if err != nil {
			return 0, err
		}
		for _, entry := range collect(page.Items, fromPlaylistEntry) {
			if wanted[entry.base().URI] {
				count++
			}
		}
		offset += len(page.Items)
		if len(page.Items) == 0 || offset >= page.Total {
			return count, nil
		}
	}
}

func playlistReplaceCmd() *cobra.Command {
	cmd := leaf(effectIdempotent, &cobra.Command{
		Use:     "replace <playlist> <ref...> --yes",
		Short:   "Overwrite a playlist's contents",
		Long:    "Overwrite a playlist's contents with the given tracks or episodes.\n\nThe previous contents cannot be restored, so --yes is required.",
		Example: "  spoti playlist replace spotify:playlist:37i9dQZF1DXcBWIGoYBM5M spotify:track:4u7EnebtmKWzUH433cf5Qv --yes",
		Args:    cobra.MinimumNArgs(2),
	})
	yes := yesFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		playlist, err := parseRef(args[0], "playlist")
		if err != nil {
			return err
		}
		refs, err := parseRefs(args[1:], itemKinds...)
		if err != nil {
			return err
		}
		if err := requireYes(*yes, "overwrite "+playlist.URI()); err != nil {
			return err
		}
		client, err := newClient()
		if err != nil {
			return err
		}
		if err := client.ReplacePlaylistItems(cmd.Context(), playlist.ID, uris(refs)); err != nil {
			return err
		}
		return writeChange(cmd, playlistResult{playlist.URI(), uris(refs)}, fmt.Sprintf("Replaced the contents of %s with %s.", playlist.URI(), plural(len(refs), "item")))
	}
	return cmd
}

func playlistDeleteCmd() *cobra.Command {
	cmd := leaf(effectIdempotent, &cobra.Command{
		Use:   "delete <playlist> --yes",
		Short: "Remove a playlist from your library",
		Long: `Remove a playlist from your library. --yes is required.

Spotify has no hard delete: this unfollows the playlist, whether you own it or
not.`,
		Example: "  spoti playlist delete spotify:playlist:37i9dQZF1DXcBWIGoYBM5M --yes",
		Args:    cobra.ExactArgs(1),
	})
	yes := yesFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		playlist, err := parseRef(args[0], "playlist")
		if err != nil {
			return err
		}
		if err := requireYes(*yes, "remove "+playlist.URI()+" from your library"); err != nil {
			return err
		}
		client, err := newClient()
		if err != nil {
			return err
		}
		if err := client.UnfollowPlaylist(cmd.Context(), playlist.URI()); err != nil {
			return err
		}
		return writeChange(cmd, playlistResult{playlist.URI(), []string{}}, "Removed "+playlist.URI()+" from your library.")
	}
	return cmd
}

func playlistSelection(cmd *cobra.Command, args []string) (*spotify.Client, ref, []string, error) {
	playlist, err := parseRef(args[0], "playlist")
	if err != nil {
		return nil, ref{}, nil, err
	}
	refs, err := parseRefs(args[1:], itemKinds...)
	if err != nil {
		return nil, ref{}, nil, err
	}
	client, err := newClient()
	if err != nil {
		return nil, ref{}, nil, err
	}
	items, err := selectItems(cmd.Context(), cmd, client, refs, itemKinds...)
	return client, playlist, items, err
}
