// @author Seok Kyun. Choi.
// @since 2026-10-10
package cliutil

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"

	"github.com/hive-ao/go-integrations-sdk/pkg/sonarqube"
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

// ArgError marks invalid user input or configuration (missing url, cloud
// without organization, bad --severity, ...).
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

// classify reports a semantic error code and the process exit code.
// SonarQube API responses are mapped from their HTTP status; a net.Error is
// "timeout" when it reports Timeout() and "network" otherwise.
func classify(err error) (code string, exitCode int) {
	var argErr *ArgError
	var apiErr *sonarqube.APIError

	switch {
	case errors.As(err, &argErr):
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
