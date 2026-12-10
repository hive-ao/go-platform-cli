// @author Seok Kyun. Choi.
// @since 2026-12-10
package cliutil

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"

	"github.com/hive-ao/go-platform-cli/pkg/agent"
	"github.com/hive-ao/go-platform-cli/pkg/configsrc"
	"github.com/hive-ao/go-platform-cli/pkg/guard"
	"github.com/hive-ao/go-platform-cli/pkg/notion"
	"github.com/hive-ao/go-platform-cli/pkg/rawapi"
)

// --agent 오류 봉투의 코드.
const (
	CodeAuth            = "auth"
	CodeNotFound        = "not_found"
	CodeQuota           = "quota"
	CodeInvalidArgument = "invalid_argument"
	CodeTimeout         = "timeout"
	CodeNetwork         = "network"
	CodeNotAllowed      = guard.Code
	CodeError           = "error"
)

// ArgError는 잘못된 입력·설정이다.
type ArgError struct{ Err error }

// Error는 error 인터페이스다.
func (e *ArgError) Error() string { return e.Err.Error() }

// Unwrap은 감싼 오류다.
func (e *ArgError) Unwrap() error { return e.Err }

// AuthError는 토큰이 없다는 뜻이다(서버가 401을 준 것과 같은 auth 코드).
type AuthError struct{ Err error }

// Error는 error 인터페이스다.
func (e *AuthError) Error() string { return e.Err.Error() }

// Unwrap은 감싼 오류다.
func (e *AuthError) Unwrap() error { return e.Err }

// PrintAgentError는 err를 --agent JSON 오류 봉투로 쓴다.
func PrintAgentError(w io.Writer, err error) {
	code, _ := classify(err)
	_ = agent.WriteError(w, code, err.Error())
}

// ExitCode는 err를 종료 코드로 바꾼다: 2=auth, 3=invalid_argument, 4=not_found,
// 5=quota, 6=network·timeout, 7=not_allowed, 1=그 밖.
func ExitCode(err error) int {
	_, exit := classify(err)
	return exit
}

func classify(err error) (code string, exitCode int) {
	if errors.Is(err, configsrc.ErrReadOnly) {
		return CodeInvalidArgument, 2
	}
	if guard.IsNotAllowed(err) || rawapi.IsBlocked(err) {
		return CodeNotAllowed, 7
	}
	var argErr *ArgError
	var authErr *AuthError
	var apiErr *notion.APIError
	switch {
	case errors.As(err, &argErr):
		return CodeInvalidArgument, 3
	case errors.As(err, &authErr):
		return CodeAuth, 2
	case errors.As(err, &apiErr):
		switch apiErr.StatusCode {
		case http.StatusUnauthorized, http.StatusForbidden:
			return CodeAuth, 2
		case http.StatusNotFound:
			return CodeNotFound, 4
		case http.StatusTooManyRequests:
			return CodeQuota, 5
		case http.StatusBadRequest, http.StatusUnprocessableEntity:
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
