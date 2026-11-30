package spotify

import "encoding/json"

type Paging[T any] struct {
	Items  []T     `json:"items"`
	Total  int     `json:"total"`
	Limit  int     `json:"limit"`
	Offset int     `json:"offset"`
	Next   *string `json:"next"`
}

type Artist struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	URI  string `json:"uri"`
}

type Album struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	URI         string   `json:"uri"`
	ReleaseDate string   `json:"release_date"`
	Artists     []Artist `json:"artists"`
}

type Track struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	URI         string   `json:"uri"`
	Type        string   `json:"type,omitempty"`
	DurationMs  int      `json:"duration_ms"`
	Explicit    bool     `json:"explicit"`
	Artists     []Artist `json:"artists,omitempty"`
	Album       *Album   `json:"album,omitempty"`
	Description string   `json:"description,omitempty"`
	// Show is set instead of Artists/Album when the item is a podcast episode.
	Show *Show `json:"show,omitempty"`
}

type Show struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	URI         string `json:"uri"`
	Description string `json:"description"`
}

type Episode struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	URI         string `json:"uri"`
	DurationMs  int    `json:"duration_ms"`
	Description string `json:"description"`
	Show        *Show  `json:"show,omitempty"`
}

type Playlist struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	URI         string `json:"uri"`
	Description string `json:"description"`
	Public      *bool  `json:"public"`
	Owner       User   `json:"owner"`
	// Items is nil for playlists whose contents Spotify withholds.
	Items *PlaylistSummary `json:"items,omitempty"`
}

type PlaylistSummary struct {
	Total int `json:"total"`
}

// UnmarshalJSON also accepts the pre-2026 field name "tracks".
func (p *Playlist) UnmarshalJSON(data []byte) error {
	type plain Playlist
	var raw struct {
		plain
		Tracks *PlaylistSummary `json:"tracks"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	*p = Playlist(raw.plain)
	if p.Items == nil {
		p.Items = raw.Tracks
	}
	return nil
}

type PlaylistItem struct {
	AddedAt string `json:"added_at"`
	Item    *Track `json:"item"`
}

// UnmarshalJSON also accepts the pre-2026 field name "track".
func (p *PlaylistItem) UnmarshalJSON(data []byte) error {
	var raw struct {
		AddedAt string `json:"added_at"`
		Item    *Track `json:"item"`
		Track   *Track `json:"track"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	p.AddedAt, p.Item = raw.AddedAt, raw.Item
	if p.Item == nil {
		p.Item = raw.Track
	}
	return nil
}

// SavedItem holds exactly one of its item fields, matching the requested kind.
type SavedItem struct {
	AddedAt string   `json:"added_at"`
	Track   *Track   `json:"track,omitempty"`
	Album   *Album   `json:"album,omitempty"`
	Show    *Show    `json:"show,omitempty"`
	Episode *Episode `json:"episode,omitempty"`
}

type User struct {
	ID          string `json:"id"`
	DisplayName string `json:"display_name"`
	URI         string `json:"uri"`
}

type Device struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Type          string `json:"type"`
	IsActive      bool   `json:"is_active"`
	IsRestricted  bool   `json:"is_restricted"`
	VolumePercent *int   `json:"volume_percent"`
}

type PlaybackState struct {
	IsPlaying            bool   `json:"is_playing"`
	ProgressMs           int    `json:"progress_ms"`
	Item                 *Track `json:"item"`
	CurrentlyPlayingType string `json:"currently_playing_type,omitempty"`
	Device               Device `json:"device"`
	ShuffleState         bool   `json:"shuffle_state"`
	RepeatState          string `json:"repeat_state"`
	Context              *struct {
		URI string `json:"uri"`
	} `json:"context"`
}

type SearchResult struct {
	Tracks    *Paging[*Track]    `json:"tracks,omitempty"`
	Artists   *Paging[*Artist]   `json:"artists,omitempty"`
	Albums    *Paging[*Album]    `json:"albums,omitempty"`
	Playlists *Paging[*Playlist] `json:"playlists,omitempty"`
	Shows     *Paging[*Show]     `json:"shows,omitempty"`
	Episodes  *Paging[*Episode]  `json:"episodes,omitempty"`
}

type PlayHistoryItem struct {
	Track    *Track `json:"track"`
	PlayedAt string `json:"played_at"`
}

type PlayHistory struct {
	Items   []PlayHistoryItem `json:"items"`
	Next    *string           `json:"next"`
	Cursors *struct {
		Before string `json:"before"`
	} `json:"cursors,omitempty"`
}
