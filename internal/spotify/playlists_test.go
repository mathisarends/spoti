package spotify

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"testing"
)

func TestPlaylistsAcceptCurrentAndLegacyFields(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/me/playlists":
			_, _ = w.Write([]byte(`{"items":[{"id":"p1","items":{"total":3}},{"id":"p2","tracks":{"total":4}},{"id":"p3"},null]}`))
		case "/playlists/p1/items":
			_, _ = w.Write([]byte(`{"items":[{"added_at":"2026","item":{"id":"t1"}},{"track":{"id":"old"}},{"item":null}]}`))
		}
	})

	playlists, err := client.UserPlaylists(context.Background(), 20, 0)
	if err != nil || len(playlists.Items) != 4 {
		t.Fatalf("UserPlaylists() = %+v, %v", playlists, err)
	}
	if p := playlists.Items; p[0].Items.Total != 3 || p[1].Items.Total != 4 || p[2].Items != nil || p[3] != nil {
		t.Errorf("UserPlaylists() = %+v", p)
	}

	items, err := client.PlaylistItems(context.Background(), "p1", 20, 0)
	if err != nil || len(items.Items) != 3 {
		t.Fatalf("PlaylistItems() = %+v, %v", items, err)
	}
	if i := items.Items; i[0].Item.ID != "t1" || i[0].AddedAt != "2026" || i[1].Item.ID != "old" || i[2].Item != nil {
		t.Errorf("PlaylistItems() = %+v", i)
	}
}

type playlistRequest struct {
	method   string
	URIs     []string `json:"uris"`
	Position *int     `json:"position"`
	Items    []struct {
		URI string `json:"uri"`
	} `json:"items"`
}

func recordPlaylistRequests(t *testing.T, failOn int) (*Client, *[]playlistRequest) {
	var requests []playlistRequest
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		request := playlistRequest{method: r.Method}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
		}
		if r.URL.Path != "/playlists/p1/items" || len(request.URIs) > playlistBatchSize || len(request.Items) > playlistBatchSize {
			t.Errorf("%s %s with %d items", r.Method, r.URL.Path, len(request.URIs)+len(request.Items))
		}
		requests = append(requests, request)
		if len(requests) == failOn {
			w.WriteHeader(http.StatusForbidden)
		}
	})
	return client, &requests
}

func TestAddPlaylistItemsKeepsOrderAcrossBatches(t *testing.T) {
	client, requests := recordPlaylistRequests(t, 0)
	position := 5
	if err := client.AddPlaylistItems(context.Background(), "p1", manyURIs(150), &position); err != nil {
		t.Fatal(err)
	}
	got := *requests
	if len(got) != 2 || *got[0].Position != 5 || *got[1].Position != 105 || len(got[1].URIs) != 50 {
		t.Errorf("requests = %+v", got)
	}

	client, requests = recordPlaylistRequests(t, 0)
	if err := client.AddPlaylistItems(context.Background(), "p1", manyURIs(1), nil); err != nil || (*requests)[0].Position != nil {
		t.Errorf("append = %+v, %v", *requests, err)
	}
}

func TestReplacePlaylistItemsReplacesOnceThenAppends(t *testing.T) {
	client, requests := recordPlaylistRequests(t, 0)
	if err := client.ReplacePlaylistItems(context.Background(), "p1", manyURIs(201)); err != nil {
		t.Fatal(err)
	}
	var methods []string
	for _, r := range *requests {
		methods = append(methods, r.method)
	}
	if !slices.Equal(methods, []string{http.MethodPut, http.MethodPost, http.MethodPost}) {
		t.Errorf("methods = %v", methods)
	}
}

func TestRemovePlaylistItemsReportsConfirmedBatches(t *testing.T) {
	client, requests := recordPlaylistRequests(t, 2)
	uris := manyURIs(150)
	err := client.RemovePlaylistItems(context.Background(), "p1", uris)
	var partial *PartialError
	if !errors.As(err, &partial) || !slices.Equal(partial.Applied, uris[:100]) || partial.Total != 150 {
		t.Errorf("err = %v", err)
	}
	if first := (*requests)[0]; first.method != http.MethodDelete || first.Items[0].URI != uris[0] {
		t.Errorf("request = %+v", first)
	}
}

func TestUpdatePlaylistSendsOnlyChanges(t *testing.T) {
	var body map[string]any
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || r.URL.Path != "/playlists/p1" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
	})
	public := false
	err := client.UpdatePlaylist(context.Background(), "p1", PlaylistDetails{Public: &public})
	if err != nil || len(body) != 1 || body["public"] != false {
		t.Errorf("body = %v, err = %v", body, err)
	}
}
