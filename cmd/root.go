package cmd

import (
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/mathisarends/spoti/internal/config"
	"github.com/mathisarends/spoti/internal/spotify"
	"github.com/spf13/cobra"
)

// version is set at build time via -ldflags "-X ...cmd.version=...".
var version = "dev"

const effectAnnotation = "spoti_effect"

// Effects tell callers whether repeating a command is safe.
const (
	effectRead          = "read"
	effectIdempotent    = "idempotent"
	effectNonIdempotent = "non_idempotent"
)

func Execute() {
	if code := run(os.Args[1:], os.Stdout, os.Stderr); code != 0 {
		os.Exit(code)
	}
}

func run(args []string, stdout, stderr io.Writer) int {
	started := false
	root := newRootCmd(&started)
	root.SetArgs(args)
	root.SetOut(stdout)
	root.SetErr(stderr)

	cmd, err := root.ExecuteC()
	if err == nil {
		return 0
	}
	asJSON := jsonEnabled(cmd) || (!started && jsonRequested(args))
	return reportError(stderr, describeFailure(err, started, effectOf(cmd)), asJSON, cmd.CommandPath())
}

// jsonRequested finds --json when parsing stopped at an earlier bad flag.
func jsonRequested(args []string) bool {
	enabled := false
	for _, arg := range args {
		if arg == "--" {
			break
		}
		if arg == "--json" {
			enabled = true
		} else if raw, ok := strings.CutPrefix(arg, "--json="); ok {
			if value, err := strconv.ParseBool(raw); err == nil {
				enabled = value
			}
		}
	}
	return enabled
}

// newRootCmd sets started once flags and arguments are valid, so any earlier
// error is known to be a usage error.
func newRootCmd(started *bool) *cobra.Command {
	root := group("spoti", "A Spotify CLI with a small, uniform command set",
		newPlayerCmd(), newQueueCmd(), newCatalogCmd(), newLibraryCmd(),
		newPlaylistCmd(), newDeviceCmd(), newUserCmd(), newAuthCmd())
	root.Long = `A Spotify CLI with a small, uniform command set.

Items are always Spotify URIs or open.spotify.com URLs; only catalog search
takes free text. Devices are always IDs from device list. Nothing is guessed.

Every command accepts --json. For the complete command contract, run
spoti --help --json.`
	root.Example = `  spoti catalog search "bohemian rhapsody" --type track
  spoti player play spotify:track:4u7EnebtmKWzUH433cf5Qv
  spoti player set --volume 40 --shuffle on
  spoti library add --current
  spoti player status --json`
	root.Version = version
	root.SilenceUsage = true
	root.SilenceErrors = true
	root.CompletionOptions.HiddenDefaultCmd = true
	root.SetHelpCommand(&cobra.Command{Use: "no-help", Hidden: true, Args: cobra.ArbitraryArgs, RunE: func(*cobra.Command, []string) error {
		return usageErrorf("use --help on a command instead")
	}})
	root.PersistentFlags().Bool("json", false, "write one JSON document (errors go to stderr as JSON too)")
	root.PersistentFlags().Bool("quiet", false, "suppress confirmations of state-changing commands in text mode")
	root.PersistentPreRunE = func(cmd *cobra.Command, args []string) error {
		if err := cmd.ValidateRequiredFlags(); err != nil {
			return err
		}
		*started = true
		config.LoadDotEnv()
		return nil
	}

	textHelp := root.HelpFunc()
	root.SetHelpFunc(func(cmd *cobra.Command, args []string) {
		if jsonEnabled(cmd) {
			_ = writeEnvelope(cmd, describeCommand(cmd))
			return
		}
		textHelp(cmd, args)
	})
	cobra.AddTemplateFunc("spotiVersion", func(cmd *cobra.Command) string {
		if jsonEnabled(cmd) {
			return string(mustJSON(envelope{OK: true, Data: map[string]string{"version": cmd.Version}}))
		}
		return "spoti version " + cmd.Version
	})
	root.SetVersionTemplate("{{spotiVersion .}}\n")
	return root
}

// group builds a parent command that rejects missing and unknown subcommands
// with a usage error instead of printing help with exit status 0.
func group(name, short string, subcommands ...*cobra.Command) *cobra.Command {
	cmd := &cobra.Command{
		Use:   name,
		Short: short,
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			names := make([]string, len(subcommands))
			for i, sub := range subcommands {
				names[i] = sub.Name()
			}
			want := strings.Join(names, "|")
			if len(args) == 0 {
				return usageErrorf("missing command for %q (want %s)", cmd.CommandPath(), want)
			}
			return usageErrorf("unknown command %q for %q (want %s)", args[0], cmd.CommandPath(), want)
		},
	}
	cmd.AddCommand(subcommands...)
	return cmd
}

func leaf(effect string, cmd *cobra.Command) *cobra.Command {
	cmd.Annotations = map[string]string{effectAnnotation: effect}
	return cmd
}

func effectOf(cmd *cobra.Command) string {
	return commandEffect(cmd, useCurrent(cmd))
}

func commandEffect(cmd *cobra.Command, current bool) string {
	effect := cmd.Annotations[effectAnnotation]
	if effect != effectRead && current {
		return effectNonIdempotent
	}
	return effect
}

// newClient is a var so tests can substitute a client pointed at a fake server.
var newClient = func() (*spotify.Client, error) {
	app, err := config.LoadApp()
	if err != nil {
		return nil, err
	}
	return spotify.NewClient(app), nil
}
