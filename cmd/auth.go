package cmd

import (
	"context"
	"fmt"
	"time"

	"github.com/mathisarends/spoti/internal/config"
	"github.com/mathisarends/spoti/internal/spotify"
	"github.com/spf13/cobra"
)

var authCmd = &cobra.Command{
	Use:   "auth",
	Short: "Manage Spotify authentication",
}

var authSetupCmd = &cobra.Command{
	Use:   "setup",
	Short: "Register your Spotify app's client ID/secret and redirect URI",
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
			return fmt.Errorf("--client-id is required (create an app at https://developer.spotify.com/dashboard)")
		}
		if err := config.SaveApp(app); err != nil {
			return err
		}
		_, _ = fmt.Fprintln(cmd.OutOrStdout(), "Saved app credentials. Make sure this redirect URI is registered in your Spotify app settings:")
		_, _ = fmt.Fprintln(cmd.OutOrStdout(), app.RedirectURI)
		return nil
	},
}

var authLoginCmd = &cobra.Command{
	Use:   "login",
	Short: "Log in via the Spotify OAuth consent screen in your browser",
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
		_, _ = fmt.Fprintln(cmd.OutOrStdout(), "Logged in.")
		return nil
	},
}

var authStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show whether spoti is currently logged in",
	RunE: func(cmd *cobra.Command, args []string) error {
		tokens, err := config.LoadTokens()
		if err != nil {
			if written, err := writeJSON(cmd, map[string]any{"logged_in": false, "session_valid": false}); written || err != nil {
				return err
			}
			_, _ = fmt.Fprintln(cmd.OutOrStdout(), "Not logged in.")
			return nil
		}
		client, err := newClient()
		if err != nil {
			return err
		}
		me, err := client.Me(cmd.Context())
		if err != nil {
			if written, err := writeJSON(cmd, map[string]any{"logged_in": true, "session_valid": false, "scopes": tokens.Scope}); written || err != nil {
				return err
			}
			_, _ = fmt.Fprintln(cmd.OutOrStdout(), "Logged in, but the cached session is no longer valid. Run `spoti auth login`.")
			return nil
		}
		if written, err := writeJSON(cmd, map[string]any{"logged_in": true, "session_valid": true, "user": me, "scopes": tokens.Scope}); written || err != nil {
			return err
		}
		_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Logged in as %s (%s)\n", me.DisplayName, me.ID)
		_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Scopes: %s\n", tokens.Scope)
		return nil
	},
}

var authLogoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Clear the cached login",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := config.ClearTokens(); err != nil {
			return err
		}
		_, _ = fmt.Fprintln(cmd.OutOrStdout(), "Logged out.")
		return nil
	},
}

func init() {
	authSetupCmd.Flags().String("client-id", "", "Spotify app client ID")
	authSetupCmd.Flags().String("client-secret", "", "Spotify app client secret (optional, PKCE works without it)")
	authSetupCmd.Flags().String("redirect-uri", "", "OAuth redirect URI (default http://127.0.0.1:8888/callback)")

	authCmd.AddCommand(authSetupCmd, authLoginCmd, authStatusCmd, authLogoutCmd)
	rootCmd.AddCommand(authCmd)
}
