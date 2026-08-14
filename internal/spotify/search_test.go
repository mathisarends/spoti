package spotify

import (
	"context"
	"net/http"
	"testing"
)

func TestSearch(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("q") != "daft punk" || q.Get("type") != "track,artist" || q.Get("limit") != "5" || q.Get("offset") != "10" {
			t.Errorf("query = %v", q)
		}
		writeJSON(t, w, SearchResult{Tracks: &Paging[Track]{Items: []Track{{ID: "t1"}}}})
	})

	result, err := client.Search(context.Background(), "daft punk", []string{"track", "artist"}, 5, 10)
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	if result.Tracks == nil || len(result.Tracks.Items) != 1 {
		t.Errorf("Search() = %+v", result)
	}
}
