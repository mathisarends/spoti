package cmd

import (
	"fmt"
	"os"

	"github.com/mathisarends/spoti/internal/config"
	"github.com/mathisarends/spoti/internal/spotify"
	"github.com/spf13/cobra"
)

// version is set at build time via -ldflags "-X ...cmd.version=...".
var version = "dev"

var rootCmd = &cobra.Command{
	Use:           "spoti",
	Short:         "A Spotify CLI backed by the official Web API",
	Version:       version,
	SilenceUsage:  true,
	SilenceErrors: true,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

// newClient is a var so tests can substitute a client pointed at a fake server.
var newClient = func() (*spotify.Client, error) {
	app, err := config.LoadApp()
	if err != nil {
		return nil, err
	}
	return spotify.NewClient(app), nil
}
