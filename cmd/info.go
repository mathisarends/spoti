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
		kind, id := args[0], args[1]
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
			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s — %s (%s)\n", t.Name, artistNames(t.Artists), t.Album.Name)
		case "album":
			a, err := client.GetAlbum(ctx, id)
			if err != nil {
				return err
			}
			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s — %s (%s)\n", a.Name, artistNames(a.Artists), a.ReleaseDate)
		case "artist":
			a, err := client.GetArtist(ctx, id)
			if err != nil {
				return err
			}
			_, _ = fmt.Fprintln(cmd.OutOrStdout(), a.Name)
		case "playlist":
			p, err := client.GetPlaylist(ctx, id)
			if err != nil {
				return err
			}
			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s by %s (%d tracks)\n", p.Name, p.Owner.DisplayName, p.Tracks.Total)
		case "show":
			s, err := client.GetShow(ctx, id)
			if err != nil {
				return err
			}
			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s — %s\n", s.Name, s.Publisher)
		case "episode":
			e, err := client.GetEpisode(ctx, id)
			if err != nil {
				return err
			}
			_, _ = fmt.Fprintln(cmd.OutOrStdout(), e.Name)
		default:
			return fmt.Errorf("unknown item type %q (want track|album|artist|playlist|show|episode)", kind)
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(infoCmd)
}
