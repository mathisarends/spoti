package cmd

import (
	"errors"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/mathisarends/spoti/internal/config"
	"github.com/mathisarends/spoti/internal/spotify"
	"github.com/spf13/cobra"
)

// version is set at build time via -ldflags "-X ...cmd.version=...".
var version = "dev"

// commandStarted flips once cobra has parsed flags and validated args, so
// any earlier error is classified as a usage error.
var commandStarted bool

var rootCmd = &cobra.Command{
	Use:   "spoti",
	Short: "A Spotify CLI backed by the official Web API",
	Long: `A Spotify CLI backed by the official Web API.

Items can be given as a Spotify URI, an open.spotify.com URL, a bare ID, or —
for play, queue add, like, and playlist add — plain search text.
Devices (--device) and playlists can be referenced by name.`,
	Example: `  spoti play bohemian rhapsody
  spoti play daft punk --type artist --shuffle
  spoti volume +10
  spoti seek 1:30
  spoti like
  spoti playlist add "Road Trip" mr brightside
  spoti device transfer kitchen
  spoti status --json`,
	Version:       version,
	SilenceUsage:  true,
	SilenceErrors: true,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		config.LoadDotEnv()
		commandStarted = true
		return nil
	},
}

func Execute() {
	if code := run(os.Args[1:]); code != 0 {
		os.Exit(code)
	}
}

func run(args []string) int {
	commandStarted = false
	rootCmd.SetArgs(protectNegativeValues(args))
	cmd, err := rootCmd.ExecuteC()
	if err == nil {
		return 0
	}
	code := exitCode(err, commandStarted)
	var status *statusError
	if errors.As(err, &status) {
		return code
	}
	asJSON, _ := rootCmd.PersistentFlags().GetBool("json")
	if cmd == rootCmd && !commandStarted {
		asJSON = jsonFlagBeforeDispatch(args)
	}
	reportError(rootCmd.ErrOrStderr(), err, code, asJSON, cmd.CommandPath())
	return code
}

// Unknown top-level commands fail before Cobra parses persistent flags.
func jsonFlagBeforeDispatch(args []string) bool {
	enabled := false
	for _, arg := range args {
		if arg == "--" {
			break
		}
		if arg == "--json" {
			enabled = true
			continue
		}
		if raw, ok := strings.CutPrefix(arg, "--json="); ok {
			if value, err := strconv.ParseBool(raw); err == nil {
				enabled = value
			}
		}
	}
	return enabled
}

var (
	negativeValuePattern  = regexp.MustCompile(`^-[0-9]`)
	negativeValueCommands = map[string]bool{"volume": true, "vol": true, "seek": true}
)

// protectNegativeValues moves relative values like `volume -10` or
// `seek -15s` behind "--", since pflag would otherwise parse them as
// shorthand flags.
func protectNegativeValues(args []string) []string {
	commandIndex := slices.IndexFunc(args, func(a string) bool { return !strings.HasPrefix(a, "-") })
	if commandIndex < 0 || !negativeValueCommands[args[commandIndex]] || slices.Contains(args, "--") {
		return args
	}
	var rest, values []string
	for i, a := range args {
		if i > commandIndex && negativeValuePattern.MatchString(a) {
			values = append(values, a)
		} else {
			rest = append(rest, a)
		}
	}
	if len(values) == 0 {
		return args
	}
	return append(append(rest, "--"), values...)
}

// groupCommand builds a parent command that rejects unknown subcommands with
// a usage error instead of silently printing help with exit status 0.
func groupCommand(use, short string, aliases ...string) *cobra.Command {
	return &cobra.Command{
		Use:                        use,
		Short:                      short,
		Aliases:                    aliases,
		Args:                       cobra.ArbitraryArgs,
		SuggestionsMinimumDistance: 2,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return cmd.Help()
			}
			hint := ""
			if suggestions := cmd.SuggestionsFor(args[0]); len(suggestions) > 0 {
				hint = "; did you mean " + strings.Join(suggestions, ", ") + "?"
			}
			return usageErrorf("unknown command %q for %q%s", args[0], cmd.CommandPath(), hint)
		},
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
