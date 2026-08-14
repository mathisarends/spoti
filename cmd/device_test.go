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
	if !strings.Contains(out, "Phone") || !strings.Contains(out, "(active)") {
		t.Errorf("output = %q", out)
	}
}

func TestDeviceTransfer(t *testing.T) {
	var gotBody map[string]any
	client := newFakeClient(t, func(w http.ResponseWriter, r *http.Request) {
		decodeJSONFixture(t, r, &gotBody)
		w.WriteHeader(http.StatusOK)
	})
	withClient(t, client)

	_, err := execute(t, "device", "transfer", "dev1", "--play=false")
	if err != nil {
		t.Fatalf("execute() error = %v", err)
	}
	if gotBody["play"] != false {
		t.Errorf("body = %+v", gotBody)
	}
}
