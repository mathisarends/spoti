package cmd

import (
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

func decodeBody(t *testing.T, c call) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal([]byte(c.Body), &body); err != nil {
		t.Fatalf("%v body = %q: %v", c, c.Body, err)
	}
	return body
}

func onlyMutation(t *testing.T, fake *fakeSpotify) call {
	t.Helper()
	calls := fake.mutations()
	if len(calls) != 1 {
		t.Fatalf("mutations = %v, want one", calls)
	}
	return calls[0]
}

func TestInvalidInputNeverReachesSpotify(t *testing.T) {
	tests := []string{
		"player play",
		"player play brightside",
		"player play 4u7EnebtmKWzUH433cf5Qv",
		"player play " + trackURI + " brightside",
		"player play " + trackURI + " " + albumURI,
		"player play " + showURI,
		"player play spotify:track:brightside",
		"player play --device= " + trackURI,
		"player resume " + trackURI,
		"player seek 90",
		"player seek 0",
		"player seek +30s",
		"player seek 1:30",
		"player seek -- -10s",
		"player seek 99999h",
		"player set",
		"player set --volume 101",
		"player set --volume +10",
		"player set --volume -10",
		"player set --shuffle toggle",
		"player set --repeat all",
		"queue add",
		"queue add brightside",
		"queue add " + trackURI + " spotify:track:brightside",
		"queue add " + albumURI,
		"catalog search queen",
		"catalog search queen --type tracks",
		"catalog search queen --type track --limit 11",
		"catalog search bohemian rhapsody --type track",
		"catalog search --type track",
		"catalog get brightside",
		"catalog get http://open.spotify.com/track/4u7EnebtmKWzUH433cf5Qv",
		"catalog get https://example.com/track/4u7EnebtmKWzUH433cf5Qv",
		"catalog get spotify:user:me",
		"catalog items " + trackURI,
		"catalog items " + artistURI + " --limit 11",
		"catalog items " + albumURI + " --limit 0",
		"catalog items " + albumURI + " --cursor -1",
		"library list",
		"library list --type artist",
		"library add",
		"library add tracks " + trackURI,
		"library add " + artistURI,
		"library add " + trackURI + " --current",
		"library remove brightside",
		"library contains",
		"playlist create",
		"playlist create Road Trip",
		"playlist create --visibility secret x",
		"playlist update " + playlistURI,
		"playlist update " + playlistURI + " --name=",
		"playlist update Focus --name x",
		"playlist add Focus " + trackURI,
		"playlist add " + playlistURI,
		"playlist add --current",
		"playlist add " + playlistURI + " " + albumURI,
		"playlist add " + playlistURI + " " + trackURI + " --position -1",
		"playlist remove " + playlistURI,
		"playlist remove " + playlistURI + " brightside",
		"playlist replace " + playlistURI + " --yes",
		"playlist replace " + playlistURI + " brightside --yes",
		"playlist delete Focus --yes",
		"device transfer",
		"user top",
		"user top --type track --time-range 4w",
		"user history --limit 51",
		"user history --cursor later",
		"auth setup --client-id=",
	}
	for _, line := range tests {
		t.Run(line, func(t *testing.T) {
			fake := newFakeSpotify(t, nil)
			f, code := runError(t, insertJSON(strings.Fields(line))...)
			if f.Code != codeUsage || code != exitUsage || f.Retryable {
				t.Errorf("failure = %+v, code = %d", f, code)
			}
			if len(fake.calls) > 0 {
				t.Errorf("calls = %v", fake.calls)
			}
		})
	}
}

// insertJSON keeps --json a flag for command lines that contain "--".
func insertJSON(args []string) []string {
	return append([]string{args[0], "--json"}, args[1:]...)
}

func TestEmptyArgumentsAreRejected(t *testing.T) {
	for _, args := range [][]string{
		{"catalog", "search", "", "--type", "track"},
		{"playlist", "create", " "},
		{"device", "transfer", ""},
		{"auth", "setup"},
	} {
		newFakeSpotify(t, nil)
		t.Setenv("SPOTI_CLIENT_ID", "")
		if f, _ := runError(t, args...); f.Code != codeUsage {
			t.Errorf("%q: failure = %+v", args, f)
		}
	}
}

