package cmd

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/mathisarends/spoti/internal/config"
	"github.com/mathisarends/spoti/internal/spotify"
)

const (
	exitFailure = 1
	exitUsage   = 2
	exitAuth    = 3
	exitNetwork = 4
)

const (
	codeUsage                = "usage"
	codeConfirmationRequired = "confirmation_required"
	codeNotConfigured        = "not_configured"
	codeNotLoggedIn          = "not_logged_in"
	codeLoginFailed          = "login_failed"
	codeNetwork              = "network"
	codeRateLimited          = "rate_limited"
	codeQuotaExceeded        = "quota_exceeded"
	codePremiumRequired      = "premium_required"
	codeRestricted           = "restricted"
	codeForbidden            = "forbidden"
	codeNotFound             = "not_found"
	codeNoActiveDevice       = "no_active_device"
	codeDeviceNotFound       = "device_not_found"
	codeNothingPlaying       = "nothing_playing"
	codeUnsupportedItem      = "unsupported_item"
	codeAPIError             = "api_error"
	codeInternal             = "internal"
)

var exitCodes = map[string]int{
	codeUsage:                exitUsage,
	codeConfirmationRequired: exitUsage,
	codeNotConfigured:        exitAuth,
	codeNotLoggedIn:          exitAuth,
	codeLoginFailed:          exitAuth,
	codeNetwork:              exitNetwork,
}

type codedError struct {
	code  string
	msg   string
	cause error
}

func (e *codedError) Error() string { return e.msg }

func (e *codedError) Unwrap() error { return e.cause }

func failf(code, format string, args ...any) error {
	return &codedError{code: code, msg: fmt.Sprintf(format, args...)}
}

func usageErrorf(format string, args ...any) error {
	return failf(codeUsage, format, args...)
}

type failure struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	// Retryable means repeating the exact same call is safe and may succeed.
	Retryable bool `json:"retryable"`
	// Applied lists the changes confirmed before the failure.
	Applied []string `json:"applied"`
}

func describeFailure(err error, started bool, effect string) failure {
	f := failure{Code: errorCode(err, started), Message: err.Error(), Applied: []string{}}
	var partial *spotify.PartialError
	if errors.As(err, &partial) {
		f.Applied = partial.Applied
	}
	f.Retryable = isTransient(err, f.Code) &&
		(effect != effectNonIdempotent || (len(f.Applied) == 0 && !isUnconfirmed(err)))
	return f
}

func errorCode(err error, started bool) string {
	var coded *codedError
	var apiErr *spotify.APIError
	var authErr *spotify.AuthError
	var netErr *spotify.NetworkError
	var respErr *spotify.ResponseError
	switch {
	case errors.As(err, &coded):
		return coded.code
	case !started:
		return codeUsage
	case errors.As(err, &apiErr):
		return apiErrorCode(apiErr)
	case errors.As(err, &authErr):
		return codeNotLoggedIn
	case errors.Is(err, config.ErrNoClientID):
		return codeNotConfigured
	case errors.As(err, &respErr):
		return codeAPIError
	case errors.As(err, &netErr), errors.Is(err, context.DeadlineExceeded):
		return codeNetwork
	}
	return codeInternal
}

func apiErrorCode(err *spotify.APIError) string {
	switch {
	case err.IsNoActiveDevice():
		return codeNoActiveDevice
	case err.IsDeviceNotFound():
		return codeDeviceNotFound
	case err.IsPremiumRequired():
		return codePremiumRequired
	case err.IsRestrictionViolated():
		return codeRestricted
	case err.IsQuotaExceeded():
		return codeQuotaExceeded
	}
	switch err.StatusCode {
	case http.StatusUnauthorized:
		return codeNotLoggedIn
	case http.StatusForbidden:
		return codeForbidden
	case http.StatusNotFound:
		return codeNotFound
	case http.StatusTooManyRequests:
		return codeRateLimited
	}
	return codeAPIError
}

func isTransient(err error, code string) bool {
	var apiErr *spotify.APIError
	return code == codeNetwork || code == codeRateLimited ||
		(errors.As(err, &apiErr) && apiErr.StatusCode >= 500)
}

func isUnconfirmed(err error) bool {
	var apiErr *spotify.APIError
	var netErr *spotify.NetworkError
	return (errors.As(err, &apiErr) && apiErr.Unconfirmed) ||
		(errors.As(err, &netErr) && netErr.Unconfirmed)
}

func reportError(w io.Writer, f failure, asJSON bool, commandPath string) int {
	code, ok := exitCodes[f.Code]
	if !ok {
		code = exitFailure
	}
	if asJSON {
		_, _ = fmt.Fprintf(w, "%s\n", mustJSON(struct {
			OK    bool    `json:"ok"`
			Error failure `json:"error"`
		}{false, f}))
		return code
	}
	_, _ = fmt.Fprintln(w, "error:", f.Message)
	for _, applied := range f.Applied {
		_, _ = fmt.Fprintln(w, "applied:", applied)
	}
	if f.Code == codeUsage {
		_, _ = fmt.Fprintf(w, "Run '%s --help' for usage.\n", commandPath)
	}
	return code
}
