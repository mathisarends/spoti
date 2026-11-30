package cmd

import (
	"context"
	"fmt"

	"github.com/mathisarends/spoti/internal/spotify"
	"github.com/spf13/cobra"
)

var libraryCmd = groupCommand("library", "Manage your saved tracks, albums, shows, and episodes", "lib")

var libraryListCmd = &cobra.Command{
	Use:     "list <tracks|albums|shows|episodes>",
	Aliases: []string{"ls"},
	Short:   "List saved items",
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		kind, ok := normalizeKind(args[0], "tracks", "albums", "shows", "episodes")
		if !ok {
			return usageErrorf("unsupported library item type %q (want tracks|albums|shows|episodes)", args[0])
		}
		limit, offset, err := pageValues(cmd, 50)
		if err != nil {
			return err
		}
		client, err := newClient()
		if err != nil {
			return err
		}
		ctx := cmd.Context()

		switch kind {
		case "tracks":
			page, err := client.SavedTracks(ctx, limit, offset)
			if err != nil {
				return err
			}
			if written, err := writeJSON(cmd, page); written || err != nil {
				return err
			}
			for _, t := range page.Items {
				printf(cmd, "%s  %s\n", outputURI("track", t.ID, t.URI), describeTrack(&t))
			}
			reportEmpty(cmd, len(page.Items))
		case "albums":
			page, err := client.SavedAlbums(ctx, limit, offset)
			if err != nil {
				return err
			}
			if written, err := writeJSON(cmd, page); written || err != nil {
				return err
			}
			for _, a := range page.Items {
				printf(cmd, "%s  %s — %s\n", outputURI("album", a.ID, a.URI), a.Name, artistNames(a.Artists))
			}
			reportEmpty(cmd, len(page.Items))
		case "shows":
			page, err := client.SavedShows(ctx, limit, offset)
			if err != nil {
				return err
			}
			if written, err := writeJSON(cmd, page); written || err != nil {
				return err
			}
			for _, s := range page.Items {
				printf(cmd, "%s  %s\n", outputURI("show", s.ID, s.URI), s.Name)
			}
			reportEmpty(cmd, len(page.Items))
		case "episodes":
			page, err := client.SavedEpisodes(ctx, limit, offset)
			if err != nil {
				return err
			}
			if written, err := writeJSON(cmd, page); written || err != nil {
				return err
			}
			for _, e := range page.Items {
				printf(cmd, "%s  %s\n", outputURI("episode", e.ID, e.URI), e.Name)
			}
			reportEmpty(cmd, len(page.Items))
		}
		return nil
	},
}

type libraryMutation struct {
	tracks, albums func(*spotify.Client, context.Context, []string) error
	verb           string
}

var (
	saveMutation   = libraryMutation{(*spotify.Client).SaveTracks, (*spotify.Client).SaveAlbums, "Saved"}
	removeMutation = libraryMutation{(*spotify.Client).RemoveTracks, (*spotify.Client).RemoveAlbums, "Removed"}
)

func libraryMutationCmd(use, short string, aliases []string, mutation libraryMutation) *cobra.Command {
	return &cobra.Command{
		Use:     use,
		Aliases: aliases,
		Short:   short,
		Args:    cobra.MinimumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			kind, ok := normalizeKind(args[0], "tracks", "albums")
			if !ok {
				return usageErrorf("unsupported library item type %q (want tracks|albums)", args[0])
			}
			itemKind := kind[:len(kind)-1]
			ids := make([]string, len(args)-1)
			for i, value := range args[1:] {
				id, err := spotifyID(value, itemKind)
				if err != nil {
					return err
				}
				ids[i] = id
			}
			client, err := newClient()
			if err != nil {
				return err
			}
			apply := mutation.tracks
			if kind == "albums" {
				apply = mutation.albums
			}
			if err := apply(client, cmd.Context(), ids); err != nil {
				return err
			}
			return writeResult(cmd, fmt.Sprintf("%s %d %s.", mutation.verb, len(ids), pluralize(itemKind, len(ids))), map[string]any{"ids": ids})
		},
	}
}

func pluralize(word string, n int) string {
	if n == 1 {
		return word
	}
	return word + "s"
}

var librarySaveCmd = libraryMutationCmd("save <tracks|albums> <id...>", "Save items to your library", []string{"add"}, saveMutation)

var libraryRemoveCmd = libraryMutationCmd("remove <tracks|albums> <id...>", "Remove items from your library", []string{"rm"}, removeMutation)

func likeCmd(use, short string, aliases []string, mutation libraryMutation, example string) *cobra.Command {
	return &cobra.Command{
		Use:     use,
		Aliases: aliases,
		Short:   short,
		Long: short + `.

Without arguments, the currently playing track is used. Otherwise the
arguments are track references, or search text whose top hit is used.`,
		Example: example,
		Args:    cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := newClient()
			if err != nil {
				return err
			}
			ctx := cmd.Context()
			var items []resolvedItem
			if len(args) == 0 {
				item, err := currentItem(ctx, client)
				if err != nil {
					return err
				}
				if item.Kind != "track" {
					return fmt.Errorf("the current item is a %s, not a track", item.Kind)
				}
				items = []resolvedItem{item}
			} else if items, err = resolveItems(ctx, client, args, "track", "track"); err != nil {
				return err
			}
			ids := make([]string, len(items))
			for i, item := range items {
				ids[i] = item.ID
			}
			if err := mutation.tracks(client, ctx, ids); err != nil {
				return err
			}
			if len(items) == 1 {
				preposition := " to"
				if mutation.verb == "Removed" {
					preposition = " from"
				}
				return writeResult(cmd, mutation.verb+" "+items[0].display()+preposition+" your library.", items[0].fields())
			}
			return writeResult(cmd, fmt.Sprintf("%s %d tracks.", mutation.verb, len(ids)), map[string]any{"ids": ids})
		},
	}
}

var likeTrackCmd = likeCmd("like [track...|search text...]", "Save tracks to your library", []string{"save", "heart"}, saveMutation,
	`  spoti like
  spoti like spotify:track:4u7EnebtmKWzUH433cf5Qv
  spoti like mr brightside`)

var unlikeTrackCmd = likeCmd("unlike [track...|search text...]", "Remove tracks from your library", []string{"unsave", "unheart"}, removeMutation,
	`  spoti unlike
  spoti unlike spotify:track:4u7EnebtmKWzUH433cf5Qv`)

func init() {
	addPageFlags(libraryListCmd, 20, 50)
	libraryCmd.AddCommand(libraryListCmd, librarySaveCmd, libraryRemoveCmd)
	rootCmd.AddCommand(libraryCmd, likeTrackCmd, unlikeTrackCmd)
}
