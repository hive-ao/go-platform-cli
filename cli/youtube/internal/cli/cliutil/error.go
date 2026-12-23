// @author Seok Kyun. Choi.
// @since 2026-10-09
package cliutil

import (
	"context"
	"errors"
	"io"
	"net"

	"github.com/hive-ao/go-platform-cli/pkg/agent"

	"golang.org/x/oauth2"

	"github.com/hive-ao/go-integrations-sdk/pkg/youtube"

	"github.com/hive-ao/go-platform-cli/pkg/configsrc"
	"github.com/hive-ao/go-platform-cli/pkg/oauthlogin"
)

// Error codes reported in the agent-mode JSON error envelope.
const (
	CodeAuth            = "auth"
	CodeQuota           = "quota"
	CodeNotFound        = "not_found"
	CodeInvalidArgument = "invalid_argument"
	CodeForbidden       = "forbidden"
	CodeTimeout         = "timeout"
	CodeNetwork         = "network"
	CodeError           = "error"
)

// AuthHint is appended to every auth error so the user (or an agent relaying
// to the user) knows the one command that fixes it.
const AuthHint = "터미널에서 `youtube-cli auth login`을 실행하세요 (OAuth 클라이언트 준비는 README 참고)"

// AuthError marks a failure to obtain or load credentials: no client_secret
// file, no stored token, or a token Google no longer accepts.
type AuthError struct {
	Err error
	// NoHint omits AuthHint when the message already says what to do
	// (login would not help, e.g. the client file is missing).
	NoHint bool
}

// Error implements the error interface.
func (e *AuthError) Error() string { return e.Err.Error() }

// Unwrap returns the wrapped error.
func (e *AuthError) Unwrap() error { return e.Err }

// ArgError marks invalid user input (bad flag value, missing file, ...).
type ArgError struct{ Err error }

// Error implements the error interface.
func (e *ArgError) Error() string { return e.Err.Error() }

// Unwrap returns the wrapped error.
func (e *ArgError) Unwrap() error { return e.Err }

// PrintAgentError writes err to w as the JSON error envelope documented in
// README.md. An auth error carries the login hint.
func PrintAgentError(w io.Writer, err error) {
	code, _ := classify(err)
	msg := err.Error()
	if code == CodeAuth && wantsHint(err) {
		msg += " — " + AuthHint
	}
	_ = agent.WriteError(w, code, msg)
}

// HumanMessage is the plain-text error line, with the login hint for auth errors.
func HumanMessage(err error) string {
	if code, _ := classify(err); code == CodeAuth && wantsHint(err) {
		return err.Error() + " — " + AuthHint
	}
	return err.Error()
}

func wantsHint(err error) bool {
	var authErr *AuthError
	var cloudErr *oauthlogin.CloudError
	return !errors.As(err, &cloudErr) && (!errors.As(err, &authErr) || !authErr.NoHint)
}

// ExitCode maps err to the process exit code: 2=auth, 3=invalid_argument,
// 4=not_found, 5=quota, 6=network/timeout, 7=forbidden, 1=everything else.
func ExitCode(err error) int {
	_, exit := classify(err)
	return exit
}

// classify reports a semantic error code and the process exit code. YouTube
// API errors use youtube.KindOf (quota is told apart from other 403s by the
// API's reason); a net.Error is "timeout" when it reports Timeout() and
// "network" otherwise.
func classify(err error) (code string, exitCode int) {
	if errors.Is(err, configsrc.ErrReadOnly) {
		return CodeInvalidArgument, 2
	}
	var authErr *AuthError
	var argErr *ArgError
	var retrieveErr *oauth2.RetrieveError
	var cloudErr *oauthlogin.CloudError

	switch {
	case errors.As(err, &cloudErr):
		return cloudErr.Class()
	case errors.As(err, &authErr), errors.As(err, &retrieveErr):
		return CodeAuth, 2
	case errors.As(err, &argErr):
		return CodeInvalidArgument, 3
	}

	switch youtube.KindOf(err) {
	case youtube.KindAuth:
		return CodeAuth, 2
	case youtube.KindInvalidArgument:
		return CodeInvalidArgument, 3
	case youtube.KindNotFound:
		return CodeNotFound, 4
	case youtube.KindQuota:
		return CodeQuota, 5
	case youtube.KindForbidden:
		return CodeForbidden, 7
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
