package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"time"

	"github.com/spf13/cobra"
)

type envelope struct {
	OK   bool `json:"ok"`
	Data any  `json:"data"`
}

func jsonEnabled(cmd *cobra.Command) bool {
	enabled, _ := cmd.Root().PersistentFlags().GetBool("json")
	return enabled
}

func mustJSON(value any) []byte {
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		panic(err)
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n"))
}

func writeEnvelope(cmd *cobra.Command, data any) error {
	_, err := fmt.Fprintf(cmd.OutOrStdout(), "%s\n", mustJSON(envelope{OK: true, Data: data}))
	return err
}

// writeRead reports the result of a read command.
func writeRead(cmd *cobra.Command, data any, text string) error {
	if jsonEnabled(cmd) {
		return writeEnvelope(cmd, data)
	}
	_, err := fmt.Fprintln(cmd.OutOrStdout(), text)
	return err
}

// writeChange reports the outcome of a command that changes state.
func writeChange(cmd *cobra.Command, data any, message string) error {
	if quiet, _ := cmd.Root().PersistentFlags().GetBool("quiet"); quiet && !jsonEnabled(cmd) {
		return nil
	}
	return writeRead(cmd, data, message)
}

// list is the data of every command that returns several things. Next is the
// --cursor value of the following page, Total is null when Spotify does not
// report one.
type list[T any] struct {
	Items []T     `json:"items"`
	Next  *string `json:"next"`
	Total *int    `json:"total"`
}

func writeList[T any](cmd *cobra.Command, page list[T], line func(T) string) error {
	if page.Items == nil {
		page.Items = []T{}
	}
	if jsonEnabled(cmd) {
		return writeEnvelope(cmd, page)
	}
	for _, item := range page.Items {
		if _, err := fmt.Fprintln(cmd.OutOrStdout(), line(item)); err != nil {
			return err
		}
	}
	if len(page.Items) == 0 {
		_, _ = fmt.Fprintln(cmd.ErrOrStderr(), "No results.")
	}
	if page.Next != nil {
		_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "More results: --cursor %s\n", *page.Next)
	}
	return nil
}

func writeItems(cmd *cobra.Command, page list[item]) error {
	return writeList(cmd, page, itemLine)
}

func formatDuration(ms int) string {
	return (time.Duration(ms) * time.Millisecond).Round(time.Second).String()
}

func plural(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	return fmt.Sprintf("%d %ss", n, word)
}

func ptr[T any](v T) *T { return &v }
