package cmd

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mathisarends/spoti/internal/config"
	"github.com/mathisarends/spoti/internal/spotify"
)

func TestAPIErrorsHaveStableCodes(t *testing.T) {
	tests := []struct {
		name      string
		response  response
		code      string
		exit      int
		retryable bool
	}{
		{"unauthorized", apiError(401, "expired"), codeNotLoggedIn, exitAuth, false},
		{"premium", response{403, `{"error":{"message":"x","reason":"PREMIUM_REQUIRED"}}`}, codePremiumRequired, exitFailure, false},
		{"restricted", apiError(403, "Player command failed: Restriction violated"), codeRestricted, exitFailure, false},
		{"forbidden", apiError(403, "nope"), codeForbidden, exitFailure, false},
		{"not found", apiError(404, "nope"), codeNotFound, exitFailure, false},
		{"device not found", apiError(404, "Device not found"), codeDeviceNotFound, exitFailure, false},
		{"quota", response{429, `{"error":{"message":"x","reason":"QUOTA_EXCEEDED"}}`}, codeQuotaExceeded, exitFailure, false},
		{"rate limit", apiError(429, "slow down"), codeRateLimited, exitFailure, true},
		{"server error", apiError(503, "down"), codeAPIError, exitFailure, true},
		{"bad request", apiError(400, "bad"), codeAPIError, exitFailure, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			newFakeSpotify(t, map[string]response{"PUT /me/player/play": tt.response})
			f, exit := runError(t, "player", "play", trackURI)
			if f.Code != tt.code || exit != tt.exit || f.Retryable != tt.retryable || f.Message == "" {
				t.Errorf("failure = %+v, exit = %d", f, exit)
			}
		})
	}
}

func TestMissingLoginIsNotANetworkError(t *testing.T) {
	newFakeSpotify(t, nil)
	if err := config.ClearTokens(); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"player", "status"}, {"auth", "status"}, {"queue", "add", trackURI}} {
		if f, exit := runError(t, args...); f.Code != codeNotLoggedIn || exit != exitAuth || f.Retryable {
			t.Errorf("%v: failure = %+v, exit = %d", args, f, exit)
		}
	}
}

func TestRevokedLoginIsNotLoggedIn(t *testing.T) {
	newFakeSpotify(t, nil)
	tokens := newFakeSpotifyTokenServer(t, response{400, `{"error":"invalid_grant"}`})
	saveTokens(t, -time.Hour)
	if f, exit := runError(t, "auth", "status"); f.Code != codeNotLoggedIn || exit != exitAuth {
		t.Errorf("failure = %+v, exit = %d", f, exit)
	}
	if tokens.calls != 1 {
		t.Errorf("token requests = %d", tokens.calls)
	}
}

func TestTokenServerOutageIsRetryable(t *testing.T) {
	newFakeSpotify(t, nil)
	newFakeSpotifyTokenServer(t, response{503, "down"})
	saveTokens(t, -time.Hour)
	if f, _ := runError(t, "queue", "add", trackURI); f.Code != codeAPIError || !f.Retryable {
		t.Errorf("failure = %+v", f)
	}
}

func TestMissingClientID(t *testing.T) {
	newFakeSpotify(t, nil)
	withClientError(t, config.ErrNoClientID)
	if f, exit := runError(t, "player", "status"); f.Code != codeNotConfigured || exit != exitAuth {
		t.Errorf("failure = %+v, exit = %d", f, exit)
	}
}

func TestNetworkFailures(t *testing.T) {
	tests := []struct {
		args      []string
		retryable bool
	}{
		{[]string{"player", "status"}, true},
		{[]string{"player", "play", trackURI}, true},
		{[]string{"library", "add", trackURI}, true},
		{[]string{"queue", "add", trackURI}, false},
		{[]string{"player", "next"}, false},
		{[]string{"playlist", "create", "x"}, false},
		{[]string{"playlist", "add", playlistURI, trackURI}, false},
	}
	for _, tt := range tests {
		newFakeSpotify(t, nil)
		t.Setenv("SPOTI_API_BASE_URL", "http://127.0.0.1:1")
		f, exit := runError(t, tt.args...)
		if f.Code != codeNetwork || exit != exitNetwork || f.Retryable != tt.retryable {
			t.Errorf("%v: failure = %+v, exit = %d", tt.args, f, exit)
		}
	}
}

