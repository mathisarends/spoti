package cmd

import (
	"net/http"
	"strings"
	"testing"

	"github.com/mathisarends/spoti/internal/spotify"
)

func TestUserMe(t *testing.T) {
	client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSONFixture(t, w, spotify.User{ID: "me-id", DisplayName: "Me"})
	})
	withClient(t, client)

	out, err := execute(t, "user", "me")
	if err != nil {
		t.Fatalf("execute() error = %v", err)
	}
	if !strings.Contains(out, "Me (me-id)") {
		t.Errorf("output = %q", out)
	}
}

func TestUserTopTracks(t *testing.T) {
	var gotTimeRange string
	client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotTimeRange = r.URL.Query().Get("time_range")
		writeJSONFixture(t, w, spotify.Paging[spotify.Track]{Items: []spotify.Track{
			{Name: "Song", Artists: []spotify.Artist{{Name: "Artist"}}},
		}})
	})
	withClient(t, client)

	out, err := execute(t, "user", "top-tracks", "--time-range", "short_term", "--limit", "20")
	if err != nil {
		t.Fatalf("execute() error = %v", err)
	}
	if gotTimeRange != "short_term" {
		t.Errorf("time_range = %q", gotTimeRange)
	}
	if !strings.Contains(out, "1. Song — Artist") {
		t.Errorf("output = %q", out)
	}
}

func TestUserTopArtists(t *testing.T) {
	client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSONFixture(t, w, spotify.Paging[spotify.Artist]{Items: []spotify.Artist{{Name: "Artist"}}})
	})
	withClient(t, client)

	out, err := execute(t, "user", "top-artists", "--time-range", "medium_term", "--limit", "20")
	if err != nil {
		t.Fatalf("execute() error = %v", err)
	}
	if !strings.Contains(out, "1. Artist") {
		t.Errorf("output = %q", out)
	}
}

func TestUserHistory(t *testing.T) {
	var gotLimit string
	client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotLimit = r.URL.Query().Get("limit")
		writeJSONFixture(t, w, spotify.Paging[spotify.PlaylistTrackItem]{Items: []spotify.PlaylistTrackItem{
			{Track: spotify.Track{Name: "Song", Artists: []spotify.Artist{{Name: "Artist"}}}},
		}})
	})
	withClient(t, client)

	out, err := execute(t, "user", "history", "--limit", "20")
	if err != nil {
		t.Fatalf("execute() error = %v", err)
	}
	if gotLimit != "20" {
		t.Errorf("limit = %q", gotLimit)
	}
	if !strings.Contains(out, "Song — Artist") {
		t.Errorf("output = %q", out)
	}
}
