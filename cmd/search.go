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
		if !contains([]string{"track", "album", "artist", "playlist", "show", "episode"}, kind) {
			return fmt.Errorf("unknown search type %q (want track|album|artist|playlist|show|episode)", kind)
		}
		query := strings.Join(args[1:], " ")
		limit, offset, err := pageValues(cmd)
		if err != nil {
			return err
		}

		client, err := newClient()
		if err != nil {
			return err
		}
		result, err := client.Search(cmd.Context(), query, []string{kind}, limit, offset)
		if err != nil {
			return err
		}

		switch kind {
		case "track":
			if written, err := writeJSON(cmd, result.Tracks); written || err != nil {
				return err
			}
			for _, t := range result.Tracks.Items {
				_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s  %s — %s\n", outputURI("track", t.ID, t.URI), t.Name, artistNames(t.Artists))
			}
			reportEmpty(cmd, len(result.Tracks.Items))
		case "album":
			if written, err := writeJSON(cmd, result.Albums); written || err != nil {
				return err
			}
			for _, a := range result.Albums.Items {
				_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s  %s — %s\n", outputURI("album", a.ID, a.URI), a.Name, artistNames(a.Artists))
			}
			reportEmpty(cmd, len(result.Albums.Items))
		case "artist":
			if written, err := writeJSON(cmd, result.Artists); written || err != nil {
				return err
			}
			for _, a := range result.Artists.Items {
				_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s  %s\n", outputURI("artist", a.ID, a.URI), a.Name)
			}
			reportEmpty(cmd, len(result.Artists.Items))
		case "playlist":
			if written, err := writeJSON(cmd, result.Playlists); written || err != nil {
				return err
			}
			for _, p := range result.Playlists.Items {
				_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s  %s (%s)\n", outputURI("playlist", p.ID, p.URI), p.Name, p.Owner.DisplayName)
			}
			reportEmpty(cmd, len(result.Playlists.Items))
		case "show":
			if written, err := writeJSON(cmd, result.Shows); written || err != nil {
				return err
			}
			for _, s := range result.Shows.Items {
				_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s  %s — %s\n", outputURI("show", s.ID, s.URI), s.Name, s.Publisher)
			}
			reportEmpty(cmd, len(result.Shows.Items))
		case "episode":
			if written, err := writeJSON(cmd, result.Episodes); written || err != nil {
				return err
			}
			for _, e := range result.Episodes.Items {
				_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s  %s\n", outputURI("episode", e.ID, e.URI), e.Name)
			}
			reportEmpty(cmd, len(result.Episodes.Items))
		default:
			return fmt.Errorf("unknown search type %q (want track|album|artist|playlist|show|episode)", kind)
		}
		return nil
	},
}

func init() {
	addPageFlags(searchCmd, 10)
	rootCmd.AddCommand(searchCmd)
}
