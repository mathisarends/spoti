package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var libraryCmd = &cobra.Command{
	Use:   "library",
	Short: "Manage your saved tracks, albums, shows, and episodes",
}

var libraryListCmd = &cobra.Command{
	Use:       "list <tracks|albums|shows|episodes>",
	Short:     "List saved items",
	Args:      cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs),
	ValidArgs: []string{"tracks", "albums", "shows", "episodes"},
	RunE: func(cmd *cobra.Command, args []string) error {
		limit, offset, err := pageValues(cmd)
		if err != nil {
			return err
		}
		client, err := newClient()
		if err != nil {
			return err
		}
		ctx := cmd.Context()

		switch args[0] {
		case "tracks":
			tracks, err := client.SavedTracks(ctx, limit, offset)
			if err != nil {
				return err
			}
			if written, err := writeJSON(cmd, tracks); written || err != nil {
				return err
			}
			for _, t := range tracks {
				_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s  %s — %s\n", outputURI("track", t.ID, t.URI), t.Name, artistNames(t.Artists))
			}
			reportEmpty(cmd, len(tracks))
		case "albums":
			albums, err := client.SavedAlbums(ctx, limit, offset)
			if err != nil {
				return err
			}
			if written, err := writeJSON(cmd, albums); written || err != nil {
				return err
			}
			for _, a := range albums {
				_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s  %s — %s\n", outputURI("album", a.ID, a.URI), a.Name, artistNames(a.Artists))
			}
			reportEmpty(cmd, len(albums))
		case "shows":
			page, err := client.SavedShows(ctx, limit, offset)
			if err != nil {
				return err
			}
			if written, err := writeJSON(cmd, page); written || err != nil {
				return err
			}
			for _, s := range page.Items {
				_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s  %s\n", outputURI("show", s.ID, s.URI), s.Name)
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
				_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s  %s\n", outputURI("episode", e.ID, e.URI), e.Name)
			}
			reportEmpty(cmd, len(page.Items))
		default:
			return fmt.Errorf("unsupported library item type %q (want tracks|albums|shows|episodes)", args[0])
		}
		return nil
	},
}

var librarySaveCmd = &cobra.Command{
	Use:       "save <tracks|albums> <id...>",
	Short:     "Save items to your library",
	Args:      cobra.MinimumNArgs(2),
	ValidArgs: []string{"tracks", "albums"},
	RunE: func(cmd *cobra.Command, args []string) error {
		kind := args[0]
		itemKind := map[string]string{"tracks": "track", "albums": "album"}[kind]
		if itemKind == "" {
			return fmt.Errorf("unsupported library item type %q (want tracks|albums)", kind)
		}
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
		switch kind {
		case "tracks":
			err = client.SaveTracks(cmd.Context(), ids)
		case "albums":
			err = client.SaveAlbums(cmd.Context(), ids)
		default:
			return fmt.Errorf("unsupported library item type %q (want tracks|albums)", kind)
		}
		if err != nil {
			return err
		}
		_, _ = fmt.Fprintln(cmd.OutOrStdout(), "Saved.")
		return nil
	},
}

var libraryRemoveCmd = &cobra.Command{
	Use:       "remove <tracks|albums> <id...>",
	Short:     "Remove items from your library",
	Args:      cobra.MinimumNArgs(2),
	ValidArgs: []string{"tracks", "albums"},
	RunE: func(cmd *cobra.Command, args []string) error {
		kind := args[0]
		itemKind := map[string]string{"tracks": "track", "albums": "album"}[kind]
		if itemKind == "" {
			return fmt.Errorf("unsupported library item type %q (want tracks|albums)", kind)
		}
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
		switch kind {
		case "tracks":
			err = client.RemoveTracks(cmd.Context(), ids)
		case "albums":
			err = client.RemoveAlbums(cmd.Context(), ids)
		default:
			return fmt.Errorf("unsupported library item type %q (want tracks|albums)", kind)
		}
		if err != nil {
			return err
		}
		_, _ = fmt.Fprintln(cmd.OutOrStdout(), "Removed.")
		return nil
	},
}

func init() {
	addPageFlags(libraryListCmd, 20)
	libraryCmd.AddCommand(libraryListCmd, librarySaveCmd, libraryRemoveCmd)
	rootCmd.AddCommand(libraryCmd)
}
