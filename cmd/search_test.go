package cmd

import (
	"net/http"
	"strings"
	"testing"

	"github.com/mathisarends/spoti/internal/spotify"
)

func TestSearchCmd(t *testing.T) {
	var gotQuery, gotType, gotLimit, gotOffset string
	client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.Query().Get("q")
		gotType = r.URL.Query().Get("type")
		gotLimit = r.URL.Query().Get("limit")
		gotOffset = r.URL.Query().Get("offset")
		writeJSONFixture(t, w, spotify.SearchResult{
			Tracks: &spotify.Paging[spotify.Track]{Items: []spotify.Track{
				{URI: "spotify:track:1", Name: "Song", Artists: []spotify.Artist{{Name: "Artist"}}},
			}},
		})
	})
	withClient(t, client)

	out, err := execute(t, "search", "track", "daft", "punk", "--limit", "5", "--offset", "10")
	if err != nil {
		t.Fatalf("execute() error = %v", err)
	}
	if gotQuery != "daft punk" || gotType != "track" || gotLimit != "5" || gotOffset != "10" {
		t.Errorf("query = %q, type = %q, limit = %q, offset = %q", gotQuery, gotType, gotLimit, gotOffset)
	}
	if !strings.Contains(out, "spotify:track:1  Song — Artist") {
		t.Errorf("output = %q", out)
	}
}

func TestSearchEmptyResultsAreExplicit(t *testing.T) {
	client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSONFixture(t, w, spotify.SearchResult{Tracks: &spotify.Paging[spotify.Track]{}})
	})
	withClient(t, client)

	out, err := execute(t, "search", "track", "nothing")
	if err != nil {
		t.Fatalf("execute() error = %v", err)
	}
	if !strings.Contains(out, "No results.") {
		t.Errorf("output = %q", out)
	}
}

func TestSearchRejectsInvalidPaging(t *testing.T) {
	client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("API should not be called for invalid paging")
	})
	withClient(t, client)

	for _, args := range [][]string{
		{"search", "track", "query", "--limit", "0"},
		{"search", "track", "query", "--limit", "51"},
		{"search", "track", "query", "--offset", "-1"},
	} {
		if _, err := execute(t, args...); err == nil {
			t.Errorf("execute(%v) error = nil", args)
		}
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
