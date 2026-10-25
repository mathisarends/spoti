package cmd

import (
	"strings"

	"github.com/spf13/cobra"
)

var infoCmd = &cobra.Command{
	Use:   "info [track|album|artist|playlist|show|episode] <id|uri|url>",
	Short: "Fetch a single item",
	Long: `Fetch a single item.

The type can be omitted when the item is given as a URI or URL.`,
	Example: `  spoti info spotify:track:4u7EnebtmKWzUH433cf5Qv
  spoti info album 4LH4d3cOWNNsVw41Gqt2kv --json`,
	Args: cobra.RangeArgs(1, 2),
	RunE: func(cmd *cobra.Command, args []string) error {
		var ref spotifyRef
		var err error
		if len(args) == 1 {
			if !strings.HasPrefix(args[0], "spotify:") && !strings.HasPrefix(args[0], "https://") {
				return usageErrorf("cannot tell the type of %q: pass it first, e.g. `spoti info track %s`", args[0], args[0])
			}
			ref, err = parseSpotifyRef(args[0], "", searchKinds...)
		} else {
			kind, ok := normalizeKind(args[0], searchKinds...)
			if !ok {
				return usageErrorf("unknown item type %q (want %s)", args[0], strings.Join(searchKinds, "|"))
			}
			ref, err = parseSpotifyRef(args[1], kind, kind)
		}
		if err != nil {
			return err
		}
		client, err := newClient()
		if err != nil {
			return err
		}
		ctx := cmd.Context()
		id := ref.ID

		switch ref.Kind {
		case "track":
			t, err := client.GetTrack(ctx, id)
			if err != nil {
				return err
			}
			if written, err := writeJSON(cmd, t); written || err != nil {
				return err
			}
			printf(cmd, "%s  %s\n", outputURI("track", t.ID, t.URI), describeTrack(t))
			printf(cmd, "Album: %s | Released: %s | Duration: %s | Popularity: %d | Explicit: %v\n", t.Album.Name, t.Album.ReleaseDate, formatDuration(t.DurationMs), t.Popularity, t.Explicit)
		case "album":
			a, err := client.GetAlbum(ctx, id)
			if err != nil {
				return err
			}
			if written, err := writeJSON(cmd, a); written || err != nil {
				return err
			}
			printf(cmd, "%s  %s — %s (%s)\n", outputURI("album", a.ID, a.URI), a.Name, artistNames(a.Artists), a.ReleaseDate)
		case "artist":
			a, err := client.GetArtist(ctx, id)
			if err != nil {
				return err
			}
			if written, err := writeJSON(cmd, a); written || err != nil {
				return err
			}
			printf(cmd, "%s  %s\n", outputURI("artist", a.ID, a.URI), a.Name)
		case "playlist":
			p, err := client.GetPlaylist(ctx, id)
			if err != nil {
				return err
			}
			if written, err := writeJSON(cmd, p); written || err != nil {
				return err
			}
			printf(cmd, "%s  %s by %s (%d tracks)\n", outputURI("playlist", p.ID, p.URI), p.Name, p.Owner.DisplayName, p.Tracks.Total)
		case "show":
			s, err := client.GetShow(ctx, id)
			if err != nil {
				return err
			}
			if written, err := writeJSON(cmd, s); written || err != nil {
				return err
			}
			printf(cmd, "%s  %s — %s\n", outputURI("show", s.ID, s.URI), s.Name, s.Publisher)
		case "episode":
			e, err := client.GetEpisode(ctx, id)
			if err != nil {
				return err
			}
			if written, err := writeJSON(cmd, e); written || err != nil {
				return err
			}
			printf(cmd, "%s  %s (%s)\n", outputURI("episode", e.ID, e.URI), e.Name, formatDuration(e.DurationMs))
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(infoCmd)
}
