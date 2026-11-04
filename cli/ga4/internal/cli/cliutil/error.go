// @author Seok Kyun. Choi.
// @since 2026-10-09
package cliutil

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"

	"cloud.google.com/go/auth"
	"golang.org/x/oauth2"

	"github.com/hive-ao/go-platform-cli/cli/ga4/internal/config"
	"github.com/hive-ao/go-integrations-sdk/pkg/ga4"
)

// Error codes reported in the agent-mode JSON error envelope.
const (
	CodeAuth            = "auth"
	CodeNotFound        = "not_found"
	CodeQuota           = "quota"
	CodeInvalidArgument = "invalid_argument"
	CodeTimeout         = "timeout"
	CodeNetwork         = "network"
	CodeError           = "error"
)

// AuthError marks a failure to obtain or load credentials (missing/invalid
// key file, no Application Default Credentials).
type AuthError struct{ Err error }

// Error implements the error interface.
func (e *AuthError) Error() string { return e.Err.Error() }

// Unwrap returns the wrapped error.
func (e *AuthError) Unwrap() error { return e.Err }

// ArgError marks invalid user input (bad --filter, --order-by, ...).
type ArgError struct{ Err error }

// Error implements the error interface.
func (e *ArgError) Error() string { return e.Err.Error() }

// Unwrap returns the wrapped error.
func (e *ArgError) Unwrap() error { return e.Err }

type errorEnvelope struct {
	Status string      `json:"status"`
	Error  errorDetail `json:"error"`
}

// errorDetail's Code is a semantic string, like kafka-cli and unlike
// grafana-cli's HTTP-status int — pkg/climcp's AgentError.Code is a string.
type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// PrintAgentError writes err to w as the JSON error envelope documented in
// README.md.
func PrintAgentError(w io.Writer, err error) {
	code, _ := classify(err)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	_ = enc.Encode(errorEnvelope{Status: "error", Error: errorDetail{Code: code, Message: err.Error()}})
}

// ExitCode maps err to the process exit code: 2=auth, 3=invalid_argument,
// 4=not_found, 5=quota, 6=network/timeout, 1=everything else.
func ExitCode(err error) int {
	_, exit := classify(err)
	return exit
}

// classify reports a semantic error code and the process exit code. GA4 API
// responses are mapped from their HTTP status; credential problems and
// OAuth token failures (rejected key, invalid_grant) are "auth"; an unknown
// profile is "invalid_argument"; a net.Error is "timeout" when it reports
// Timeout() and "network" otherwise.
func classify(err error) (code string, exitCode int) {
	var authErr *AuthError
	var argErr *ArgError
	var retrieveErr *oauth2.RetrieveError
	var tokenErr *auth.Error
	var apiErr *ga4.APIError
	var profileErr *config.ProfileError

	switch {
	case errors.As(err, &authErr), errors.As(err, &retrieveErr), errors.As(err, &tokenErr):
		return CodeAuth, 2
	case errors.As(err, &argErr), errors.As(err, &profileErr):
		return CodeInvalidArgument, 3
	case errors.As(err, &apiErr):
		switch apiErr.StatusCode {
		case http.StatusUnauthorized, http.StatusForbidden:
			return CodeAuth, 2
		case http.StatusNotFound:
			return CodeNotFound, 4
		case http.StatusTooManyRequests:
			return CodeQuota, 5
		case http.StatusBadRequest:
			return CodeInvalidArgument, 3
		}
		return CodeError, 1
	}

	if errors.Is(err, context.DeadlineExceeded) {
		return CodeTimeout, 6
	}
	var netErr net.Error
	if errors.As(err, &netErr) {
		if netErr.Timeout() {
			return CodeTimeout, 6
		}
		return CodeNetwork, 6
	}
	return CodeError, 1
}
