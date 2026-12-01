package cmd

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/mathisarends/spoti/internal/config"
	"github.com/mathisarends/spoti/internal/spotify"
	"github.com/spf13/cobra"
)

const loginTimeout = 3 * time.Minute

// openBrowser is a var so tests can stub it out.
var openBrowser = spotify.OpenBrowser

func newAuthCmd() *cobra.Command {
	return group("auth", "Set up and manage the Spotify login", authSetupCmd(), authLoginCmd(), authStatusCmd(), authLogoutCmd())
}

type setupResult struct {
	ClientID    string `json:"client_id"`
	RedirectURI string `json:"redirect_uri"`
}

func authSetupCmd() *cobra.Command {
	cmd := leaf(effectIdempotent, &cobra.Command{
		Use:   "setup --client-id <id>",
		Short: "Register your Spotify app's client ID and redirect URI",
		Long: `Register your Spotify app's client ID and redirect URI.

Create an app at https://developer.spotify.com/dashboard, add the redirect URI
in its settings, then pass its client ID. Environment overrides apply at runtime. Only values
passed as flags are updated in the config file.`,
		Example: "  spoti auth setup --client-id 0123456789abcdef0123456789abcdef",
		Args:    cobra.NoArgs,
	})
	clientID := textFlag(cmd, "client-id", "Spotify app client ID")
	clientSecret := textFlag(cmd, "client-secret", "Spotify app client secret (optional, PKCE works without it)")
	redirectURI := textFlag(cmd, "redirect-uri", "OAuth redirect URI (initially http://127.0.0.1:8888/callback)")
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		app, err := config.LoadStoredApp()
		if err != nil {
			return err
		}
		if clientID.value != nil {
			app.ClientID = *clientID.value
		}
		if clientSecret.value != nil {
			app.ClientSecret = *clientSecret.value
		}
		if redirectURI.value != nil {
			app.RedirectURI = *redirectURI.value
		}
		if _, err := spotify.ParseRedirectURI(app.RedirectURI); err != nil {
			return usageErrorf("invalid --redirect-uri: %v", err)
		}
		effective := app.WithEnvironment()
		if _, err := spotify.ParseRedirectURI(effective.RedirectURI); err != nil {
			return usageErrorf("invalid SPOTI_REDIRECT_URI: %v", err)
		}
		if effective.ClientID == "" {
			return usageErrorf("--client-id is required (create an app at https://developer.spotify.com/dashboard)")
		}
		if err := config.SaveApp(app); err != nil {
			return err
		}
		return writeChange(cmd, setupResult{effective.ClientID, effective.RedirectURI},
			"Saved. Register this redirect URI in your Spotify app settings, then run `spoti auth login`:\n"+effective.RedirectURI)
	}
	return cmd
}

// session has a null user and no scopes when logged out.
type session struct {
	User   *userItem `json:"user"`
	Scopes []string  `json:"scopes"`
}

func authLoginCmd() *cobra.Command {
	return leaf(effectIdempotent, &cobra.Command{
		Use:   "login",
		Short: "Log in through the Spotify consent screen in your browser",
		Long: `Log in through the Spotify consent screen in your browser.

The consent URL is written to stderr first, as {"consent_url": ...} with
--json. The command then waits up to three minutes for the redirect.`,
		Example: "  spoti auth login",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			app, err := config.LoadApp()
			if err != nil {
				return err
			}
			ctx, cancel := context.WithTimeout(cmd.Context(), loginTimeout)
			defer cancel()

			_, err = spotify.NewAuthenticator(app).Login(ctx, func(url string) {
				if jsonEnabled(cmd) {
					_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "%s\n", mustJSON(map[string]string{"consent_url": url}))
				} else {
					_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "Open this URL to authorize spoti with Spotify:\n%s\n", url)
				}
				_ = openBrowser(url)
			})
			if err != nil {
				return loginError(err)
			}
			current, err := loadSession(cmd.Context(), spotify.NewClient(app))
			if err != nil {
				return err
			}
			return writeChange(cmd, current, current.text())
		},
	})
}

func loginError(err error) error {
	var netErr *spotify.NetworkError
	switch {
	case errors.As(err, &netErr):
		return err
	case errors.Is(err, context.DeadlineExceeded):
		return failf(codeLoginFailed, "no login within %s", loginTimeout)
	}
	return &codedError{codeLoginFailed, err.Error(), err}
}

func authStatusCmd() *cobra.Command {
	return leaf(effectRead, &cobra.Command{
		Use:     "status",
		Short:   "Show the logged-in user, or fail with not_logged_in",
		Example: "  spoti auth status --json",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := newClient()
			if err != nil {
				return err
			}
			current, err := loadSession(cmd.Context(), client)
			if err != nil {
				return err
			}
			return writeRead(cmd, current, current.text())
		},
	})
}

func loadSession(ctx context.Context, client *spotify.Client) (session, error) {
	me, err := client.Me(ctx)
	if err != nil {
		return session{}, err
	}
	tokens, err := config.LoadTokens()
	if err != nil {
		return session{}, err
	}
	return session{fromUser(me), append([]string{}, strings.Fields(tokens.Scope)...)}, nil
}

func (s session) text() string { return "Logged in as " + s.User.Name + " (" + s.User.URI + ")." }

func authLogoutCmd() *cobra.Command {
	return leaf(effectIdempotent, &cobra.Command{
		Use:     "logout",
		Short:   "Clear the cached login",
		Example: "  spoti auth logout",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := config.ClearTokens(); err != nil {
				return err
			}
			return writeChange(cmd, session{Scopes: []string{}}, "Logged out.")
		},
	})
}
