// @author Seok Kyun. Choi.
// @since 2026-12-10
package cliutil

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"

	"github.com/hive-ao/go-platform-cli/pkg/agent"
	"github.com/hive-ao/go-platform-cli/pkg/google"
	"github.com/hive-ao/go-platform-cli/pkg/guard"
	"github.com/hive-ao/go-platform-cli/pkg/oauthlogin"
	"github.com/hive-ao/go-platform-cli/pkg/rawapi"
)

// BinName은 허용 목록(pkg/guard)에서 이 CLI의 이름이다.
const BinName = "google-cli"

// --agent 오류 봉투의 error.code.
const (
	CodeAuth            = "auth"
	CodeQuota           = "quota"
	CodeNotFound        = "not_found"
	CodeInvalidArgument = "invalid_argument"
	CodeForbidden       = "forbidden"
	CodeTimeout         = "timeout"
	CodeNetwork         = "network"
	CodeAccount         = "account_type"
	CodeProject         = "project_not_approved"
	CodeNotAllowed      = guard.Code
	CodeError           = "error"
)

// AuthHint는 인증 오류에 붙는 한 줄 안내다.
const AuthHint = "터미널에서 `google-cli auth login`을 실행하세요 (OAuth 클라이언트 준비는 README 참고)"

// AccountHint는 챗·킵 API가 계정 종류 때문에 거절당했을 가능성을 알리는 안내다.
const AccountHint = "챗·킵 API는 구글 워크스페이스(회사·학교) 계정에서만 쓸 수 있는 것으로 알려져 있습니다 — 개인(gmail.com) 계정이면 이 명령은 쓸 수 없습니다. 워크스페이스 계정이라면 관리자가 해당 API·앱 접근을 허용했는지, `auth login`에서 그 서비스 범위에 동의했는지 확인하세요"

// AuthError는 자격증명을 얻지 못한 오류다(클라이언트 없음·로그인 안 됨·거절된 토큰).
type AuthError struct {
	Err error
	// NoHint는 메시지가 이미 할 일을 말할 때 AuthHint를 붙이지 않는다.
	NoHint bool
}

func (e *AuthError) Error() string { return e.Err.Error() }
func (e *AuthError) Unwrap() error { return e.Err }

// ArgError는 잘못된 입력(플래그 값·없는 파일)이다.
type ArgError struct{ Err error }

func (e *ArgError) Error() string { return e.Err.Error() }
func (e *ArgError) Unwrap() error { return e.Err }

// ScopeError는 그 서비스에 동의하지 않은 토큰으로 부른 오류다. 갈래는 원 오류(forbidden)를 따른다.
type ScopeError struct {
	Service google.Service
	Err     error
}

func (e *ScopeError) Error() string {
	return fmt.Sprintf("%v — %s 서비스에 동의하지 않았습니다. `google-cli auth login --services %s`로 다시 로그인하세요 (읽기만이면 %s:readonly)", e.Err, e.Service, e.Service, e.Service)
}
func (e *ScopeError) Unwrap() error { return e.Err }

// AccountError는 챗·킵이 계정 종류 때문에 거절됐을 가능성이 있는 오류다. 원 오류는 Unwrap으로 남는다.
type AccountError struct{ Err error }

func (e *AccountError) Error() string { return e.Err.Error() + " — " + AccountHint }
func (e *AccountError) Unwrap() error { return e.Err }

// AdsError는 광고 API 오류에 할 일을 덧붙인다. 갈래는 원 오류를 따른다.
type AdsError struct {
	Hint string
	Err  error
}

func (e *AdsError) Error() string { return e.Err.Error() + " — " + e.Hint }
func (e *AdsError) Unwrap() error { return e.Err }