func TestDestructiveCommandsNeedConfirmation(t *testing.T) {
	for _, line := range []string{"playlist replace " + playlistURI + " " + trackURI, "playlist delete " + playlistURI} {
		fake := newFakeSpotify(t, nil)
		f, code := runError(t, strings.Fields(line)...)
		if f.Code != codeConfirmationRequired || code != exitUsage || len(fake.calls) > 0 {
			t.Errorf("%s: failure = %+v, code = %d, calls = %v", line, f, code, fake.calls)
		}
	}
}

func TestReferenceForms(t *testing.T) {
	for _, value := range []string{
		trackURI,
		"https://open.spotify.com/track/4u7EnebtmKWzUH433cf5Qv",
		"https://open.spotify.com/track/4u7EnebtmKWzUH433cf5Qv?si=abc",
		"https://open.spotify.com/intl-de/track/4u7EnebtmKWzUH433cf5Qv",
	} {
		r, err := parseRef(value, "track")
		if err != nil || r.URI() != trackURI {
			t.Errorf("parseRef(%q) = %v, %v", value, r, err)
		}
	}
}

func TestPlay(t *testing.T) {
	tests := []struct {
		args string
		want map[string]any
	}{
		{trackURI, map[string]any{"uris": []any{trackURI}}},
		{trackURI + " " + episodeURI, map[string]any{"uris": []any{trackURI, episodeURI}}},
		{albumURI, map[string]any{"context_uri": albumURI}},
		{artistURI, map[string]any{"context_uri": artistURI}},
		{playlistURI, map[string]any{"context_uri": playlistURI}},
	}
	for _, tt := range tests {
		fake := newFakeSpotify(t, nil)
		data := runData(t, append([]string{"player", "play", "--device", deviceID}, strings.Fields(tt.args)...)...)
		c := onlyMutation(t, fake)
		if c.String() != "PUT /me/player/play" || c.Query["device_id"] != deviceID || !reflect.DeepEqual(decodeBody(t, c), tt.want) {
			t.Errorf("%s: call = %+v", tt.args, c)
		}
		if data["device_id"] != deviceID || len(data["uris"].([]any)) != len(strings.Fields(tt.args)) {
			t.Errorf("%s: data = %v", tt.args, data)
		}
	}
}

func TestResumeAndPauseReachTheirState(t *testing.T) {
	paused := strings.Replace(playingJSON, `"is_playing":true`, `"is_playing":false`, 1)
	tests := []struct {
		args, state string
		wantCall    string
	}{
		{"player resume", playingJSON, ""},
		{"player resume", paused, "PUT /me/player/play"},
		{"player resume --device other", playingJSON, "PUT /me/player/play"},
		{"player resume --device " + deviceID, playingJSON, ""},
		{"player pause", paused, ""},
		{"player pause", playingJSON, "PUT /me/player/pause"},
		{"player pause --device other", paused, "PUT /me/player/pause"},
	}
	for _, tt := range tests {
		fake := newFakeSpotify(t, map[string]response{"GET /me/player": {body: tt.state}})
		data := runData(t, strings.Fields(tt.args)...)
		got := ""
		if calls := fake.mutations(); len(calls) > 0 {
			got = calls[0].String()
		}
		if got != tt.wantCall || data["already"] != (tt.wantCall == "") {
			t.Errorf("%s: call = %q, data = %v", tt.args, got, data)
		}
	}
}

