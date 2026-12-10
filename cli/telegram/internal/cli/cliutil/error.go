// @author Seok Kyun. Choi.
// @since 2026-12-10
package cliutil

import (
	"context"
	"errors"
	"io"
	"net"

	"github.com/hive-ao/go-platform-cli/cli/telegram/internal/config"
	"github.com/hive-ao/go-platform-cli/pkg/agent"
	"github.com/hive-ao/go-platform-cli/pkg/configsrc"
	"github.com/hive-ao/go-platform-cli/pkg/guard"
	"github.com/hive-ao/go-platform-cli/pkg/rawapi"
	"github.com/hive-ao/go-platform-cli/pkg/telegram"
)

// 에이전트 봉투의 error.code 문자열.
const (
	CodeError           = "error"
	CodeUsage           = "usage"
	CodeNotAllowed      = guard.Code // "not_allowed"
	CodeUnauthorized    = "unauthorized"
	CodeForbidden       = "forbidden"
	CodeNotFound        = "not_found"
	CodeInvalidArgument = "invalid_argument"
	CodeNetwork         = "network"
	CodeTimeout         = "timeout"
	CodeRateLimited     = "rate_limited"
)

// PrintAgentError는 err를 docs/design.md의 JSON 오류 봉투로 쓴다.
func PrintAgentError(w io.Writer, err error) {
	code, _ := classify(err)
	_ = agent.WriteError(w, code, err.Error())
}

// ExitCode는 종료 코드다: 2=사용법·막힌 명령, 3=401·403·로그인 안 됨, 4=404, 5=입력 오류·없는
// 프로필, 6=network·timeout, 7=속도 제한(flood wait), 1=그 밖.
func ExitCode(err error) int {
	_, exit := classify(err)
	return exit
}

func classify(err error) (code string, exit int) {
	var profileErr *config.ProfileError
	switch {
	case errors.As(err, &profileErr):
		return CodeInvalidArgument, 5
	case guard.IsNotAllowed(err), rawapi.IsBlocked(err):
		return CodeNotAllowed, 2
	case errors.Is(err, configsrc.ErrReadOnly):
		return CodeUsage, 2
	case errors.Is(err, telegram.ErrNotLoggedIn):
		return CodeUnauthorized, 3
	case telegram.IsFloodWait(err):
		return CodeRateLimited, 7
	}
	var ae *telegram.APIError
	if errors.As(err, &ae) {
		switch ae.Code {
		case 401:
			return CodeUnauthorized, 3
		case 403:
			return CodeForbidden, 3
		case 404:
			return CodeNotFound, 4
		case 400:
			return CodeInvalidArgument, 5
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
