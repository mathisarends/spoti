package cmd

import (
	"net/http"
	"strings"
	"testing"

	"github.com/mathisarends/spoti/internal/spotify"
)

func TestSearchCmd(t *testing.T) {
	var gotQuery, gotType, gotLimit string
	client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.Query().Get("q")
		gotType = r.URL.Query().Get("type")
		gotLimit = r.URL.Query().Get("limit")
		writeJSONFixture(t, w, spotify.SearchResult{
			Tracks: &spotify.Paging[spotify.Track]{Items: []spotify.Track{
				{URI: "spotify:track:1", Name: "Song", Artists: []spotify.Artist{{Name: "Artist"}}},
			}},
		})
	})
	withClient(t, client)

	out, err := execute(t, "search", "track", "daft", "punk", "--limit", "5")
	if err != nil {
		t.Fatalf("execute() error = %v", err)
	}
	if gotQuery != "daft punk" || gotType != "track" || gotLimit != "5" {
		t.Errorf("query = %q, type = %q, limit = %q", gotQuery, gotType, gotLimit)
	}
	if !strings.Contains(out, "spotify:track:1  Song — Artist") {
		t.Errorf("output = %q", out)
	}
}

func TestSearchCmdUnknownKind(t *testing.T) {
	client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSONFixture(t, w, spotify.SearchResult{})
	})
	withClient(t, client)

	if _, err := execute(t, "search", "bogus", "query"); err == nil {
		t.Error("execute() error = nil, want error for unknown search type")
	}
}
