package cmd

import (
	"context"
	"errors"
	"net/http"
	"os"
	"time"

	"github.com/mathisarends/spoti/internal/config"
	"github.com/mathisarends/spoti/internal/spotify"
	"github.com/spf13/cobra"
)

var authCmd = groupCommand("auth", "Set up and manage the Spotify login")

var authSetupCmd = &cobra.Command{
	Use:   "setup --client-id <id>",
	Short: "Register your Spotify app's client ID and redirect URI",
	Long: `Register your Spotify app's client ID and redirect URI.

Create an app at https://developer.spotify.com/dashboard, add the redirect URI
(default http://127.0.0.1:8888/callback) in its settings, then pass its client ID.`,
	Example: `  spoti auth setup --client-id 0123456789abcdef0123456789abcdef
  spoti auth login`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		app, _ := config.LoadApp()

		if v, _ := cmd.Flags().GetString("client-id"); v != "" {
			app.ClientID = v
		}
		if v, _ := cmd.Flags().GetString("client-secret"); v != "" {
			app.ClientSecret = v
		}
		if v, _ := cmd.Flags().GetString("redirect-uri"); v != "" {
			app.RedirectURI = v
		}

		if app.ClientID == "" {
			return usageErrorf("--client-id is required (create an app at https://developer.spotify.com/dashboard)")
		}
		if err := config.SaveApp(app); err != nil {
			return err
		}
		return writeResult(cmd, "Saved app credentials. Register this redirect URI in your Spotify app settings, then run `spoti auth login`:\n"+app.RedirectURI,
			map[string]any{"client_id": app.ClientID, "redirect_uri": app.RedirectURI})
	},
}

var authLoginCmd = &cobra.Command{
	Use:   "login",
	Short: "Log in through the Spotify consent screen in your browser",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		app, err := config.LoadApp()
		if err != nil {
			return err
		}
		ctx, cancel := context.WithTimeout(cmd.Context(), 3*time.Minute)
		defer cancel()

		auth := spotify.NewAuthenticator(app)
		if _, err := auth.Login(ctx); err != nil {
			return err
		}
		return writeResult(cmd, "Logged in.", nil)
	},
}

var authStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show whether spoti is logged in (exit status 3 if not)",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		notLoggedIn := &statusError{code: exitAuth, msg: "not logged in"}
		tokens, err := config.LoadTokens()
		if err != nil {
			if !errors.Is(err, os.ErrNotExist) {
				return err
			}
			if written, err := writeJSON(cmd, map[string]any{"logged_in": false, "session_valid": false}); err != nil || written {
				return firstError(err, notLoggedIn)
			}
			printf(cmd, "Not logged in. Run `spoti auth login`.\n")
			return notLoggedIn
		}
		client, err := newClient()
		if err != nil {
			return err
		}
		me, err := client.Me(cmd.Context())
		if err != nil {
			var apiErr *spotify.APIError
			if !errors.Is(err, spotify.ErrInvalidGrant) && !(errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusUnauthorized) {
				return err
			}
			if written, err := writeJSON(cmd, map[string]any{"logged_in": true, "session_valid": false, "scopes": tokens.Scope}); err != nil || written {
				return firstError(err, notLoggedIn)
			}
			printf(cmd, "Logged in, but the cached session is no longer valid. Run `spoti auth login`.\n")
			return notLoggedIn
		}
		if written, err := writeJSON(cmd, map[string]any{"logged_in": true, "session_valid": true, "user": me, "scopes": tokens.Scope}); written || err != nil {
			return err
		}
		printf(cmd, "Logged in as %s (%s)\n", me.DisplayName, me.ID)
		printf(cmd, "Scopes: %s\n", tokens.Scope)
		return nil
	},
}

var authLogoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Clear the cached login",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := config.ClearTokens(); err != nil {
			return err
		}
		return writeResult(cmd, "Logged out.", nil)
	},
}

func firstError(errs ...error) error {
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

func init() {
	authSetupCmd.Flags().String("client-id", "", "Spotify app client ID")
	authSetupCmd.Flags().String("client-secret", "", "Spotify app client secret (optional, PKCE works without it)")
	authSetupCmd.Flags().String("redirect-uri", "", "OAuth redirect URI (default http://127.0.0.1:8888/callback)")

	authCmd.AddCommand(authSetupCmd, authLoginCmd, authStatusCmd, authLogoutCmd)
	rootCmd.AddCommand(authCmd)
}
