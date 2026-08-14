package cmd

import "testing"

func TestParseSpotifyRef(t *testing.T) {
	tests := []struct {
		name  string
		value string
		kind  string
		id    string
	}{
		{"bare ID", "abc123", "track", "abc123"},
		{"URI", "spotify:album:abc123", "album", "abc123"},
		{"URL", "https://open.spotify.com/track/abc123?si=token", "track", "abc123"},
		{"localized URL", "https://open.spotify.com/intl-de/playlist/abc123", "playlist", "abc123"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ref, err := parseSpotifyRef(tt.value, "track", "track", "album", "playlist")
			if err != nil {
				t.Fatalf("parseSpotifyRef() error = %v", err)
			}
			if ref.Kind != tt.kind || ref.ID != tt.id || ref.URI != "spotify:"+tt.kind+":"+tt.id {
				t.Errorf("parseSpotifyRef() = %+v", ref)
			}
		})
	}
}

func TestParseSpotifyRefRejectsInvalidInput(t *testing.T) {
	values := []string{
		"",
		"spotify:track",
		"spotify:album:abc",
		"http://open.spotify.com/track/abc",
		"https://example.com/track/abc",
		"https://open.spotify.com/track",
	}
	for _, value := range values {
		if _, err := parseSpotifyRef(value, "track", "track"); err == nil {
			t.Errorf("parseSpotifyRef(%q) error = nil", value)
		}
	}
}
