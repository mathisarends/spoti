package cmd

import (
	"errors"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

type contractCase struct {
	args   []string
	fields []string
	kind   resultKind
}

type resultKind int

const (
	kindObject resultKind = iota
	kindList
	kindItem
)

// contract lists every command once with the exact data fields it returns.
var contract = map[string]contractCase{
	"player status":    {nil, []string{"is_playing", "item", "progress_ms", "context_uri", "shuffle", "repeat", "device"}, kindObject},
	"player play":      {[]string{trackURI}, []string{"uris", "device_id"}, kindObject},
	"player resume":    {nil, []string{"already", "device_id"}, kindObject},
	"player pause":     {nil, []string{"already", "device_id"}, kindObject},
	"player next":      {nil, []string{"device_id"}, kindObject},
	"player prev":      {nil, []string{"device_id"}, kindObject},
	"player seek":      {[]string{"90s"}, []string{"position_ms", "device_id"}, kindObject},
	"player set":       {[]string{"--volume", "40"}, []string{"volume", "shuffle", "repeat", "device_id"}, kindObject},
	"queue list":       {nil, nil, kindList},
	"queue add":        {[]string{trackURI}, []string{"uris", "device_id"}, kindObject},
	"catalog search":   {[]string{"queen", "--type", "track"}, nil, kindList},
	"catalog get":      {[]string{trackURI}, nil, kindItem},
	"catalog items":    {[]string{albumURI}, nil, kindList},
	"library list":     {[]string{"--type", "track"}, nil, kindList},
	"library add":      {[]string{trackURI}, []string{"uris"}, kindObject},
	"library remove":   {[]string{trackURI}, []string{"uris"}, kindObject},
	"library contains": {[]string{trackURI}, nil, kindList},
	"playlist list":    {nil, nil, kindList},
	"playlist create":  {[]string{"Road Trip"}, []string{"playlist_uri", "uris"}, kindObject},
	"playlist update":  {[]string{playlistURI, "--name", "New"}, []string{"playlist_uri", "uris"}, kindObject},
	"playlist add":     {[]string{playlistURI, trackURI}, []string{"playlist_uri", "uris"}, kindObject},
	"playlist remove":  {[]string{playlistURI, trackURI}, []string{"playlist_uri", "uris", "removed"}, kindObject},
	"playlist replace": {[]string{playlistURI, trackURI, "--yes"}, []string{"playlist_uri", "uris"}, kindObject},
	"playlist delete":  {[]string{playlistURI, "--yes"}, []string{"playlist_uri", "uris"}, kindObject},
	"device list":      {nil, nil, kindList},
	"device transfer":  {[]string{deviceID}, []string{"device_id"}, kindObject},
	"user top":         {[]string{"--type", "track"}, nil, kindList},
	"user history":     {nil, nil, kindList},
	"auth setup":       {[]string{"--client-id", "id"}, []string{"client_id", "redirect_uri"}, kindObject},
	"auth login":       {nil, []string{"user", "scopes"}, kindObject},
	"auth status":      {nil, []string{"user", "scopes"}, kindObject},
	"auth logout":      {nil, []string{"user", "scopes"}, kindObject},
}

// authCommands work without an authenticated API call.
var localCommands = []string{"auth setup", "auth login", "auth logout"}

func contractRoutes() map[string]response {
	page := func(items string) response {
		return response{body: `{"items":[` + items + `],"total":1,"next":null}`}
	}
	return map[string]response{
		"GET /me":                                   {body: `{"id":"me","display_name":"Me"}`},
		"GET /me/player":                            {body: playingJSON},
		"GET /me/player/queue":                      {body: `{"queue":[` + trackJSON + `]}`},
		"GET /me/player/devices":                    {body: `{"devices":[` + deviceJSON + `]}`},
		"GET /me/player/recently-played":            {body: `{"items":[{"track":` + trackJSON + `,"played_at":"2026-01-01"}]}`},
		"GET /search":                               {body: `{"tracks":{"items":[` + trackJSON + `],"total":1}}`},
		"GET /tracks/4u7EnebtmKWzUH433cf5Qv":        {body: trackJSON},
		"GET /albums/4LH4d3cOWNNsVw41Gqt2kv/tracks": page(trackJSON),
		"GET /me/tracks":                            page(`{"added_at":"2026-01-01","track":` + trackJSON + `}`),
		"GET /me/library/contains":                  {body: `[true]`},
		"GET /me/playlists":                         page(playlistJSON),
		"POST /me/playlists":                        {body: playlistJSON},
		"GET /playlists/" + playlistID + "/items":   page(`{"added_at":"2026-01-01","item":` + trackJSON + `}`),
		"GET /me/top/tracks":                        page(trackJSON),
	}
}

func leaves(cmd *cobra.Command) []*cobra.Command {
	if !cmd.HasSubCommands() {
		return []*cobra.Command{cmd}
	}
	var out []*cobra.Command
	for _, sub := range cmd.Commands() {
		if !sub.Hidden {
			out = append(out, leaves(sub)...)
		}
	}
	return out
}

func commandName(cmd *cobra.Command) string {
	return strings.TrimPrefix(cmd.CommandPath(), "spoti ")
}

func testRoot() *cobra.Command {
	started := false
	return newRootCmd(&started)
}

func TestContractCoversEveryCommand(t *testing.T) {
	var names []string
	for _, cmd := range leaves(testRoot()) {
		name := commandName(cmd)
		names = append(names, name)
		if _, ok := contract[name]; !ok {
			t.Errorf("%q has no contract entry", name)
		}
	}
	if len(names) != len(contract) {
		t.Errorf("%d commands but %d contract entries", len(names), len(contract))
	}
}

func TestEveryCommandFollowsTheConventions(t *testing.T) {
	for _, cmd := range leaves(testRoot()) {
		name := commandName(cmd)
		if strings.Count(name, " ") != 1 {
			t.Errorf("%q is not <namespace> <verb>", name)
		}
		if len(cmd.Aliases) > 0 || len(cmd.Parent().Aliases) > 0 {
			t.Errorf("%q has aliases", name)
		}
		if cmd.Short == "" || cmd.Example == "" || cmd.Args == nil {
			t.Errorf("%q lacks a summary, an example, or an argument rule", name)
		}
		if !slices.Contains([]string{effectRead, effectIdempotent, effectNonIdempotent}, cmd.Annotations[effectAnnotation]) {
			t.Errorf("%q has no effect", name)
		}
		if !strings.Contains(cmd.Example, "spoti "+name) {
			t.Errorf("%q has an example for another command", name)
		}
	}
}

func TestEveryCommandReturnsItsContract(t *testing.T) {
	for name, tt := range contract {
		if name == "auth login" {
			continue
		}
		t.Run(name, func(t *testing.T) {
			newFakeSpotify(t, contractRoutes())
			data := runData(t, append(strings.Fields(name), tt.args...)...)

			want := tt.fields
			switch tt.kind {
			case kindList:
				want = []string{"items", "next", "total"}
				if items, _ := data["items"].([]any); len(items) != 1 {
					t.Errorf("items = %v, want one", data["items"])
				}
			case kindItem:
				want = []string{"type", "uri", "name", "artists", "album", "duration_ms", "explicit"}
			}
			got := make([]string, 0, len(data))
			for key := range data {
				got = append(got, key)
			}
			slices.Sort(got)
			want = slices.Sorted(slices.Values(want))
			if !slices.Equal(got, want) {
				t.Errorf("fields = %v, want %v", got, want)
			}
		})
	}
}

func TestEveryCommandFailsTheSameWay(t *testing.T) {
	for name, tt := range contract {
		if slices.Contains(localCommands, name) {
			continue
		}
		args := append(strings.Fields(name), tt.args...)
		t.Run(name, func(t *testing.T) {
			newFakeSpotify(t, nil)
			withClientError(t, errors.New("boom"))
			if f, code := runError(t, args...); f.Code != codeInternal || code != exitFailure || f.Message != "boom" {
				t.Errorf("failure = %+v, code = %d", f, code)
			}
			if f, code := runError(t, append(slices.Clone(args), "--bogus")...); f.Code != codeUsage || code != exitUsage {
				t.Errorf("bad flag: failure = %+v, code = %d", f, code)
			}
			// Flags after the failing one are never parsed, so --json must still count.
			if f, _ := runError(t, append(strings.Fields(name), "--bogus")...); f.Code != codeUsage {
				t.Errorf("early bad flag: failure = %+v", f)
			}
		})
	}
}

func TestReadsNeverMutate(t *testing.T) {
	for _, cmd := range leaves(testRoot()) {
		if cmd.Annotations[effectAnnotation] != effectRead {
			continue
		}
		name := commandName(cmd)
		t.Run(name, func(t *testing.T) {
			fake := newFakeSpotify(t, contractRoutes())
			runData(t, append(strings.Fields(name), contract[name].args...)...)
			if calls := fake.mutations(); len(calls) > 0 {
				t.Errorf("mutations = %v", calls)
			}
		})
	}
}

func TestTextModeWritesConfirmationsUnlessQuiet(t *testing.T) {
	for name, tt := range contract {
		if name == "auth login" {
			continue
		}
		args := append(strings.Fields(name), tt.args...)
		t.Run(name, func(t *testing.T) {
			newFakeSpotify(t, contractRoutes())
			if stdout, stderr, code := runCLI(args...); code != 0 || strings.TrimSpace(stdout) == "" || stderr != "" {
				t.Errorf("text: code = %d, stdout = %q, stderr = %q", code, stdout, stderr)
			}
			newFakeSpotify(t, contractRoutes())
			cmd, _, _ := testRoot().Find(strings.Fields(name))
			stdout, _, _ := runCLI(append(args, "--quiet")...)
			if isRead := cmd.Annotations[effectAnnotation] == effectRead; isRead != (stdout != "") {
				t.Errorf("quiet stdout = %q", stdout)
			}
		})
	}
}

func TestGroupsRequireAKnownCommand(t *testing.T) {
	for _, args := range [][]string{{}, {"queue"}, {"plya"}, {"queue", "lst"}, {"help"}, {"play"}, {"library", "save"}} {
		f, code := runError(t, args...)
		if f.Code != codeUsage || code != exitUsage || !strings.Contains(f.Message, "want ") {
			t.Errorf("%v: failure = %+v, code = %d", args, f, code)
		}
	}
	_, stderr, _ := runCLI("queue", "lst")
	if !strings.Contains(stderr, "want list|add") || !strings.Contains(stderr, "Run 'spoti queue --help'") {
		t.Errorf("stderr = %q", stderr)
	}
}

func TestHelpAndVersionHonorJSON(t *testing.T) {
	if got := runData(t, "--version")["version"]; got != version {
		t.Errorf("version = %v", got)
	}
	root := runData(t, "--help")
	if groups, _ := root["commands"].([]any); len(groups) != 8 {
		t.Errorf("groups = %v", root["commands"])
	}
	search := runData(t, "catalog", "search", "--help")
	if search["effect"] != effectRead {
		t.Errorf("effect = %v", search["effect"])
	}
	flag := helpFlag(t, search, "type")
	if flag["name"] != "type" || flag["required"] != true || flag["type"] != "track|album|artist|playlist|show|episode" {
		t.Errorf("type flag = %v", flag)
	}
	if stdout, _, code := runCLI("queue", "--help"); code != 0 || !strings.Contains(stdout, "Usage:") {
		t.Errorf("text help = %q", stdout)
	}
	if stdout, _, _ := runCLI("--version"); stdout != "spoti version "+version+"\n" {
		t.Errorf("text version = %q", stdout)
	}
}

func TestUnknownResponseBodyIsAnAPIError(t *testing.T) {
	newFakeSpotify(t, map[string]response{"GET /me/player": {http.StatusOK, "<html>"}})
	if f, _ := runError(t, "player", "status"); f.Code != codeAPIError {
		t.Errorf("failure = %+v", f)
	}
}

func helpFlag(t *testing.T, data map[string]any, name string) map[string]any {
	t.Helper()
	for _, entry := range data["flags"].([]any) {
		flag := entry.(map[string]any)
		if flag["name"] == name {
			return flag
		}
	}
	t.Fatalf("%s help lacks --%s", data["command"], name)
	return nil
}

func TestHelpIncludesGlobalFlagsAndCurrentEffect(t *testing.T) {
	for _, path := range []string{"library add", "library remove", "playlist remove", "library contains"} {
		args := strings.Fields(path)
		want := effectNonIdempotent
		if path == "library contains" {
			want = effectRead
		}
		data := runData(t, append(args, "--current", "--help")...)
		if data["effect"] != want {
			t.Errorf("%s --current effect = %v", path, data["effect"])
		}
		data = runData(t, append(args, "--help")...)
		helpFlag(t, data, "json")
		helpFlag(t, data, "quiet")
		if want == effectNonIdempotent && (data["effect"] != effectIdempotent || helpFlag(t, data, "current")["effect_when_true"] != want) {
			t.Errorf("%s default schema = %v", path, data)
		}
	}
}
