package cmd

import (
	"strconv"
	"strings"

	"github.com/mathisarends/spoti/internal/spotify"
)

// item is the one shape every command uses for a catalog entry: type, uri,
// and name, plus fields that depend only on the type.
type item interface {
	base() *itemBase
	label() string
}

type itemBase struct {
	Type     string `json:"type"`
	URI      string `json:"uri"`
	Name     string `json:"name"`
	AddedAt  string `json:"added_at,omitempty"`
	PlayedAt string `json:"played_at,omitempty"`
}

func (b *itemBase) base() *itemBase { return b }

func (b *itemBase) label() string { return b.Name }

type namedRef struct {
	// URI is null for credits of local files, which Spotify does not identify.
	URI  *string `json:"uri"`
	Name string  `json:"name"`
}

type albumRef struct {
	namedRef
	ReleaseDate string `json:"release_date"`
}

type trackItem struct {
	itemBase
	Artists    []namedRef `json:"artists"`
	Album      *albumRef  `json:"album"`
	DurationMs int        `json:"duration_ms"`
	Explicit   bool       `json:"explicit"`
}

func (t *trackItem) label() string { return withArtists(t.Name, t.Artists) }

type episodeItem struct {
	itemBase
	Show        *namedRef `json:"show"`
	DurationMs  int       `json:"duration_ms"`
	Description string    `json:"description"`
}

func (e *episodeItem) label() string {
	if e.Show == nil {
		return e.Name
	}
	return e.Name + " — " + e.Show.Name
}

type albumItem struct {
	itemBase
	Artists     []namedRef `json:"artists"`
	ReleaseDate string     `json:"release_date"`
}

func (a *albumItem) label() string { return withArtists(a.Name, a.Artists) }

type artistItem struct{ itemBase }

type playlistItem struct {
	itemBase
	Description string   `json:"description"`
	Public      *bool    `json:"public"`
	Owner       namedRef `json:"owner"`
	// ItemCount is null when Spotify withholds the playlist's contents.
	ItemCount *int `json:"item_count"`
}

func (p *playlistItem) label() string {
	if p.ItemCount == nil {
		return p.Name
	}
	return p.Name + " (" + plural(*p.ItemCount, "item") + ")"
}

type showItem struct {
	itemBase
	Description string `json:"description"`
}

type userItem struct{ itemBase }

func itemLine(it item) string { return it.base().URI + "  " + it.label() }

func newBase(kind, id, uri, name string) itemBase {
	if uri == "" {
		uri = spotifyURI(kind, id)
	}
	return itemBase{Type: kind, URI: uri, Name: name}
}

// Spotify returns null or blank entries for content that became unavailable;
// the from* constructors turn those into nil and lists drop them.
func missing(id, uri string) bool { return id == "" && uri == "" }

func fromTrack(t *spotify.Track) item {
	if t == nil || missing(t.ID, t.URI) {
		return nil
	}
	if t.Type == "episode" || t.Show != nil {
		return fromEpisode(&spotify.Episode{ID: t.ID, Name: t.Name, URI: t.URI, DurationMs: t.DurationMs, Description: t.Description, Show: t.Show})
	}
	out := &trackItem{itemBase: newBase("track", t.ID, t.URI, t.Name), Artists: artistRefs(t.Artists), DurationMs: t.DurationMs, Explicit: t.Explicit}
	if t.Album != nil && !missing(t.Album.ID, t.Album.URI) {
		out.Album = &albumRef{newRef("album", t.Album.ID, t.Album.URI, t.Album.Name), t.Album.ReleaseDate}
	}
	return out
}

func fromEpisode(e *spotify.Episode) item {
	if e == nil || missing(e.ID, e.URI) {
		return nil
	}
	out := &episodeItem{itemBase: newBase("episode", e.ID, e.URI, e.Name), DurationMs: e.DurationMs, Description: e.Description}
	if e.Show != nil && !missing(e.Show.ID, e.Show.URI) {
		out.Show = ptr(newRef("show", e.Show.ID, e.Show.URI, e.Show.Name))
	}
	return out
}

