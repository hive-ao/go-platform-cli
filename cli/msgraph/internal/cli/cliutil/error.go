// @author Seok Kyun. Choi.
// @since 2026-12-10
package cliutil

import (
	"context"
	"errors"
	"io"
	"net"

	"github.com/hive-ao/go-platform-cli/pkg/agent"
	"github.com/hive-ao/go-platform-cli/pkg/configsrc"
	"github.com/hive-ao/go-platform-cli/pkg/guard"
	"github.com/hive-ao/go-platform-cli/pkg/msgraph"
	"github.com/hive-ao/go-platform-cli/pkg/rawapi"
)

// Error codes in the agent-mode JSON error envelope.
const (
	CodeAuth            = "auth"
	CodeThrottled       = "throttled"
	CodeNotFound        = "not_found"
	CodeInvalidArgument = "invalid_argument"
	CodeForbidden       = "forbidden"
	CodeTimeout         = "timeout"
	CodeNetwork         = "network"
	CodeNotAllowed      = guard.Code
	CodeError           = "error"
)

// AuthHint is appended to every auth error.
const AuthHint = "터미널에서 `m365-cli auth login`을 실행하세요 (앱 등록은 README 참고)"

// AuthError marks a failure to obtain or load credentials.
type AuthError struct {
	Err error
	// NoHint omits AuthHint when login would not help.
	NoHint bool
}

// Error implements error.
func (e *AuthError) Error() string { return e.Err.Error() }

// Unwrap returns the wrapped error.
func (e *AuthError) Unwrap() error { return e.Err }

// ArgError marks invalid user input.
type ArgError struct{ Err error }

// Error implements error.
func (e *ArgError) Error() string { return e.Err.Error() }

// Unwrap returns the wrapped error.
func (e *ArgError) Unwrap() error { return e.Err }

// PrintAgentError writes err as the JSON error envelope.
func PrintAgentError(w io.Writer, err error) {
	code, _ := classify(err)
	_ = agent.WriteError(w, code, HumanMessage(err))
}

// HumanMessage is the plain error line, with the login hint for auth errors
// that login can fix.
func HumanMessage(err error) string {
	if code, _ := classify(err); code == CodeAuth && wantsHint(err) {
		return err.Error() + " — " + AuthHint
	}
	return err.Error()
}

func wantsHint(err error) bool {
	var ce *msgraph.ConsentError
	if errors.As(err, &ce) {
		return false // login cannot fix a missing admin consent
	}
	var ae *AuthError
	return !errors.As(err, &ae) || !ae.NoHint
}

// ExitCode maps err: 2=auth, 3=invalid_argument, 4=not_found, 5=throttled,
// 6=network/timeout, 7=forbidden, 8=not_allowed, 1=other.
func ExitCode(err error) int {
	_, n := classify(err)
	return n
}

func classify(err error) (string, int) {
	var ae *AuthError
	var arg *ArgError
	var te *msgraph.TokenError
	switch {
	case guard.IsNotAllowed(err) || rawapi.IsBlocked(err):
		return CodeNotAllowed, 8
	case errors.Is(err, configsrc.ErrReadOnly):
		return CodeInvalidArgument, 3
	case errors.As(err, &ae), errors.As(err, &te), errors.Is(err, msgraph.ErrNoToken):
		return CodeAuth, 2
	case errors.As(err, &arg):
		return CodeInvalidArgument, 3
	}
	switch msgraph.KindOf(err) {
	case msgraph.KindAuth:
		return CodeAuth, 2
	case msgraph.KindInvalidArgument:
		return CodeInvalidArgument, 3
	case msgraph.KindNotFound:
		return CodeNotFound, 4
	case msgraph.KindThrottled:
		return CodeThrottled, 5
	case msgraph.KindForbidden:
		return CodeForbidden, 7
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return CodeTimeout, 6
	}
	var ne net.Error
	if errors.As(err, &ne) {
		if ne.Timeout() {
			return CodeTimeout, 6
		}
		return CodeNetwork, 6
	}
	return CodeError, 1
}