func TestSkipSeekAndSet(t *testing.T) {
	tests := []struct {
		args, call string
		query      map[string]string
	}{
		{"player next", "POST /me/player/next", map[string]string{}},
		{"player prev --device " + deviceID, "POST /me/player/previous", map[string]string{"device_id": deviceID}},
		{"player seek 1m30s", "PUT /me/player/seek", map[string]string{"position_ms": "90000"}},
		{"player seek 0s", "PUT /me/player/seek", map[string]string{"position_ms": "0"}},
		{"player seek 1500ms", "PUT /me/player/seek", map[string]string{"position_ms": "1500"}},
		{"player set --volume 0", "PUT /me/player/volume", map[string]string{"volume_percent": "0"}},
		{"player set --shuffle off", "PUT /me/player/shuffle", map[string]string{"state": "false"}},
		{"player set --repeat context", "PUT /me/player/repeat", map[string]string{"state": "context"}},
	}
	for _, tt := range tests {
		fake := newFakeSpotify(t, nil)
		runData(t, strings.Fields(tt.args)...)
		if c := onlyMutation(t, fake); c.String() != tt.call || !reflect.DeepEqual(c.Query, tt.query) {
			t.Errorf("%s: call = %+v", tt.args, c)
		}
	}
}

func TestSetReportsOnlyWhatItSet(t *testing.T) {
	newFakeSpotify(t, nil)
	data := runData(t, "player", "set", "--shuffle", "on", "--volume", "40")
	want := map[string]any{"volume": 40.0, "shuffle": "on", "repeat": nil, "device_id": nil}
	if !reflect.DeepEqual(data, want) {
		t.Errorf("data = %v", data)
	}
}

func TestStatusDistinguishesIdleFromOff(t *testing.T) {
	newFakeSpotify(t, map[string]response{"GET /me/player": {status: http.StatusNoContent}})
	for key, value := range runData(t, "player", "status") {
		if key == "is_playing" && value != false || key != "is_playing" && value != nil {
			t.Errorf("%s = %v", key, value)
		}
	}
	if stdout, _, _ := runCLI("player", "status"); stdout != "No active player.\n" {
		t.Errorf("stdout = %q", stdout)
	}
}

func TestStatusShowsTheCanonicalItem(t *testing.T) {
	episode := strings.Replace(playingJSON, trackJSON, `{"id":"512ojhOuo1ktJprKbVcKyQ","name":"Pilot"}`, 1)
	episode = strings.Replace(episode, `"is_playing":true`, `"is_playing":false,"currently_playing_type":"episode"`, 1)
	newFakeSpotify(t, map[string]response{"GET /me/player": {body: episode}})
	data := runData(t, "player", "status")
	if it := data["item"].(map[string]any); it["type"] != "episode" || it["uri"] != episodeURI {
		t.Errorf("item = %v", it)
	}
	if data["shuffle"] != "off" || data["repeat"] != "off" || data["context_uri"] != albumURI || data["progress_ms"] != 500.0 {
		t.Errorf("data = %v", data)
	}

	ad := `{"is_playing":true,"item":null,"currently_playing_type":"ad","device":` + deviceJSON + `,"repeat_state":"off"}`
	newFakeSpotify(t, map[string]response{"GET /me/player": {body: ad}})
	if stdout, _, _ := runCLI("player", "status"); !strings.Contains(stdout, "Playing: unknown item") {
		t.Errorf("stdout = %q", stdout)
	}
}

func TestCurrentItemIsExplicit(t *testing.T) {
	for _, tt := range []struct{ args, call string }{
		{"library add --current", "PUT /me/library"},
		{"library remove --current", "DELETE /me/library"},
		{"playlist add --current " + playlistURI, "POST /playlists/" + playlistID + "/items"},
		{"playlist remove --current " + playlistURI, "DELETE /playlists/" + playlistID + "/items"},
	} {
		fake := newFakeSpotify(t, contractRoutes())
		data := runData(t, strings.Fields(tt.args)...)
		if c := onlyMutation(t, fake); c.String() != tt.call {
			t.Errorf("%s: call = %v", tt.args, c)
		}
		if got := data["uris"].([]any); len(got) != 1 || got[0] != trackURI {
			t.Errorf("%s: uris = %v", tt.args, got)
		}
	}
}

