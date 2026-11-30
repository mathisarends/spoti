package spotify

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"testing"
)

func TestPlaybackState(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/me/player" || r.URL.Query().Get("additional_types") != "track,episode" {
			t.Errorf("request = %s", r.URL)
		}
		_, _ = w.Write([]byte(`{"is_playing":true,"item":{"id":"t1"}}`))
	})
	state, err := client.PlaybackState(context.Background())
	if err != nil || !state.IsPlaying || state.Item.ID != "t1" {
		t.Errorf("PlaybackState() = %+v, %v", state, err)
	}
}

func TestPlaybackStateIsNilWithoutPlayer(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })
	if state, err := client.PlaybackState(context.Background()); state != nil || err != nil {
		t.Errorf("PlaybackState() = %+v, %v", state, err)
	}
}

func TestPlaySendsOnlySetFields(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("device_id"); got != "dev1" {
			t.Errorf("device_id = %q", got)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if _, ok := body["context_uri"]; ok || len(body["uris"].([]any)) != 1 {
			t.Errorf("body = %v", body)
		}
	})
	if err := client.Play(context.Background(), PlayOptions{DeviceID: "dev1", URIs: []string{"spotify:track:1"}}); err != nil {
		t.Fatalf("Play() error = %v", err)
	}
}

func TestAddToQueueStopsAtTheFirstFailure(t *testing.T) {
	var queued []string
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if len(queued) == 2 {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		queued = append(queued, r.URL.Query().Get("uri"))
	})
	uris := manyURIs(4)
	err := client.AddToQueue(context.Background(), uris, "")
	var partial *PartialError
	if !errors.As(err, &partial) || !slices.Equal(partial.Applied, uris[:2]) || !slices.Equal(queued, uris[:2]) {
		t.Errorf("err = %v, queued = %v", err, queued)
	}
}

func TestMutationsFlagUnconfirmedOutcomes(t *testing.T) {
	status := http.StatusInternalServerError
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(status) })
	var apiErr *APIError
	if err := client.Next(context.Background(), ""); !errors.As(err, &apiErr) || !apiErr.Unconfirmed {
		t.Errorf("500 on a mutation = %+v", apiErr)
	}
	if _, err := client.Queue(context.Background()); !errors.As(err, &apiErr) || apiErr.Unconfirmed {
		t.Errorf("500 on a read = %+v", apiErr)
	}
	status = http.StatusForbidden
	if err := client.Next(context.Background(), ""); !errors.As(err, &apiErr) || apiErr.Unconfirmed {
		t.Errorf("403 on a mutation = %+v", apiErr)
	}

	t.Setenv("SPOTI_API_BASE_URL", "http://127.0.0.1:1")
	client = NewClient(client.auth.App)
	var netErr *NetworkError
	if err := client.Next(context.Background(), ""); !errors.As(err, &netErr) || !netErr.Unconfirmed {
		t.Errorf("offline mutation = %+v", netErr)
	}
	if _, err := client.Queue(context.Background()); !errors.As(err, &netErr) || netErr.Unconfirmed {
		t.Errorf("offline read = %+v", netErr)
	}
}

func TestDeviceQuery(t *testing.T) {
	if got := deviceQuery(""); len(got) != 0 {
		t.Errorf("deviceQuery(\"\") = %v, want empty map", got)
	}
	if got := deviceQuery("dev1"); got["device_id"] != "dev1" {
		t.Errorf("deviceQuery(\"dev1\") = %v", got)
	}
}