func TestServerErrorsOnlyRetryableWhenNothingMayHaveHappened(t *testing.T) {
	for args, want := range map[string]bool{
		"player next":                false,
		"playlist replace --yes":     true,
		"playlist add":               false,
		"library add --current":      false,
		"library contains --current": true,
	} {
		down := apiError(500, "down")
		newFakeSpotify(t, map[string]response{
			"GET /me/player":                           {body: playingJSON},
			"POST /me/player/next":                     down,
			"PUT /playlists/" + playlistID + "/items":  down,
			"POST /playlists/" + playlistID + "/items": down,
			"PUT /me/library":                          down,
			"GET /me/library/contains":                 down,
		})
		argv := strings.Fields(args)
		if argv[0] == "playlist" {
			argv = append(argv, playlistURI, trackURI)
		}
		if f, _ := runError(t, argv...); f.Code != codeAPIError || f.Retryable != want {
			t.Errorf("%s: failure = %+v, want retryable %v", args, f, want)
		}
	}
}

func TestPartialFailuresListWhatWasApplied(t *testing.T) {
	fake := newFakeSpotify(t, map[string]response{
		"PUT /me/player/shuffle": apiError(429, "slow down"),
	})
	f, _ := runError(t, "player", "set", "--repeat", "off", "--shuffle", "on", "--volume", "10")
	if !slices.Equal(f.Applied, []string{"volume"}) || f.Code != codeRateLimited || !f.Retryable {
		t.Errorf("failure = %+v", f)
	}
	if last := fake.calls[len(fake.calls)-1].String(); last != "PUT /me/player/shuffle" {
		t.Errorf("last call = %s, want to stop at the failure", last)
	}
	_, stderr, _ := runCLI("player", "set", "--shuffle", "on", "--volume", "10")
	if !strings.Contains(stderr, "applied: volume\n") {
		t.Errorf("stderr = %q", stderr)
	}
}

func TestPartialNonIdempotentFailureIsNotRetryable(t *testing.T) {
	err := &spotify.PartialError{Applied: []string{trackURI}, Total: 2, Err: &spotify.APIError{StatusCode: http.StatusTooManyRequests}}
	if f := describeFailure(err, true, effectNonIdempotent); f.Retryable || !slices.Equal(f.Applied, []string{trackURI}) {
		t.Errorf("failure = %+v", f)
	}
	if f := describeFailure(err, true, effectIdempotent); !f.Retryable {
		t.Errorf("failure = %+v", f)
	}
}

func TestNoActiveDeviceListsChoices(t *testing.T) {
	tests := []struct{ devices, want string }{
		{`{"devices":[` + deviceJSON + `]}`, deviceID + " (Kitchen)"},
		{`{"devices":[]}`, "no Spotify device is online"},
	}
	for _, tt := range tests {
		fake := newFakeSpotify(t, map[string]response{
			"GET /me/player":         {status: http.StatusNoContent},
			"GET /me/player/devices": {body: tt.devices},
			"PUT /me/player/play":    apiError(404, "No active device found"),
			"POST /me/player/queue":  apiError(404, "No active device found"),
			"PUT /me/player/pause":   apiError(404, "No active device found"),
			"PUT /me/player/volume":  apiError(404, "No active device found"),
			"PUT /me/player/seek":    apiError(404, "No active device found"),
			"POST /me/player/next":   apiError(404, "No active device found"),
		})
		for _, args := range []string{"player play " + trackURI, "player resume", "player pause", "player next", "player seek 1s", "player set --volume 1", "queue add " + trackURI} {
			f, _ := runError(t, strings.Fields(args)...)
			if f.Code != codeNoActiveDevice || !strings.Contains(f.Message, tt.want) {
				t.Errorf("%s: failure = %+v", args, f)
			}
		}
		for _, c := range fake.mutations() {
			if c.Query["device_id"] != "" {
				t.Errorf("%v targeted a device nobody asked for", c)
			}
		}
	}
}

func TestNoActiveDeviceSurvivesFailedLookup(t *testing.T) {
	newFakeSpotify(t, map[string]response{
		"GET /me/player/devices": apiError(500, "down"),
		"POST /me/player/next":   apiError(404, "No active device found"),
	})
	if f, _ := runError(t, "player", "next"); f.Code != codeNoActiveDevice {
		t.Errorf("failure = %+v", f)
	}
}

func TestQueueFailureIdentifiesAttemptWithUnknownOutcome(t *testing.T) {
	for _, failAt := range []int{1, 2} {
		newFakeSpotify(t, nil)
		calls := 0
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calls++
			if calls == failAt {
				w.WriteHeader(http.StatusServiceUnavailable)
			}
		}))
		t.Cleanup(srv.Close)
		t.Setenv("SPOTI_API_BASE_URL", srv.URL)
		input := []string{trackURI, trackURI, trackURI2}
		f, _ := runError(t, append([]string{"queue", "add"}, input...)...)
		if calls != failAt || !slices.Equal(f.Applied, input[:failAt-1]) || !slices.Equal(f.Unconfirmed, input[failAt-1:failAt]) || f.Retryable {
			t.Errorf("failure = %+v after %d calls", f, calls)
		}
	}
}
