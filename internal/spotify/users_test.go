package spotify

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

func TestMeAndGetUser(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/me":
			writeJSON(t, w, User{ID: "me-id"})
		case "/users/other":
			writeJSON(t, w, User{ID: "other"})
		default:
			t.Errorf("unexpected path %q", r.URL.Path)
		}
	})

	me, err := client.Me(context.Background())
	if err != nil || me.ID != "me-id" {
		t.Errorf("Me() = %+v, err = %v", me, err)
	}

	other, err := client.GetUser(context.Background(), "other")
	if err != nil || other.ID != "other" {
		t.Errorf("GetUser() = %+v, err = %v", other, err)
	}
}

func TestFollowUnfollowCheckFollowing(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("type"); got != "artist" {
			t.Errorf("type = %q", got)
		}
		switch r.Method {
		case http.MethodPut, http.MethodDelete:
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode: %v", err)
			}
			ids, ok := body["ids"].([]any)
			if !ok || len(ids) != 1 || ids[0] != "a1" {
				t.Errorf("ids = %v", body["ids"])
			}
			w.WriteHeader(http.StatusOK)
		case http.MethodGet:
			writeJSON(t, w, []bool{true})
		}
	})

	if err := client.Follow(context.Background(), "artist", []string{"a1"}); err != nil {
		t.Fatalf("Follow() error = %v", err)
	}
	if err := client.Unfollow(context.Background(), "artist", []string{"a1"}); err != nil {
		t.Fatalf("Unfollow() error = %v", err)
	}
	got, err := client.CheckFollowing(context.Background(), "artist", []string{"a1"})
	if err != nil || len(got) != 1 || !got[0] {
		t.Errorf("CheckFollowing() = %v, err = %v", got, err)
	}
}
