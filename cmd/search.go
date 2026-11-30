package cmd

import (
	"strings"

	"github.com/spf13/cobra"
)

var searchKinds = []string{"track", "album", "artist", "playlist", "show", "episode"}

var searchCmd = &cobra.Command{
	Use:   "search <track|album|artist|playlist|show|episode> <query...>",
	Short: "Search the Spotify catalog",
	Long: `Search the Spotify catalog.

Multi-word queries need no quoting. Spotify field filters work too, e.g.
"artist:queen year:1975". Each result line starts with its Spotify URI.`,
	Example: `  spoti search track bohemian rhapsody
  spoti search album artist:radiohead --limit 5
  spoti search playlist deep focus --json`,
	Args: cobra.MinimumNArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		kind, ok := normalizeKind(args[0], searchKinds...)
		if !ok {
			return usageErrorf("unknown search type %q (want %s)", args[0], strings.Join(searchKinds, "|"))
		}
		query := strings.Join(args[1:], " ")
		limit, offset, err := pageValues(cmd, 10)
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
			if written, err := writeJSON(cmd, result.Tracks); written || err != nil || result.Tracks == nil {
				return err
			}
			for _, t := range result.Tracks.Items {
				printf(cmd, "%s  %s\n", outputURI("track", t.ID, t.URI), describeTrack(&t))
			}
			reportEmpty(cmd, len(result.Tracks.Items))
		case "album":
			if written, err := writeJSON(cmd, result.Albums); written || err != nil || result.Albums == nil {
				return err
			}
			for _, a := range result.Albums.Items {
				printf(cmd, "%s  %s — %s\n", outputURI("album", a.ID, a.URI), a.Name, artistNames(a.Artists))
			}
			reportEmpty(cmd, len(result.Albums.Items))
		case "artist":
			if written, err := writeJSON(cmd, result.Artists); written || err != nil || result.Artists == nil {
				return err
			}
			for _, a := range result.Artists.Items {
				printf(cmd, "%s  %s\n", outputURI("artist", a.ID, a.URI), a.Name)
			}
			reportEmpty(cmd, len(result.Artists.Items))
		case "playlist":
			if written, err := writeJSON(cmd, result.Playlists); written || err != nil || result.Playlists == nil {
				return err
			}
			count := 0
			for _, p := range result.Playlists.Items {
				if p.ID == "" {
					continue
				}
				count++
				printf(cmd, "%s  %s (%s)\n", outputURI("playlist", p.ID, p.URI), p.Name, p.Owner.DisplayName)
			}
			reportEmpty(cmd, count)
		case "show":
			if written, err := writeJSON(cmd, result.Shows); written || err != nil || result.Shows == nil {
				return err
			}
			for _, s := range result.Shows.Items {
				printf(cmd, "%s  %s — %s\n", outputURI("show", s.ID, s.URI), s.Name, s.Publisher)
			}
			reportEmpty(cmd, len(result.Shows.Items))
		case "episode":
			if written, err := writeJSON(cmd, result.Episodes); written || err != nil || result.Episodes == nil {
				return err
			}
			for _, e := range result.Episodes.Items {
				printf(cmd, "%s  %s\n", outputURI("episode", e.ID, e.URI), e.Name)
			}
			reportEmpty(cmd, len(result.Episodes.Items))
		}
		return nil
	},
}

func init() {
	addPageFlags(searchCmd, 10, 10)
	rootCmd.AddCommand(searchCmd)
}
