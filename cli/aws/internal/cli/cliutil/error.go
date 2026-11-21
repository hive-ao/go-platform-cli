// @author Seok Kyun. Choi.
// @since 2026-10-09
package cliutil

import (
	"context"
	"errors"
	"io"
	"net"
	"strings"

	"github.com/hive-ao/go-platform-cli/pkg/agent"
	"github.com/hive-ao/go-platform-cli/pkg/guard"

	awscli "github.com/hive-ao/go-integrations-sdk/pkg/aws"

	"github.com/hive-ao/go-platform-cli/pkg/configsrc"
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
	CodeNotAllowed      = guard.Code
)

// CodedError is an error with a fixed agent error code (the aws passthrough
// maps aws's stderr to one).
type CodedError struct {
	Code    string
	Message string
}

// Error implements the error interface.
func (e *CodedError) Error() string { return e.Message }

// ExitStatusError carries a child process's exit code. Its message is empty
// because the child already wrote its own; Execute prints nothing for it.
type ExitStatusError struct{ Code int }

// Error implements the error interface.
func (e *ExitStatusError) Error() string { return "" }

// ArgError marks invalid user input (bad --tag, missing region, ...).
type ArgError struct{ Err error }

// Error implements the error interface.
func (e *ArgError) Error() string { return e.Err.Error() }

// Unwrap returns the wrapped error.
func (e *ArgError) Unwrap() error { return e.Err }

// PrintAgentError writes err to w as the JSON error envelope documented in
// README.md.
func PrintAgentError(w io.Writer, err error) {
	code, _ := classify(err)
	_ = agent.WriteError(w, code, err.Error())
}

// ExitCode maps err to the process exit code: 2=auth, 3=invalid_argument,
// 4=not_found, 5=quota, 6=network/timeout, 7=not_allowed, 1=everything else.
// A forwarded aws exit status keeps aws's own code.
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
// "LimitExceeded" are "quota"; a missing region is "invalid_argument".
func classify(err error) (code string, exitCode int) {
	if errors.Is(err, configsrc.ErrReadOnly) {
		return CodeInvalidArgument, 2
	}
	var argErr *ArgError
	if errors.As(err, &argErr) {
		return CodeInvalidArgument, 3
	}
	var exitErr *ExitStatusError
	if errors.As(err, &exitErr) {
		return CodeError, exitErr.Code
	}
	if guard.IsNotAllowed(err) {
		return CodeNotAllowed, 7
	}
	var coded *CodedError
	if errors.As(err, &coded) {
		switch coded.Code {
		case CodeAuth:
			return coded.Code, 2
		case CodeInvalidArgument:
			return coded.Code, 3
		case CodeNotFound:
			return coded.Code, 4
		case CodeQuota:
			return coded.Code, 5
		case CodeTimeout, CodeNetwork:
			return coded.Code, 6
		case CodeNotAllowed:
			return coded.Code, 7
		}
		return CodeError, 1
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
		strings.Contains(msg, "an AWS region is required") {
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