func TestCurrentItemFailures(t *testing.T) {
	local := strings.Replace(playingJSON, trackURI, "spotify:local:a:b:c:1", 1)
	tests := []struct {
		state response
		code  string
	}{
		{response{status: http.StatusNoContent}, codeNothingPlaying},
		{response{body: local}, codeUnsupportedItem},
		{apiError(500, "down"), codeAPIError},
	}
	for _, tt := range tests {
		fake := newFakeSpotify(t, map[string]response{"GET /me/player": tt.state})
		for _, args := range []string{"library remove --current", "playlist remove --current " + playlistURI} {
			if f, _ := runError(t, strings.Fields(args)...); f.Code != tt.code {
				t.Errorf("%s: failure = %+v, want %s", args, f, tt.code)
			}
		}
		if len(fake.mutations()) > 0 {
			t.Errorf("mutations = %v", fake.mutations())
		}
	}
}

func TestQueueAddStopsAtTheFirstFailure(t *testing.T) {
	fake := newFakeSpotify(t, nil)
	runData(t, "queue", "add", trackURI, episodeURI)
	calls := fake.mutations()
	if len(calls) != 2 || calls[0].Query["uri"] != trackURI || calls[1].Query["uri"] != episodeURI {
		t.Errorf("calls = %+v", calls)
	}

	fake = newFakeSpotify(t, map[string]response{"POST /me/player/queue": apiError(403, "Restriction violated")})
	if f, _ := runError(t, "queue", "add", trackURI, trackURI2); f.Code != codeRestricted || len(f.Applied) != 0 || len(fake.calls) != 1 {
		t.Errorf("failure = %+v, calls = %v", f, fake.calls)
	}
}

func TestSearchEveryKind(t *testing.T) {
	newFakeSpotify(t, map[string]response{"GET /search": {body: `{
		"tracks":{"items":[` + trackJSON + `],"total":1},
		"albums":{"items":[` + albumJSON + `],"total":1},
		"artists":{"items":[` + artistJSON + `],"total":1},
		"playlists":{"items":[null,{"id":""},` + playlistJSON + `],"total":3},
		"shows":{"items":[` + showJSON + `],"total":1},
		"episodes":{"items":[` + episodeJSON + `],"total":1}}`}})
	for kind, uri := range map[string]string{"track": trackURI, "album": albumURI, "artist": artistURI, "playlist": playlistURI, "show": showURI, "episode": episodeURI} {
		items := runData(t, "catalog", "search", "queen", "--type", kind)["items"].([]any)
		if len(items) != 1 {
			t.Fatalf("%s: items = %v", kind, items)
		}
		if it := items[0].(map[string]any); it["type"] != kind || it["uri"] != uri || it["name"] == "" {
			t.Errorf("%s: item = %v", kind, it)
		}
	}
}

func TestSearchWithoutResultsIsAnEmptyList(t *testing.T) {
	newFakeSpotify(t, map[string]response{"GET /search": {body: `{}`}})
	data := runData(t, "catalog", "search", "nothing", "--type", "track")
	if items, ok := data["items"].([]any); !ok || len(items) != 0 {
		t.Errorf("items = %v", data["items"])
	}
	if stdout, stderr, code := runCLI("catalog", "search", "nothing", "--type", "track"); stdout != "" || stderr != "No results.\n" || code != 0 {
		t.Errorf("stdout = %q, stderr = %q, code = %d", stdout, stderr, code)
	}
}

func TestGetEveryKind(t *testing.T) {
	newFakeSpotify(t, map[string]response{
		"GET /tracks/4u7EnebtmKWzUH433cf5Qv":   {body: trackJSON},
		"GET /albums/4LH4d3cOWNNsVw41Gqt2kv":   {body: albumJSON},
		"GET /artists/0OdUWJ0sBjDrqHygGUXeCF":  {body: artistJSON},
		"GET /playlists/" + playlistID:         {body: playlistJSON},
		"GET /shows/38bS44xjbVVZ3No3ByF1dJ":    {body: showJSON},
		"GET /episodes/512ojhOuo1ktJprKbVcKyQ": {body: episodeJSON},
	})
	for _, uri := range []string{trackURI, albumURI, artistURI, playlistURI, showURI, episodeURI} {
		if got := runData(t, "catalog", "get", uri)["uri"]; got != uri {
			t.Errorf("get %s = %v", uri, got)
		}
	}
	newFakeSpotify(t, map[string]response{"GET /tracks/4u7EnebtmKWzUH433cf5Qv": {body: `{}`}})
	if f, _ := runError(t, "catalog", "get", trackURI); f.Code != codeNotFound {
		t.Errorf("failure = %+v", f)
	}
}

