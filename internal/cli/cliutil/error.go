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
	"strings"

	"github.com/hive-ao/go-integrations-sdk/pkg/cloudflare"
)

// Error codes reported in the agent-mode JSON error envelope.
const (
	CodeAuth            = "auth"
	CodeNotFound        = "not_found"
	CodeQuota           = "quota"
	CodeInvalidArgument = "invalid_argument"
	CodeConflict        = "conflict"
	CodeTimeout         = "timeout"
	CodeNetwork         = "network"
	CodeError           = "error"
)

// AuthError marks a failure to obtain credentials (no API token configured).
type AuthError struct{ Err error }

// Error implements the error interface.
func (e *AuthError) Error() string { return e.Err.Error() }

// Unwrap returns the wrapped error.
func (e *AuthError) Unwrap() error { return e.Err }

// ArgError marks invalid user input.
type ArgError struct{ Err error }

// Error implements the error interface.
func (e *ArgError) Error() string { return e.Err.Error() }

// Unwrap returns the wrapped error.
func (e *ArgError) Unwrap() error { return e.Err }

type errorEnvelope struct {
	Status string      `json:"status"`
	Error  errorDetail `json:"error"`
}

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// PrintAgentError writes err to w as the JSON error envelope.
func PrintAgentError(w io.Writer, err error) {
	code, _ := classify(err)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	_ = enc.Encode(errorEnvelope{Status: "error", Error: errorDetail{Code: code, Message: err.Error()}})
}

// ExitCode maps err to the process exit code: 2=auth, 3=invalid_argument,
// 4=not_found, 5=quota, 6=network/timeout, 7=conflict, 1=everything else.
func ExitCode(err error) int {
	_, exit := classify(err)
	return exit
}

// classify reports a semantic error code and the process exit code.
// Cloudflare API responses are mapped from their HTTP status (401/403 are
// "auth"); a duplicate DNS record is "conflict"; a net.Error is "timeout"
// when it reports Timeout() and "network" otherwise.
func classify(err error) (code string, exitCode int) {
	var authErr *AuthError
	var argErr *ArgError
	var apiErr *cloudflare.APIError

	switch {
	case errors.As(err, &authErr):
		return CodeAuth, 2
	case errors.As(err, &argErr):
		return CodeInvalidArgument, 3
	case errors.Is(err, cloudflare.ErrDNSRecordExists):
		return CodeConflict, 7
	case errors.As(err, &apiErr):
		switch apiErr.StatusCode {
		case http.StatusUnauthorized, http.StatusForbidden:
			return CodeAuth, 2
		case http.StatusNotFound:
			return CodeNotFound, 4
		case http.StatusTooManyRequests:
			return CodeQuota, 5
		case http.StatusBadRequest:
			// A malformed token is rejected as "Invalid request headers" before authentication.
			if strings.Contains(apiErr.Message, "Invalid request headers") {
				return CodeAuth, 2
			}
			return CodeInvalidArgument, 3
		case http.StatusUnprocessableEntity:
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

// ErrorCode returns the semantic error code reported in the agent-mode envelope.
func ErrorCode(err error) string {
	code, _ := classify(err)
	return code
}
