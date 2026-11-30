package spotify

import "encoding/json"

type Paging[T any] struct {
	Items  []T `json:"items"`
	Total  int `json:"total"`
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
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
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	URI        string   `json:"uri"`
	DurationMs int      `json:"duration_ms"`
	Popularity int      `json:"popularity"`
	Explicit   bool     `json:"explicit"`
	Artists    []Artist `json:"artists"`
	Album      Album    `json:"album"`
	Type       string   `json:"type,omitempty"`
	// Show is set instead of Artists/Album when the item is a podcast episode.
	Show *Show `json:"show,omitempty"`
}

type Show struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	URI         string `json:"uri"`
	Publisher   string `json:"publisher"`
	Description string `json:"description"`
}

type Episode struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	URI         string `json:"uri"`
	DurationMs  int    `json:"duration_ms"`
	Description string `json:"description"`
}

type Playlist struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	URI         string `json:"uri"`
	Description string `json:"description"`
	Public      bool   `json:"public"`
	Owner       struct {
		ID          string `json:"id"`
		DisplayName string `json:"display_name"`
	} `json:"owner"`
	Tracks *PlaylistSummary `json:"tracks,omitempty"`
}

type PlaylistSummary struct {
	Total int `json:"total"`
}

// Keep the CLI JSON shape stable across the playlist API field rename.
func (p *Playlist) UnmarshalJSON(data []byte) error {
	type legacy Playlist
	var raw struct {
		legacy
		Items *PlaylistSummary `json:"items"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	*p = Playlist(raw.legacy)
	if raw.Items != nil {
		p.Tracks = raw.Items
	}
	return nil
}

type PlaylistTrackItem struct {
	Track Track `json:"track"`
}

type User struct {
	ID          string `json:"id"`
	DisplayName string `json:"display_name"`
	Email       string `json:"email,omitempty"`
	URI         string `json:"uri"`
}

type Device struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Type          string `json:"type"`
	IsActive      bool   `json:"is_active"`
	IsRestricted  bool   `json:"is_restricted"`
	VolumePercent int    `json:"volume_percent"`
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
		Type string `json:"type"`
		URI  string `json:"uri"`
	} `json:"context"`
}

type QueueResponse struct {
	CurrentlyPlaying *Track  `json:"currently_playing"`
	Queue            []Track `json:"queue"`
}

type SearchResult struct {
	Tracks    *Paging[Track]    `json:"tracks,omitempty"`
	Artists   *Paging[Artist]   `json:"artists,omitempty"`
	Albums    *Paging[Album]    `json:"albums,omitempty"`
	Playlists *Paging[Playlist] `json:"playlists,omitempty"`
	Shows     *Paging[Show]     `json:"shows,omitempty"`
	Episodes  *Paging[Episode]  `json:"episodes,omitempty"`
}

func (p *PlaylistTrackItem) UnmarshalJSON(data []byte) error {
	var raw struct {
		Item  json.RawMessage `json:"item"`
		Track json.RawMessage `json:"track"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	item := raw.Item
	if item == nil {
		item = raw.Track
	}
	p.Track = Track{}
	if item == nil {
		return nil
	}
	return json.Unmarshal(item, &p.Track)
}

type PlayHistoryItem struct {
	Track    Track           `json:"track"`
	PlayedAt string          `json:"played_at"`
	Context  json.RawMessage `json:"context,omitempty"`
}

type PlayHistory struct {
	Items   []PlayHistoryItem `json:"items"`
	Limit   int               `json:"limit"`
	Next    *string           `json:"next"`
	Cursors *struct {
		Before string `json:"before,omitempty"`
		After  string `json:"after,omitempty"`
	} `json:"cursors,omitempty"`
	Total *int `json:"total,omitempty"`
}