func TestItemsOfEveryContainer(t *testing.T) {
	tests := []struct{ ref, path, body, limit, want string }{
		{albumURI, "/albums/4LH4d3cOWNNsVw41Gqt2kv/tracks", trackJSON, "20", trackURI},
		{artistURI, "/artists/0OdUWJ0sBjDrqHygGUXeCF/albums", albumJSON, "10", albumURI},
		{showURI, "/shows/38bS44xjbVVZ3No3ByF1dJ/episodes", episodeJSON, "20", episodeURI},
		{playlistURI, "/playlists/" + playlistID + "/items", `{"added_at":"2026","item":` + episodeJSON + `},{"item":null}`, "20", episodeURI},
	}
	for _, tt := range tests {
		fake := newFakeSpotify(t, map[string]response{"GET " + tt.path: {body: `{"items":[` + tt.body + `],"total":9,"next":"more"}`}})
		data := runData(t, "catalog", "items", tt.ref, "--cursor", "5")
		if q := fake.calls[0].Query; q["offset"] != "5" || q["limit"] != tt.limit {
			t.Errorf("%s: query = %v", tt.ref, q)
		}
		items := data["items"].([]any)
		if len(items) != 1 || items[0].(map[string]any)["uri"] != tt.want || data["total"] != 9.0 {
			t.Errorf("%s: data = %v", tt.ref, data)
		}
		if want := map[string]string{"20": "25", "10": "15"}[tt.limit]; data["next"] != want {
			t.Errorf("%s: next = %v, want %s", tt.ref, data["next"], want)
		}
	}
}

func TestPlaylistsOfOthersAreForbidden(t *testing.T) {
	newFakeSpotify(t, map[string]response{"GET /playlists/" + playlistID + "/items": apiError(403, "Forbidden")})
	if f, _ := runError(t, "catalog", "items", playlistURI); f.Code != codeForbidden {
		t.Errorf("failure = %+v", f)
	}
}

func TestPagingFollowsNext(t *testing.T) {
	for _, args := range []string{"library list --type track", "playlist list", "user top --type track", "user top --type artist"} {
		path := map[string]string{"library list --type track": "/me/tracks", "playlist list": "/me/playlists", "user top --type track": "/me/top/tracks", "user top --type artist": "/me/top/artists"}[args]
		fake := newFakeSpotify(t, map[string]response{"GET " + path: {body: `{"items":[],"total":30,"next":"https://api.spotify.com/x"}`}})
		if next := runData(t, append(strings.Fields(args), "--limit", "10", "--cursor", "10")...)["next"]; next != "20" {
			t.Errorf("%s: next = %v", args, next)
		}
		if q := fake.calls[0].Query; q["limit"] != "10" || q["offset"] != "10" {
			t.Errorf("%s: query = %v", args, q)
		}
	}
	if _, stderr, _ := runCLI("user", "top", "--type", "artist", "--limit", "10"); !strings.Contains(stderr, "More results: --cursor 10") {
		t.Errorf("stderr = %q", stderr)
	}
}

func TestHistoryPagesByCursor(t *testing.T) {
	fake := newFakeSpotify(t, map[string]response{"GET /me/player/recently-played": {body: `{"items":[{"track":` + trackJSON + `,"played_at":"2026-01-01"}],"next":"more","cursors":{"before":"1700"}}`}})
	data := runData(t, "user", "history", "--cursor", "1800")
	if fake.calls[0].Query["before"] != "1800" || data["next"] != "1700" || data["total"] != nil {
		t.Errorf("query = %v, data = %v", fake.calls[0].Query, data)
	}
	if it := data["items"].([]any)[0].(map[string]any); it["played_at"] != "2026-01-01" {
		t.Errorf("item = %v", it)
	}
}

