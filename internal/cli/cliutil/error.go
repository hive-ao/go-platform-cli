// @author Seok Kyun. Choi.
// @since 2026-10-09
package cliutil

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"strings"

	awscli "github.com/hive-ao/go-integrations-sdk/pkg/aws"
)

// Error codes reported in the agent-mode JSON error envelope.
const (
	CodeAuth            = "auth"
	CodeInvalidArgument = "invalid_argument"
	CodeNotFound        = "not_found"
	CodeQuota           = "quota"
	CodeTimeout         = "timeout"
	CodeNetwork         = "network"
	CodeError           = "error"
)

// ArgError marks invalid user input (bad --tag, missing region, ...).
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

// apiCoder is implemented by smithy API errors (ErrorCode() is the AWS error
// code, e.g. "Throttling", "ResourceNotFoundException").
type apiCoder interface{ ErrorCode() string }

// classify reports a semantic error code and the process exit code.
// Credential and access-denied failures (awscli.IsAuth) are "auth"; AWS error
// codes containing "NotFound"/"NoSuch" are "not_found" and "Throttl"/
// "LimitExceeded" are "quota"; a missing region or unknown profile is "invalid_argument".
func classify(err error) (code string, exitCode int) {
	var argErr *ArgError
	if errors.As(err, &argErr) {
		return CodeInvalidArgument, 3
	}
	if awscli.IsAuth(err) {
		return CodeAuth, 2
	}

	var ae apiCoder
	if errors.As(err, &ae) {
		c := ae.ErrorCode()
		switch {
		case strings.Contains(c, "NotFound"), strings.Contains(c, "NoSuch"):
			return CodeNotFound, 4
		case strings.Contains(c, "Throttl"), strings.Contains(c, "LimitExceeded"), c == "RequestLimitExceeded":
			return CodeQuota, 5
		case strings.HasPrefix(c, "Invalid"), c == "ValidationException", c == "InvalidParameterException":
			return CodeInvalidArgument, 3
		}
	}

	if msg := err.Error(); strings.Contains(msg, "Missing Region") ||
		strings.Contains(msg, "an AWS region is required") ||
		strings.Contains(msg, "failed to get shared config profile") {
		return CodeInvalidArgument, 3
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