// 광고 API 오류의 안내.
const (
	adsProjectHint    = "로그인에 쓴 OAuth 클라이언트의 구글 클라우드 프로젝트(하이브 로그인이면 하이브의 프로젝트)가 운영 계정을 부를 접근 등급(Explorer 이상)을 받지 못했습니다. 로그인 문제가 아니며 다시 로그인해도 풀리지 않습니다"
	adsQuotaHint      = "광고 API 하루 한도(프로젝트 전체가 나눠 씁니다)나 요청 속도를 넘었습니다. 로그인 문제가 아닙니다 — 시간을 두고 다시 하세요"
	adsPermissionHint = "이 구글 계정은 그 광고 계정을 볼 수 없습니다. 관리자 계정 아래의 계정이면 --login-customer-id <관리자 계정 ID>를 주세요"
)

// adsProjectCode는 프로젝트 접근 등급이 모자랄 때의 errorCode다.
const adsProjectCode = "CLOUD_PROJECT_NOT_APPROVED_FOR_PRODUCTION"

func wrapAds(err error) error {
	var e *google.APIError
	if !errors.As(err, &e) || e.API != google.Ads {
		return err
	}
	switch {
	case google.AdsHasCode(err, adsProjectCode):
		return &AdsError{Hint: adsProjectHint, Err: err}
	case google.KindOf(err) == google.KindQuota:
		return &AdsError{Hint: adsQuotaHint, Err: err}
	case google.AdsHasCode(err, "USER_PERMISSION_DENIED"):
		return &AdsError{Hint: adsPermissionHint, Err: err}
	}
	return err
}

// NotAllowedError는 허용 목록이 닫은 명령이다(허용 파일을 못 읽은 경우 포함 — 그때도 아무것도 열리지 않는다).
type NotAllowedError struct{ Err error }

func (e *NotAllowedError) Error() string { return e.Err.Error() }
func (e *NotAllowedError) Unwrap() error { return e.Err }

// Args는 형식에서 ArgError를 만든다.
func Args(format string, a ...any) error { return &ArgError{Err: fmt.Errorf(format, a...)} }

// PrintAgentError는 err를 --agent JSON 오류 봉투로 쓴다.
func PrintAgentError(w io.Writer, err error) {
	code, _ := classify(err)
	_ = agent.WriteError(w, code, HumanMessage(err))
}

// HumanMessage는 사람용 오류 줄이다 — 인증 오류에는 로그인 안내가 붙는다.
func HumanMessage(err error) string {
	if code, _ := classify(err); code == CodeAuth && wantsHint(err) {
		return err.Error() + " — " + AuthHint
	}
	return err.Error()
}

func wantsHint(err error) bool {
	var a *AuthError
	var c *oauthlogin.CloudError
	return !errors.As(err, &c) && (!errors.As(err, &a) || !a.NoHint)
}

// ExitCode는 종료 코드다: 2 auth, 3 invalid_argument, 4 not_found, 5 quota, 6 network·timeout,
// 7 forbidden·account_type·project_not_approved, 8 not_allowed, 1 그 밖.
func ExitCode(err error) int {
	_, exit := classify(err)
	return exit
}

func classify(err error) (string, int) {
	var (
		authErr  *AuthError
		argErr   *ArgError
		acctErr  *AccountError
		naErr    *NotAllowedError
		cloudErr *oauthlogin.CloudError
	)
	switch {
	case errors.As(err, &cloudErr):
		return cloudErr.Class()
	case errors.As(err, &naErr), guard.IsNotAllowed(err), rawapi.IsBlocked(err), errors.Is(err, google.ErrAdsReadOnly):
		return CodeNotAllowed, 8
	case errors.As(err, &authErr):
		return CodeAuth, 2
	case errors.As(err, &argErr):
		return CodeInvalidArgument, 3
	case errors.As(err, &acctErr):
		return CodeAccount, 7
	case google.AdsHasCode(err, adsProjectCode):
		return CodeProject, 7
	}
	switch google.KindOf(err) {
	case google.KindAuth:
		return CodeAuth, 2
	case google.KindInvalidArgument:
		return CodeInvalidArgument, 3
	case google.KindNotFound:
		return CodeNotFound, 4
	case google.KindQuota:
		return CodeQuota, 5
	case google.KindForbidden:
		return CodeForbidden, 7
	}
	if errors.Is(err, google.ErrNoToken) {
		return CodeAuth, 2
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
