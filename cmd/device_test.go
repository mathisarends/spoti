package cmd

import (
	"net/http"
	"strings"
	"testing"

	"github.com/mathisarends/spoti/internal/spotify"
)

func TestDeviceListEmpty(t *testing.T) {
	client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSONFixture(t, w, map[string]any{"devices": []spotify.Device{}})
	})
	withClient(t, client)

	out, err := execute(t, "device", "list")
	if err != nil {
		t.Fatalf("execute() error = %v", err)
	}
	if !strings.Contains(out, "No devices found.") {
		t.Errorf("output = %q", out)
	}
}

func TestDeviceList(t *testing.T) {
	client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSONFixture(t, w, map[string]any{"devices": []spotify.Device{
			{ID: "d1", Name: "Phone", Type: "Smartphone", VolumePercent: 50, IsActive: true},
		}})
	})
	withClient(t, client)

	out, err := execute(t, "device", "list")
	if err != nil {
		t.Fatalf("execute() error = %v", err)
	}
	if !strings.Contains(out, "* d1") || !strings.Contains(out, "Phone") {
		t.Errorf("output = %q", out)
	}
}

func devicesFixture() map[string]any {
	return map[string]any{"devices": []spotify.Device{
		{ID: "d1", Name: "Kitchen Speaker", Type: "Speaker"},
		{ID: "d2", Name: "Living Room TV", Type: "TV"},
		{ID: "d3", Name: "Living Room Speaker", Type: "Speaker"},
	}}
}

func TestDeviceTransfer(t *testing.T) {
	tests := []struct {
		name, arg, wantID string
	}{
		{"by id", "d2", "d2"},
		{"by exact name, case-insensitive", "living room tv", "d2"},
		{"by unique partial name", "kitchen", "d1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotBody map[string]any
			client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodGet {
					writeJSONFixture(t, w, devicesFixture())
					return
				}
				decodeJSONFixture(t, r, &gotBody)
				w.WriteHeader(http.StatusOK)
			})
			withClient(t, client)

			out, err := execute(t, "device", "transfer", tt.arg, "--no-play")
			if err != nil {
				t.Fatalf("execute() error = %v", err)
			}
			ids, _ := gotBody["device_ids"].([]any)
			if gotBody["play"] != false || len(ids) != 1 || ids[0] != tt.wantID {
				t.Errorf("body = %+v, want device %s without play", gotBody, tt.wantID)
			}
			if !strings.Contains(out, "Playback transferred to") {
				t.Errorf("output = %q", out)
			}
		})
	}
}

func TestDeviceTransferRejectsAmbiguousOrUnknownName(t *testing.T) {
	for _, arg := range []string{"living room", "bathroom"} {
		client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet {
				t.Error("playback must not be transferred for an unresolved device")
			}
			writeJSONFixture(t, w, devicesFixture())
		})
		withClient(t, client)

		if _, err := execute(t, "device", "transfer", arg); err == nil {
			t.Errorf("execute(%q) error = nil, want resolution error", arg)
		}
	}
}
