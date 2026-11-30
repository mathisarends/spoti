package cmd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"

	"github.com/mathisarends/spoti/internal/config"
	"github.com/mathisarends/spoti/internal/spotify"
)

const (
	exitFailure = 1
	exitUsage   = 2
	exitAuth    = 3
	exitNetwork = 4
)

type usageError struct {
	msg string
}

func (e *usageError) Error() string { return e.msg }

func usageErrorf(format string, args ...any) error {
	return &usageError{msg: fmt.Sprintf(format, args...)}
}

// hintError replaces a terse cause with an actionable message while keeping
// the cause reachable for exit-code and reason classification.
type hintError struct {
	msg   string
	cause error
}

func (e *hintError) Error() string { return e.msg }

func (e *hintError) Unwrap() error { return e.cause }

// statusError sets the exit code for a command that already reported its
// outcome itself, so run prints nothing more.
type statusError struct {
	code int
	msg  string
}

func (e *statusError) Error() string { return e.msg }

// exitCode follows spogo's contract. Errors raised before the command's own
// logic ran (unknown commands, bad flags, wrong arg counts) are usage errors.
func exitCode(err error, commandStarted bool) int {
	var usage *usageError
	var netErr net.Error
	var authErr *spotify.AuthError
	var apiErr *spotify.APIError
	var status *statusError
	switch {
	case errors.As(err, &status):
		return status.code
	case errors.As(err, &usage), !commandStarted:
		return exitUsage
	case errors.As(err, &netErr), errors.Is(err, context.DeadlineExceeded):
		return exitNetwork
	case errors.As(err, &authErr), errors.Is(err, config.ErrNoClientID):
		return exitAuth
	case errors.As(err, &apiErr) && apiErr.StatusCode == 401:
		return exitAuth
	}
	return exitFailure
}

func errorReason(err error, code int) string {
	var apiErr *spotify.APIError
	if errors.As(err, &apiErr) {
		switch {
		case apiErr.IsNoActiveDevice():
			return "no_active_device"
		case apiErr.IsPremiumRequired():
			return "premium_required"
		case apiErr.StatusCode == 404:
			return "not_found"
		case apiErr.IsQuotaExceeded():
			return "quota_exceeded"
		case apiErr.StatusCode == 429:
			return "rate_limited"
		}
	}
	return map[int]string{exitUsage: "usage", exitAuth: "auth", exitNetwork: "network"}[code]
}

func reportError(w io.Writer, err error, code int, asJSON bool, commandPath string) {
	if asJSON {
		payload := map[string]any{"message": err.Error(), "exit_code": code}
		if reason := errorReason(err, code); reason != "" {
			payload["reason"] = reason
		}
		var apiErr *spotify.APIError
		if errors.As(err, &apiErr) {
			payload["status"] = apiErr.StatusCode
		}
		var queueErr *queueAddError
		if errors.As(err, &queueErr) {
			payload["queued_uris"] = queueErr.confirmed
			payload["failed_uri"] = queueErr.failed
		}
		encoder := json.NewEncoder(w)
		encoder.SetEscapeHTML(false)
		_ = encoder.Encode(map[string]any{"ok": false, "error": payload})
		return
	}
	_, _ = fmt.Fprintln(w, "error:", err)
	if code == exitUsage && commandPath != "" {
		_, _ = fmt.Fprintf(w, "Run '%s --help' for usage.\n", commandPath)
	}
}
