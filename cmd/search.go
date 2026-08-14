package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

var searchCmd = &cobra.Command{
	Use:   "search <track|album|artist|playlist|show|episode> <query>",
	Short: "Search the Spotify catalog",
	Args:  cobra.MinimumNArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		kind := args[0]
		query := strings.Join(args[1:], " ")

		client, err := newClient()
		if err != nil {
			return err
		}
		limit, _ := cmd.Flags().GetInt("limit")

		result, err := client.Search(cmd.Context(), query, []string{kind}, limit, 0)
		if err != nil {
			return err
		}

		switch kind {
		case "track":
			for _, t := range result.Tracks.Items {
				_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s  %s — %s\n", outputURI("track", t.ID, t.URI), t.Name, artistNames(t.Artists))
			}
		case "album":
			for _, a := range result.Albums.Items {
				_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s  %s — %s\n", outputURI("album", a.ID, a.URI), a.Name, artistNames(a.Artists))
			}
		case "artist":
			for _, a := range result.Artists.Items {
				_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s  %s\n", outputURI("artist", a.ID, a.URI), a.Name)
			}
		case "playlist":
			for _, p := range result.Playlists.Items {
				_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s  %s (%s)\n", outputURI("playlist", p.ID, p.URI), p.Name, p.Owner.DisplayName)
			}
		case "show":
			for _, s := range result.Shows.Items {
				_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s  %s — %s\n", outputURI("show", s.ID, s.URI), s.Name, s.Publisher)
			}
		case "episode":
			for _, e := range result.Episodes.Items {
				_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s  %s\n", outputURI("episode", e.ID, e.URI), e.Name)
			}
		default:
			return fmt.Errorf("unknown search type %q (want track|album|artist|playlist|show|episode)", kind)
		}
		return nil
	},
}

func init() {
	searchCmd.Flags().Int("limit", 10, "max results")
	rootCmd.AddCommand(searchCmd)
}
