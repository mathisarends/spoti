package cmd

import (
	"fmt"
	"net/url"
	"strings"
)

type spotifyRef struct {
	Kind string
	ID   string
	URI  string
}

func parseSpotifyRef(value, defaultKind string, allowedKinds ...string) (spotifyRef, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return spotifyRef{}, fmt.Errorf("Spotify identifier must not be empty")
	}

	kind, id := defaultKind, value
	if strings.HasPrefix(value, "spotify:") {
		parts := strings.Split(value, ":")
		if len(parts) != 3 {
			return spotifyRef{}, fmt.Errorf("invalid Spotify URI %q", value)
		}
		kind, id = parts[1], parts[2]
	} else if parsed, err := url.Parse(value); err == nil && parsed.IsAbs() {
		if parsed.Scheme != "https" || (parsed.Hostname() != "open.spotify.com" && parsed.Hostname() != "www.open.spotify.com") {
			return spotifyRef{}, fmt.Errorf("unsupported Spotify URL %q", value)
		}
		parts := strings.Split(strings.Trim(parsed.Path, "/"), "/")
		if len(parts) == 3 && strings.HasPrefix(parts[0], "intl-") {
			parts = parts[1:]
		}
		if len(parts) != 2 {
			return spotifyRef{}, fmt.Errorf("invalid Spotify URL %q", value)
		}
		kind, id = parts[0], parts[1]
	}

	if kind == "" || id == "" || strings.ContainsAny(id, ":/ ") {
		return spotifyRef{}, fmt.Errorf("invalid Spotify identifier %q", value)
	}
	if !contains(allowedKinds, kind) {
		return spotifyRef{}, fmt.Errorf("Spotify identifier %q has type %q (want %s)", value, kind, strings.Join(allowedKinds, "|"))
	}
	return spotifyRef{Kind: kind, ID: id, URI: "spotify:" + kind + ":" + id}, nil
}

func spotifyID(value, kind string) (string, error) {
	ref, err := parseSpotifyRef(value, kind, kind)
	return ref.ID, err
}

func spotifyURI(value, defaultKind string, allowedKinds ...string) (string, error) {
	ref, err := parseSpotifyRef(value, defaultKind, allowedKinds...)
	return ref.URI, err
}

func spotifyURIs(values []string, defaultKind string, allowedKinds ...string) ([]string, error) {
	uris := make([]string, len(values))
	for i, value := range values {
		uri, err := spotifyURI(value, defaultKind, allowedKinds...)
		if err != nil {
			return nil, err
		}
		uris[i] = uri
	}
	return uris, nil
}

func outputURI(kind, id, uri string) string {
	if uri != "" {
		return uri
	}
	if id == "" {
		return "-"
	}
	return "spotify:" + kind + ":" + id
}

func contains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}
