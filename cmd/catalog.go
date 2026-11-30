package cmd

import (
	"context"

	"github.com/mathisarends/spoti/internal/spotify"
	"github.com/spf13/cobra"
)

// Spotify caps these endpoints below its usual page size of 50.
const (
	searchLimit       = 10
	artistAlbumsLimit = 10
)

func newCatalogCmd() *cobra.Command {
	return group("catalog", "Search and look up anything on Spotify", catalogSearchCmd(), catalogGetCmd(), catalogItemsCmd())
}

func catalogSearchCmd() *cobra.Command {
	cmd := leaf(effectRead, &cobra.Command{
		Use:   "search <query> --type <type>",
		Short: "Search the catalog by text",
		Long: `Search the catalog by text.

Quote queries with spaces. Spotify field filters work, e.g.
"artist:queen year:1975". Pass the uri of a result to other commands.`,
		Example: `  spoti catalog search "bohemian rhapsody" --type track
  spoti catalog search artist:radiohead --type album --limit 5`,
		Args: cobra.ExactArgs(1),
	})
	kind := requiredEnumFlag(cmd, "type", "kind of item to search", catalogKinds...)
	limit := limitFlag(cmd, searchLimit, searchLimit)
	cursor := cursorFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		if args[0] == "" {
			return usageErrorf("the query must not be empty")
		}
		client, err := newClient()
		if err != nil {
			return err
		}
		n, offset := *limit.value, cursor.offset()
		result, err := client.Search(cmd.Context(), args[0], kind.value, n, offset)
		if err != nil {
			return err
		}
		return writeItems(cmd, searchPage(result, kind.value, n, offset))
	}
	return cmd
}

func searchPage(r *spotify.SearchResult, kind string, limit, offset int) list[item] {
	switch kind {
	case "track":
		return offsetPage(r.Tracks, limit, offset, fromTrack)
	case "album":
		return offsetPage(r.Albums, limit, offset, fromAlbum)
	case "artist":
		return offsetPage(r.Artists, limit, offset, fromArtist)
	case "playlist":
		return offsetPage(r.Playlists, limit, offset, fromPlaylist)
	case "show":
		return offsetPage(r.Shows, limit, offset, fromShow)
	}
	return offsetPage(r.Episodes, limit, offset, fromEpisode)
}

func catalogGetCmd() *cobra.Command {
	return leaf(effectRead, &cobra.Command{
		Use:     "get <ref>",
		Short:   "Show one track, album, artist, playlist, show, or episode",
		Example: "  spoti catalog get spotify:track:4u7EnebtmKWzUH433cf5Qv",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			r, err := parseRef(args[0], catalogKinds...)
			if err != nil {
				return err
			}
			client, err := newClient()
			if err != nil {
				return err
			}
			found, err := fetchItem(cmd.Context(), client, r)
			if err != nil {
				return err
			}
			if found == nil {
				return failf(codeNotFound, "%s is not available", r.URI())
			}
			return writeRead(cmd, found, itemLine(found))
		},
	})
}

func fetchItem(ctx context.Context, client *spotify.Client, r ref) (item, error) {
	switch r.Kind {
	case "track":
		return fetch(ctx, client.GetTrack, fromTrack, r.ID)
	case "album":
		return fetch(ctx, client.GetAlbum, fromAlbum, r.ID)
	case "artist":
		return fetch(ctx, client.GetArtist, fromArtist, r.ID)
	case "playlist":
		return fetch(ctx, client.GetPlaylist, fromPlaylist, r.ID)
	case "show":
		return fetch(ctx, client.GetShow, fromShow, r.ID)
	}
	return fetch(ctx, client.GetEpisode, fromEpisode, r.ID)
}

func fetch[T any](ctx context.Context, get func(context.Context, string) (T, error), convert func(T) item, id string) (item, error) {
	value, err := get(ctx, id)
	if err != nil {
		return nil, err
	}
	return convert(value), nil
}

func catalogItemsCmd() *cobra.Command {
	cmd := leaf(effectRead, &cobra.Command{
		Use:   "items <ref>",
		Short: "List what an album, artist, playlist, or show contains",
		Long: `List what an album, artist, playlist, or show contains.

An album contains tracks, an artist albums, a playlist tracks and episodes,
and a show episodes. Artists return at most 10 albums per page. Spotify only
reveals the items of playlists you own or collaborate on.`,
		Example: `  spoti catalog items spotify:album:4LH4d3cOWNNsVw41Gqt2kv
  spoti catalog items spotify:playlist:37i9dQZF1DXcBWIGoYBM5M --limit 50`,
		Args: cobra.ExactArgs(1),
	})
	limit := limitFlag(cmd, 20, 50)
	cursor := cursorFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		r, err := parseRef(args[0], "album", "artist", "playlist", "show")
		if err != nil {
			return err
		}
		n := *limit.value
		if r.Kind == "artist" && n > artistAlbumsLimit {
			if cmd.Flags().Changed("limit") {
				return usageErrorf("--limit must be at most %d for an artist", artistAlbumsLimit)
			}
			n = artistAlbumsLimit
		}
		client, err := newClient()
		if err != nil {
			return err
		}
		page, err := fetchItems(cmd.Context(), client, r, n, cursor.offset())
		if err != nil {
			return err
		}
		return writeItems(cmd, page)
	}
	return cmd
}

func fetchItems(ctx context.Context, client *spotify.Client, r ref, limit, offset int) (list[item], error) {
	switch r.Kind {
	case "album":
		return fetchPage(ctx, client.AlbumTracks, fromTrack, r.ID, limit, offset)
	case "artist":
		return fetchPage(ctx, client.ArtistAlbums, fromAlbum, r.ID, limit, offset)
	case "playlist":
		return fetchPage(ctx, client.PlaylistItems, fromPlaylistEntry, r.ID, limit, offset)
	}
	return fetchPage(ctx, client.ShowEpisodes, fromEpisode, r.ID, limit, offset)
}

func fetchPage[T any](ctx context.Context, get func(context.Context, string, int, int) (*spotify.Paging[T], error), convert func(T) item, id string, limit, offset int) (list[item], error) {
	page, err := get(ctx, id, limit, offset)
	if err != nil {
		return list[item]{}, err
	}
	return offsetPage(page, limit, offset, convert), nil
}
