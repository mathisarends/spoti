package cmd

import (
	"context"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/mathisarends/spoti/internal/spotify"
	"github.com/spf13/cobra"
)

var (
	idPattern     = regexp.MustCompile(`^[0-9A-Za-z]{22}$`)
	catalogKinds  = []string{"track", "album", "artist", "playlist", "show", "episode"}
	playableKinds = []string{"track", "episode", "album", "artist", "playlist"}
	itemKinds     = []string{"track", "episode"}
	libraryKinds  = []string{"track", "album", "show", "episode"}
)

type ref struct {
	Kind string
	ID   string
}

func (r ref) URI() string { return spotifyURI(r.Kind, r.ID) }

func spotifyURI(kind, id string) string { return "spotify:" + kind + ":" + id }

func parseRef(value string, allowed ...string) (ref, error) {
	var parts []string
	if rest, ok := strings.CutPrefix(value, "spotify:"); ok {
		parts = strings.Split(rest, ":")
	} else if parsed, err := url.Parse(value); err == nil && parsed.Scheme == "https" && parsed.Host == "open.spotify.com" {
		parts = strings.Split(strings.Trim(parsed.Path, "/"), "/")
		if strings.HasPrefix(parts[0], "intl-") {
			parts = parts[1:]
		}
	} else {
		return ref{}, usageErrorf("%q is not a Spotify URI or open.spotify.com URL (find one with `spoti catalog search`)", value)
	}
	if len(parts) != 2 || !slices.Contains(catalogKinds, parts[0]) || !idPattern.MatchString(parts[1]) {
		return ref{}, usageErrorf("invalid Spotify reference %q", value)
	}
	if !slices.Contains(allowed, parts[0]) {
		return ref{}, usageErrorf("%q is a %s reference (want %s)", value, parts[0], strings.Join(allowed, "|"))
	}
	return ref{Kind: parts[0], ID: parts[1]}, nil
}

func parseRefs(values []string, allowed ...string) ([]ref, error) {
	refs := make([]ref, len(values))
	for i, value := range values {
		var err error
		if refs[i], err = parseRef(value, allowed...); err != nil {
			return nil, err
		}
	}
	return refs, nil
}

func uris(refs []ref) []string {
	out := make([]string, len(refs))
	for i, r := range refs {
		out[i] = r.URI()
	}
	return out
}

func currentFlag(cmd *cobra.Command) {
	cmd.Flags().Bool("current", false, "use the currently playing item instead of references")
}

func useCurrent(cmd *cobra.Command) bool {
	current, _ := cmd.Flags().GetBool("current")
	return current
}

// refsOrCurrent requires either references after the leading arguments or
// --current, never both and never neither.
func refsOrCurrent(leading int) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		switch {
		case len(args) < leading:
			return usageErrorf("missing argument (usage: %s)", cmd.UseLine())
		case useCurrent(cmd) && len(args) > leading:
			return usageErrorf("--current cannot be combined with references")
		case !useCurrent(cmd) && len(args) == leading:
			return usageErrorf("pass at least one reference, or --current")
		}
		return nil
	}
}

// selectItems resolves the references, or the current item with --current.
func selectItems(ctx context.Context, cmd *cobra.Command, client *spotify.Client, refs []ref, allowed ...string) ([]string, error) {
	if !useCurrent(cmd) {
		return uris(refs), nil
	}
	state, err := client.PlaybackState(ctx)
	if err != nil {
		return nil, err
	}
	current := currentItem(state)
	if current == nil {
		return nil, failf(codeNothingPlaying, "nothing is playing right now")
	}
	uri := current.base().URI
	r, err := parseRef(uri, allowed...)
	if err != nil {
		return nil, failf(codeUnsupportedItem, "the current item %s cannot be used here (want %s)", uri, strings.Join(allowed, "|"))
	}
	return []string{r.URI()}, nil
}
