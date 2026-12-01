package spotify

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// APIError is returned for any non-2xx response from the Spotify Web API.
type APIError struct {
	StatusCode int
	Message    string
	Reason     string
	RetryAfter time.Duration
	// Unconfirmed means a mutation may have been applied despite the error.
	Unconfirmed bool
}

func (e *APIError) Error() string {
	base := fmt.Sprintf("spotify api error (%d): %s", e.StatusCode, e.Message)
	switch {
	case e.StatusCode == http.StatusUnauthorized:
		return base + " (run `spoti auth login`)"
	case e.IsPremiumRequired():
		return "Spotify Premium is required for playback control (" + base + ")"
	case e.IsNoActiveDevice():
		return "no active Spotify device: open Spotify on a device, or pass --device <id> (see `spoti device list`)"
	case e.IsDeviceNotFound():
		return "Spotify does not know this device (see `spoti device list`)"
	case e.IsQuotaExceeded():
		return base + " (Spotify API quota exceeded)"
	case e.StatusCode == http.StatusTooManyRequests && e.RetryAfter > 0:
		return fmt.Sprintf("%s (rate limited, retry after %s)", base, e.RetryAfter)
	}
	return base
}

func (e *APIError) messageContains(text string) bool {
	return strings.Contains(strings.ToLower(e.Message), text)
}

func (e *APIError) IsQuotaExceeded() bool {
	return e.StatusCode == http.StatusTooManyRequests && e.Reason == "QUOTA_EXCEEDED"
}

func (e *APIError) IsNoActiveDevice() bool {
	return e.Reason == "NO_ACTIVE_DEVICE" || (e.StatusCode == http.StatusNotFound && e.messageContains("no active device"))
}

func (e *APIError) IsDeviceNotFound() bool {
	return e.StatusCode == http.StatusNotFound && e.messageContains("device not found")
}

func (e *APIError) IsPremiumRequired() bool {
	return e.Reason == "PREMIUM_REQUIRED" || (e.StatusCode == http.StatusForbidden && e.messageContains("premium required"))
}

func (e *APIError) IsRestrictionViolated() bool {
	return e.StatusCode == http.StatusForbidden && e.messageContains("restriction")
}

// AuthError means no usable access token could be obtained.
type AuthError struct {
	Err error
}

func (e *AuthError) Error() string { return "not logged in: run `spoti auth login`" }

func (e *AuthError) Unwrap() error { return e.Err }

// NetworkError means no complete response was received.
type NetworkError struct {
	Err         error
	Unconfirmed bool
}

func (e *NetworkError) Error() string { return "could not reach Spotify: " + e.Err.Error() }

func (e *NetworkError) Unwrap() error { return e.Err }

// ResponseError means Spotify accepted the request but its body was unreadable.
type ResponseError struct {
	Err         error
	Unconfirmed bool
}

func (e *ResponseError) Error() string { return "unreadable Spotify response: " + e.Err.Error() }

func (e *ResponseError) Unwrap() error { return e.Err }

func IsUnconfirmed(err error) bool {
	var apiErr *APIError
	var netErr *NetworkError
	var respErr *ResponseError
	return (errors.As(err, &apiErr) && apiErr.Unconfirmed) ||
		(errors.As(err, &netErr) && netErr.Unconfirmed) ||
		(errors.As(err, &respErr) && respErr.Unconfirmed)
}

// PartialError reports a multi-request mutation that stopped partway.
type PartialError struct {
	Applied     []string
	Unconfirmed []string
	Total       int
	Err         error
}

func (e *PartialError) Error() string {
	return fmt.Sprintf("confirmed %d of %d changes: %v", len(e.Applied), e.Total, e.Err)
}

func (e *PartialError) Unwrap() error { return e.Err }

func inBatches(uris []string, size int, apply func(offset int, batch []string) error) error {
	for offset := 0; offset < len(uris); offset += size {
		batch := uris[offset:min(offset+size, len(uris))]
		if err := apply(offset, batch); err != nil {
			var uncertain []string
			if IsUnconfirmed(err) {
				uncertain = batch
			}
			if offset == 0 && len(uncertain) == 0 {
				return err
			}
			return &PartialError{Applied: uris[:offset], Unconfirmed: uncertain, Total: len(uris), Err: err}
		}
	}
	return nil
}