func TestTopTimeRange(t *testing.T) {
	fake := newFakeSpotify(t, map[string]response{"GET /me/top/artists": {body: `{"items":[` + artistJSON + `]}`}})
	runData(t, "user", "top", "--type", "artist", "--time-range", "long")
	if got := fake.calls[0].Query["time_range"]; got != "long_term" {
		t.Errorf("time_range = %q", got)
	}
}

func TestLibraryListEveryKind(t *testing.T) {
	newFakeSpotify(t, map[string]response{
		"GET /me/tracks":   {body: `{"items":[{"added_at":"2026","track":` + trackJSON + `}]}`},
		"GET /me/albums":   {body: `{"items":[{"added_at":"2026","album":` + albumJSON + `}]}`},
		"GET /me/shows":    {body: `{"items":[{"added_at":"2026","show":` + showJSON + `}]}`},
		"GET /me/episodes": {body: `{"items":[{"added_at":"2026","episode":` + episodeJSON + `},{}]}`},
	})
	for _, kind := range libraryKinds {
		items := runData(t, "library", "list", "--type", kind)["items"].([]any)
		if it := items[0].(map[string]any); len(items) != 1 || it["type"] != kind || it["added_at"] != "2026" {
			t.Errorf("%s: items = %v", kind, items)
		}
	}
}

func TestLibraryMixesKinds(t *testing.T) {
	want := strings.Join([]string{trackURI, albumURI, showURI, episodeURI}, ",")
	for verb, method := range map[string]string{"add": "PUT", "remove": "DELETE"} {
		fake := newFakeSpotify(t, nil)
		runData(t, append([]string{"library", verb}, strings.Split(want, ",")...)...)
		if c := onlyMutation(t, fake); c.Method != method || c.Path != "/me/library" || c.Query["uris"] != want {
			t.Errorf("%s: call = %+v", verb, c)
		}
	}
}

func TestLibraryContains(t *testing.T) {
	newFakeSpotify(t, map[string]response{"GET /me/library/contains": {body: `[true,false]`}})
	items := runData(t, "library", "contains", trackURI, albumURI)["items"].([]any)
	want := []any{map[string]any{"uri": trackURI, "saved": true}, map[string]any{"uri": albumURI, "saved": false}}
	if !reflect.DeepEqual(items, want) {
		t.Errorf("items = %v", items)
	}
	if stdout, _, _ := runCLI("library", "contains", trackURI, albumURI); stdout != trackURI+"  saved\n"+albumURI+"  not saved\n" {
		t.Errorf("stdout = %q", stdout)
	}
	if f, _ := runError(t, "library", "contains", trackURI); f.Code != codeAPIError {
		t.Errorf("mismatched answer: failure = %+v", f)
	}
}

func TestPlaylistCreateAndUpdate(t *testing.T) {
	fake := newFakeSpotify(t, map[string]response{"POST /me/playlists": {body: playlistJSON}})
	if got := runData(t, "playlist", "create", "Road Trip", "--description", "d", "--visibility", "public")["playlist_uri"]; got != playlistURI {
		t.Errorf("playlist_uri = %v", got)
	}
	want := map[string]any{"name": "Road Trip", "description": "d", "public": true}
	if body := decodeBody(t, onlyMutation(t, fake)); !reflect.DeepEqual(body, want) {
		t.Errorf("create body = %v", body)
	}

	for args, want := range map[string]map[string]any{
		"--description=":                      {"description": ""},
		"--name New":                          {"name": "New"},
		"--visibility private":                {"public": false},
		"--description d --visibility public": {"description": "d", "public": true},
	} {
		fake := newFakeSpotify(t, nil)
		runData(t, append([]string{"playlist", "update", playlistURI}, strings.Fields(args)...)...)
		if body := decodeBody(t, onlyMutation(t, fake)); !reflect.DeepEqual(body, want) {
			t.Errorf("%s: body = %v", args, body)
		}
	}
}

