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
		client, err := newClient()
		if err != nil {
			return err
		}
		limit, _ := cmd.Flags().GetInt("limit")
		ctx := cmd.Context()

		switch args[0] {
		case "tracks":
			tracks, err := client.SavedTracks(ctx, limit, 0)
			if err != nil {
				return err
			}
			for _, t := range tracks {
				_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s  %s — %s\n", t.URI, t.Name, artistNames(t.Artists))
			}
		case "albums":
			albums, err := client.SavedAlbums(ctx, limit, 0)
			if err != nil {
				return err
			}
			for _, a := range albums {
				_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s  %s — %s\n", a.URI, a.Name, artistNames(a.Artists))
			}
		case "shows":
			page, err := client.SavedShows(ctx, limit, 0)
			if err != nil {
				return err
			}
			for _, s := range page.Items {
				_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s  %s\n", s.URI, s.Name)
			}
		case "episodes":
			page, err := client.SavedEpisodes(ctx, limit, 0)
			if err != nil {
				return err
			}
			for _, e := range page.Items {
				_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s  %s\n", e.URI, e.Name)
			}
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
		client, err := newClient()
		if err != nil {
			return err
		}
		kind, ids := args[0], args[1:]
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
		client, err := newClient()
		if err != nil {
			return err
		}
		kind, ids := args[0], args[1:]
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
	libraryListCmd.Flags().Int("limit", 20, "max results")
	libraryCmd.AddCommand(libraryListCmd, librarySaveCmd, libraryRemoveCmd)
	rootCmd.AddCommand(libraryCmd)
}
