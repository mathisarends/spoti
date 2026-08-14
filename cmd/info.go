package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var infoCmd = &cobra.Command{
	Use:   "info <track|album|artist|playlist|show|episode> <id>",
	Short: "Fetch a single item by ID",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		kind := args[0]
		if !contains([]string{"track", "album", "artist", "playlist", "show", "episode"}, kind) {
			return fmt.Errorf("unknown item type %q (want track|album|artist|playlist|show|episode)", kind)
		}
		id, err := spotifyID(args[1], kind)
		if err != nil {
			return err
		}
		client, err := newClient()
		if err != nil {
			return err
		}
		ctx := cmd.Context()

		switch kind {
		case "track":
			t, err := client.GetTrack(ctx, id)
			if err != nil {
				return err
			}
			if written, err := writeJSON(cmd, t); written || err != nil {
				return err
			}
			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s  %s — %s\n", outputURI("track", t.ID, t.URI), t.Name, artistNames(t.Artists))
			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Album: %s | Released: %s | Duration: %d ms | Popularity: %d | Explicit: %v\n", t.Album.Name, t.Album.ReleaseDate, t.DurationMs, t.Popularity, t.Explicit)
		case "album":
			a, err := client.GetAlbum(ctx, id)
			if err != nil {
				return err
			}
			if written, err := writeJSON(cmd, a); written || err != nil {
				return err
			}
			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s  %s — %s (%s)\n", outputURI("album", a.ID, a.URI), a.Name, artistNames(a.Artists), a.ReleaseDate)
		case "artist":
			a, err := client.GetArtist(ctx, id)
			if err != nil {
				return err
			}
			if written, err := writeJSON(cmd, a); written || err != nil {
				return err
			}
			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s  %s\n", outputURI("artist", a.ID, a.URI), a.Name)
		case "playlist":
			p, err := client.GetPlaylist(ctx, id)
			if err != nil {
				return err
			}
			if written, err := writeJSON(cmd, p); written || err != nil {
				return err
			}
			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s  %s by %s (%d tracks)\n", outputURI("playlist", p.ID, p.URI), p.Name, p.Owner.DisplayName, p.Tracks.Total)
		case "show":
			s, err := client.GetShow(ctx, id)
			if err != nil {
				return err
			}
			if written, err := writeJSON(cmd, s); written || err != nil {
				return err
			}
			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s  %s — %s\n", outputURI("show", s.ID, s.URI), s.Name, s.Publisher)
		case "episode":
			e, err := client.GetEpisode(ctx, id)
			if err != nil {
				return err
			}
			if written, err := writeJSON(cmd, e); written || err != nil {
				return err
			}
			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s  %s\n", outputURI("episode", e.ID, e.URI), e.Name)
		default:
			return fmt.Errorf("unknown item type %q (want track|album|artist|playlist|show|episode)", kind)
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(infoCmd)
}