func fromAlbum(a *spotify.Album) item {
	if a == nil || missing(a.ID, a.URI) {
		return nil
	}
	return &albumItem{newBase("album", a.ID, a.URI, a.Name), artistRefs(a.Artists), a.ReleaseDate}
}

func fromArtist(a *spotify.Artist) item {
	if a == nil || missing(a.ID, a.URI) {
		return nil
	}
	return &artistItem{newBase("artist", a.ID, a.URI, a.Name)}
}

func fromPlaylist(p *spotify.Playlist) item {
	if p == nil || missing(p.ID, p.URI) {
		return nil
	}
	out := &playlistItem{
		itemBase:    newBase("playlist", p.ID, p.URI, p.Name),
		Description: p.Description,
		Public:      p.Public,
		Owner:       newRef("user", p.Owner.ID, p.Owner.URI, p.Owner.DisplayName),
	}
	if p.Items != nil {
		out.ItemCount = &p.Items.Total
	}
	return out
}

func fromShow(s *spotify.Show) item {
	if s == nil || missing(s.ID, s.URI) {
		return nil
	}
	return &showItem{newBase("show", s.ID, s.URI, s.Name), s.Description}
}

func fromUser(u *spotify.User) *userItem {
	return &userItem{newBase("user", u.ID, u.URI, u.DisplayName)}
}

func fromSaved(s spotify.SavedItem) item {
	var out item
	switch {
	case s.Track != nil:
		out = fromTrack(s.Track)
	case s.Album != nil:
		out = fromAlbum(s.Album)
	case s.Show != nil:
		out = fromShow(s.Show)
	case s.Episode != nil:
		out = fromEpisode(s.Episode)
	}
	if out != nil {
		out.base().AddedAt = s.AddedAt
	}
	return out
}

func fromPlaylistEntry(p spotify.PlaylistItem) item {
	out := fromTrack(p.Item)
	if out != nil {
		out.base().AddedAt = p.AddedAt
	}
	return out
}

func fromPlay(p spotify.PlayHistoryItem) item {
	out := fromTrack(p.Track)
	if out != nil {
		out.base().PlayedAt = p.PlayedAt
	}
	return out
}

// currentItem is nil when nothing identifiable is playing, e.g. during ads.
func currentItem(state *spotify.PlaybackState) item {
	if state == nil || state.Item == nil {
		return nil
	}
	track := *state.Item
	if track.Type == "" {
		track.Type = state.CurrentlyPlayingType
	}
	return fromTrack(&track)
}

func newRef(kind, id, uri, name string) namedRef {
	if missing(id, uri) {
		return namedRef{Name: name}
	}
	return namedRef{ptr(newBase(kind, id, uri, name).URI), name}
}

func artistRefs(artists []spotify.Artist) []namedRef {
	refs := make([]namedRef, len(artists))
	for i, a := range artists {
		refs[i] = newRef("artist", a.ID, a.URI, a.Name)
	}
	return refs
}

func withArtists(name string, artists []namedRef) string {
	if len(artists) == 0 {
		return name
	}
	names := make([]string, len(artists))
	for i, a := range artists {
		names[i] = a.Name
	}
	return name + " — " + strings.Join(names, ", ")
}

func collect[T any](values []T, convert func(T) item) []item {
	items := make([]item, 0, len(values))
	for _, value := range values {
		if it := convert(value); it != nil {
			items = append(items, it)
		}
	}
	return items
}

func offsetPage[T any](page *spotify.Paging[T], limit, offset int, convert func(T) item) list[item] {
	if page == nil {
		return list[item]{}
	}
	out := list[item]{Items: collect(page.Items, convert), Total: &page.Total}
	if page.Next != nil {
		out.Next = ptr(strconv.Itoa(offset + limit))
	}
	return out
}
