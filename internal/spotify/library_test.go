package spotify

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestSavedTracksUnwrapsItems(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/me/tracks" {
			t.Errorf("path = %q", r.URL.Path)
		}
		writeJSON(t, w, Paging[savedTrackItem]{Total: 7, Items: []savedTrackItem{
			{Track: Track{ID: "t1"}},
			{Track: Track{ID: "t2"}},
		}})
	})

	page, err := client.SavedTracks(context.Background(), 20, 0)
	if err != nil {
		t.Fatalf("SavedTracks() error = %v", err)
	}
	if len(page.Items) != 2 || page.Items[0].ID != "t1" || page.Items[1].ID != "t2" || page.Total != 7 {
		t.Errorf("SavedTracks() = %+v", page)
	}
}

func TestSavedAlbumsUnwrapsItems(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(t, w, Paging[savedAlbumItem]{Items: []savedAlbumItem{{Album: Album{ID: "a1"}}}})
	})

	page, err := client.SavedAlbums(context.Background(), 20, 0)
	if err != nil {
		t.Fatalf("SavedAlbums() error = %v", err)
	}
	if len(page.Items) != 1 || page.Items[0].ID != "a1" {
		t.Errorf("SavedAlbums() = %+v", page)
	}
}

func TestSavedShowsAndEpisodes(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/me/shows":
			_, _ = w.Write([]byte(`{"items":[{"show":{"id":"s1"}}]}`))
		case "/me/episodes":
			_, _ = w.Write([]byte(`{"items":[{"episode":{"id":"e1"}}]}`))
		default:
			t.Errorf("unexpected path %q", r.URL.Path)
		}
	})

	shows, err := client.SavedShows(context.Background(), 20, 0)
	if err != nil || len(shows.Items) != 1 || shows.Items[0].ID != "s1" {
		t.Errorf("SavedShows() = %+v, err = %v", shows, err)
	}

	episodes, err := client.SavedEpisodes(context.Background(), 20, 0)
	if err != nil || len(episodes.Items) != 1 || episodes.Items[0].ID != "e1" {
		t.Errorf("SavedEpisodes() = %+v, err = %v", episodes, err)
	}
}

func TestLibraryMutations(t *testing.T) {
	tests := []struct {
		name       string
		wantMethod string
		wantPath   string
		wantIDs    string
		call       func(c *Client) error
	}{
		{"SaveTracks", http.MethodPut, "/me/library", "spotify:track:1,spotify:track:2", func(c *Client) error {
			return c.SaveTracks(context.Background(), []string{"1", "2"})
		}},
		{"RemoveTracks", http.MethodDelete, "/me/library", "spotify:track:1,spotify:track:2", func(c *Client) error {
			return c.RemoveTracks(context.Background(), []string{"1", "2"})
		}},
		{"SaveAlbums", http.MethodPut, "/me/library", "spotify:album:3", func(c *Client) error {
			return c.SaveAlbums(context.Background(), []string{"3"})
		}},
		{"RemoveAlbums", http.MethodDelete, "/me/library", "spotify:album:3", func(c *Client) error {
			return c.RemoveAlbums(context.Background(), []string{"3"})
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotMethod, gotPath, gotIDs string
			client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				gotMethod, gotPath, gotIDs = r.Method, r.URL.Path, r.URL.Query().Get("uris")
				w.WriteHeader(http.StatusOK)
			})

			if err := tt.call(client); err != nil {
				t.Fatalf("%s error = %v", tt.name, err)
			}
			if gotMethod != tt.wantMethod || gotPath != tt.wantPath || gotIDs != tt.wantIDs {
				t.Errorf("got %s %s?ids=%s, want %s %s?ids=%s", gotMethod, gotPath, gotIDs, tt.wantMethod, tt.wantPath, tt.wantIDs)
			}
		})
	}
}

func TestCheckSavedTracks(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("uris"); got != "spotify:track:1,spotify:track:2" {
			t.Errorf("ids = %q", got)
		}
		writeJSON(t, w, []bool{true, false})
	})

	got, err := client.CheckSavedTracks(context.Background(), []string{"1", "2"})
	if err != nil {
		t.Fatalf("CheckSavedTracks() error = %v", err)
	}
	if len(got) != 2 || !got[0] || got[1] {
		t.Errorf("CheckSavedTracks() = %v", got)
	}
}

func TestTopTracksAndArtists(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("time_range"); got != "short_term" {
			t.Errorf("time_range = %q", got)
		}
		switch r.URL.Path {
		case "/me/top/tracks":
			writeJSON(t, w, Paging[Track]{Items: []Track{{ID: "t1"}}})
		case "/me/top/artists":
			writeJSON(t, w, Paging[Artist]{Items: []Artist{{ID: "a1"}}})
		default:
			t.Errorf("unexpected path %q", r.URL.Path)
		}
	})

	tracks, err := client.TopTracks(context.Background(), "short_term", 10, 0)
	if err != nil || len(tracks.Items) != 1 {
		t.Errorf("TopTracks() = %+v, err = %v", tracks, err)
	}
	artists, err := client.TopArtists(context.Background(), "short_term", 10, 0)
	if err != nil || len(artists.Items) != 1 {
		t.Errorf("TopArtists() = %+v, err = %v", artists, err)
	}
}

func TestPageQuery(t *testing.T) {
	got := pageQuery(20, 40)
	want := map[string]string{"limit": "20", "offset": "40"}
	gotJSON, _ := json.Marshal(got)
	wantJSON, _ := json.Marshal(want)
	if string(gotJSON) != string(wantJSON) {
		t.Errorf("pageQuery(20, 40) = %v, want %v", got, want)
	}
}

func TestLibraryBatchBoundary(t *testing.T) {
	var seen []string
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		uris := strings.Split(r.URL.Query().Get("uris"), ",")
		if len(uris) > 40 {
			t.Errorf("oversized request with %d URIs", len(uris))
		}
		seen = append(seen, uris...)
	})
	var ids, want []string
	for i := range 41 {
		id := strconv.Itoa(i)
		ids = append(ids, id)
		want = append(want, "spotify:track:"+id)
	}
	if err := client.SaveTracks(context.Background(), ids); err != nil || !slices.Equal(seen, want) {
		t.Fatalf("saved %v, err=%v", seen, err)
	}
}
