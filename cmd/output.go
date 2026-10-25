package cmd

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/mathisarends/spoti/internal/spotify"
	"github.com/spf13/cobra"
)

func jsonEnabled(cmd *cobra.Command) bool {
	enabled, _ := cmd.Flags().GetBool("json")
	return enabled
}

func encodeJSON(cmd *cobra.Command, value any) error {
	encoder := json.NewEncoder(cmd.OutOrStdout())
	encoder.SetEscapeHTML(false)
	return encoder.Encode(value)
}

func writeJSON(cmd *cobra.Command, value any) (bool, error) {
	if !jsonEnabled(cmd) {
		return false, nil
	}
	return true, encodeJSON(cmd, value)
}

// writeResult reports the outcome of a command that changes state. In JSON
// mode it emits {"ok": true, "message": ..., ...fields}.
func writeResult(cmd *cobra.Command, message string, fields map[string]any) error {
	if jsonEnabled(cmd) {
		out := map[string]any{"ok": true, "message": message}
		for k, v := range fields {
			out[k] = v
		}
		return encodeJSON(cmd, out)
	}
	if quiet, _ := cmd.Flags().GetBool("quiet"); quiet {
		return nil
	}
	_, err := fmt.Fprintln(cmd.OutOrStdout(), message)
	return err
}

func reportEmpty(cmd *cobra.Command, count int) {
	if count == 0 {
		_, _ = fmt.Fprintln(cmd.ErrOrStderr(), "No results.")
	}
}

func printf(cmd *cobra.Command, format string, args ...any) {
	_, _ = fmt.Fprintf(cmd.OutOrStdout(), format, args...)
}

func formatDuration(ms int) string {
	if ms < 0 {
		ms = 0
	}
	total := ms / 1000
	h, m, s := total/3600, (total%3600)/60, total%60
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%d:%02d", m, s)
}

func artistNames(artists []spotify.Artist) string {
	names := make([]string, len(artists))
	for i, a := range artists {
		names[i] = a.Name
	}
	return strings.Join(names, ", ")
}

func describeTrack(t *spotify.Track) string {
	switch {
	case len(t.Artists) > 0:
		return t.Name + " — " + artistNames(t.Artists)
	case t.Show != nil && t.Show.Name != "":
		return t.Name + " — " + t.Show.Name
	}
	return t.Name
}

func trackURI(t *spotify.Track) string {
	kind := "track"
	if t.Type == "episode" || t.Show != nil {
		kind = "episode"
	}
	return outputURI(kind, t.ID, t.URI)
}

func init() {
	rootCmd.PersistentFlags().Bool("json", false, "write machine-readable JSON (errors go to stderr as JSON too)")
	rootCmd.PersistentFlags().BoolP("quiet", "q", false, "suppress confirmation messages of state-changing commands")
}
