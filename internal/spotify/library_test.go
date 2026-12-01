package spotify

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func manyURIs(n int) []string {
	uris := make([]string, n)
	for i := range uris {
		uris[i] = "spotify:track:" + strconv.Itoa(i)
	}
	return uris
}

func TestSavedItemsOfEveryKind(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		kind := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/me/"), "s")
		_, _ = w.Write([]byte(`{"items":[{"added_at":"2026","` + kind + `":{"id":"x"}}],"total":7,"next":"more"}`))
	})
	for _, kind := range []string{"track", "album", "show", "episode"} {
		page, err := client.SavedItems(context.Background(), kind, 20, 0)
		if err != nil || len(page.Items) != 1 || page.Total != 7 || page.Next == nil || page.Items[0].AddedAt != "2026" {
			t.Fatalf("SavedItems(%s) = %+v, %v", kind, page, err)
		}
		saved := page.Items[0]
		found := map[string]bool{"track": saved.Track != nil, "album": saved.Album != nil, "show": saved.Show != nil, "episode": saved.Episode != nil}
		if !found[kind] {
			t.Errorf("SavedItems(%s) = %+v", kind, saved)
		}
	}
}

func TestLibraryMutationsBatch(t *testing.T) {
	for method, apply := range map[string]func(*Client, context.Context, []string) error{
		http.MethodPut:    (*Client).SaveItems,
		http.MethodDelete: (*Client).RemoveItems,
	} {
		var seen []string
		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			batch := strings.Split(r.URL.Query().Get("uris"), ",")
			if r.Method != method || r.URL.Path != "/me/library" || len(batch) > libraryBatchSize {
				t.Errorf("%s %s with %d URIs", r.Method, r.URL.Path, len(batch))
			}
			seen = append(seen, batch...)
		})
		want := manyURIs(libraryBatchSize + 1)
		if err := apply(client, context.Background(), want); err != nil || !slices.Equal(seen, want) {
			t.Errorf("%s: sent %v, err = %v", method, seen, err)
		}
	}
}

func TestLibraryMutationReportsConfirmedBatches(t *testing.T) {
	calls := 0
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if calls++; calls == 2 {
			w.WriteHeader(http.StatusInternalServerError)
		}
	})
	uris := manyURIs(3 * libraryBatchSize)
	err := client.SaveItems(context.Background(), uris)
	var partial *PartialError
	if !errors.As(err, &partial) || !slices.Equal(partial.Applied, uris[:libraryBatchSize]) || calls != 2 {
		t.Errorf("err = %v after %d calls", err, calls)
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) || !apiErr.Unconfirmed {
		t.Errorf("cause = %+v", apiErr)
	}
}

func TestContainsItemsBatches(t *testing.T) {
	calls := 0
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		writeJSON(t, w, make([]bool, len(strings.Split(r.URL.Query().Get("uris"), ","))))
	})
	got, err := client.ContainsItems(context.Background(), manyURIs(libraryBatchSize+1))
	if err != nil || len(got) != libraryBatchSize+1 || calls != 2 {
		t.Errorf("ContainsItems() = %d results, %v after %d calls", len(got), err, calls)
	}
}

func TestPageQuery(t *testing.T) {
	got := pageQuery(20, 40)
	if len(got) != 2 || got["limit"] != "20" || got["offset"] != "40" {
		t.Errorf("pageQuery(20, 40) = %v", got)
	}
}

func TestContainsBatchFailureReportsNoChanges(t *testing.T) {
	calls := 0
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls == 2 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		writeJSON(t, w, make([]bool, libraryBatchSize))
	})
	_, err := client.ContainsItems(context.Background(), manyURIs(libraryBatchSize+1))
	var apiErr *APIError
	var partial *PartialError
	if calls != 2 || !errors.As(err, &apiErr) || errors.As(err, &partial) || IsUnconfirmed(err) {
		t.Errorf("error = %v after %d calls", err, calls)
	}
}