func TestPlaylistAddPosition(t *testing.T) {
	for _, tt := range []struct {
		args string
		want any
	}{{"", nil}, {"--position 0", 0.0}, {"--position 3", 3.0}} {
		fake := newFakeSpotify(t, nil)
		runData(t, append([]string{"playlist", "add", playlistURI, trackURI}, strings.Fields(tt.args)...)...)
		if body := decodeBody(t, onlyMutation(t, fake)); body["position"] != tt.want {
			t.Errorf("%q: body = %v", tt.args, body)
		}
	}
}

func TestPlaylistRemoveCountsOccurrences(t *testing.T) {
	entry := `{"item":` + trackJSON + `}`
	path := "/playlists/" + playlistID + "/items"
	fake := newFakeSpotify(t, map[string]response{"GET " + path: {body: `{"items":[` + entry + `,{"item":null},` + entry + `],"total":3}`}})
	if data := runData(t, "playlist", "remove", playlistURI, trackURI); data["removed"] != 2.0 {
		t.Errorf("data = %v", data)
	}
	if c := onlyMutation(t, fake); c.Method != "DELETE" || !strings.Contains(c.Body, trackURI) {
		t.Errorf("call = %+v", c)
	}

	fake = newFakeSpotify(t, map[string]response{"GET " + path: {body: `{"items":[],"total":0}`}})
	if data := runData(t, "playlist", "remove", playlistURI, trackURI); data["removed"] != 0.0 || len(fake.mutations()) > 0 {
		t.Errorf("data = %v, mutations = %v", data, fake.mutations())
	}
}

func TestPlaylistReplaceAndDelete(t *testing.T) {
	fake := newFakeSpotify(t, nil)
	runData(t, "playlist", "replace", playlistURI, trackURI, episodeURI, "--yes")
	if c := onlyMutation(t, fake); c.Method != "PUT" || !reflect.DeepEqual(decodeBody(t, c), map[string]any{"uris": []any{trackURI, episodeURI}}) {
		t.Errorf("call = %+v", c)
	}
	fake = newFakeSpotify(t, nil)
	stdout, stderr, code := runCLI("playlist", "delete", playlistURI, "--yes")
	if code != 0 || stderr != "" || stdout != "Removed "+playlistURI+" from your library.\n" {
		t.Errorf("delete confirmation: stdout = %q, stderr = %q, code = %d", stdout, stderr, code)
	}
	if c := onlyMutation(t, fake); c.Method != "DELETE" || c.Path != "/me/library" || c.Query["uris"] != playlistURI {
		t.Errorf("call = %+v", c)
	}
}

func TestDeviceTransfer(t *testing.T) {
	for args, play := range map[string]bool{"": true, "--no-play": false} {
		fake := newFakeSpotify(t, nil)
		runData(t, append([]string{"device", "transfer", deviceID}, strings.Fields(args)...)...)
		want := map[string]any{"device_ids": []any{deviceID}, "play": play}
		if body := decodeBody(t, onlyMutation(t, fake)); !reflect.DeepEqual(body, want) {
			t.Errorf("%q: body = %v", args, body)
		}
	}
}

func TestDeviceWithoutVolumeControl(t *testing.T) {
	newFakeSpotify(t, map[string]response{"GET /me/player/devices": {body: `{"devices":[{"id":"x","name":"TV","volume_percent":null}]}`}})
	device := runData(t, "device", "list")["items"].([]any)[0].(map[string]any)
	if device["volume_percent"] != nil {
		t.Errorf("volume = %v, want null", device["volume_percent"])
	}
}

func TestUnidentifiedCreditsHaveNoReference(t *testing.T) {
	newFakeSpotify(t, map[string]response{
		"GET /me/player": {body: `{"item":{"uri":"spotify:local:a:b:c:1","type":"track","name":"c","artists":[{"name":"a"}],"album":{"name":"b"}}}`},
	})
	item := runData(t, "player", "status")["item"].(map[string]any)
	want := []any{map[string]any{"uri": nil, "name": "a"}}
	if !reflect.DeepEqual(item["artists"], want) || item["album"] != nil {
		t.Errorf("item = %v", item)
	}
}
