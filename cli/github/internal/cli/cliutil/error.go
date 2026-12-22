// @author Seok Kyun. Choi.
// @since 2026-07-12
package cliutil

import (
	"errors"
	"io"
	"net"
	"net/http"

	"github.com/hive-ao/go-platform-cli/pkg/agent"

	"github.com/google/go-github/v69/github"

	"github.com/hive-ao/go-platform-cli/cli/github/internal/config"
	"github.com/hive-ao/go-platform-cli/pkg/oauthlogin"
)

// PrintAgentError writes err to w as the JSON error envelope documented in
// docs/design.md.
func PrintAgentError(w io.Writer, err error) {
	code, _ := classify(err)
	_ = agent.WriteError(w, code, err.Error())
}

// ExitCode maps err to the exit code scheme documented in docs/design.md:
// 2=401 또는 로그인 토큰 없음·만료, 3=403, 4=404, 5=422·존재하지 않는 프로필·설정 입력 오류,
// 6=network/timeout, 1=everything else.
func ExitCode(err error) int {
	_, exit := classify(err)
	return exit
}

// classify returns the HTTP status code to report in the JSON error
// envelope (0 if err did not originate from a GitHub API response) and the
// corresponding process exit code.
func classify(err error) (httpCode, exitCode int) {
	var profileErr *config.ProfileError
	if errors.As(err, &profileErr) {
		return http.StatusBadRequest, 5
	}

	var (
		authErr  *config.AuthError
		inputErr *config.InputError
		oauthErr *oauthlogin.Error
	)
	switch {
	case errors.As(err, &inputErr):
		return http.StatusBadRequest, 5
	case errors.As(err, &authErr) && !isNetwork(err), errors.As(err, &oauthErr), errors.Is(err, oauthlogin.ErrNoToken):
		return http.StatusUnauthorized, 2
	}

	status := httpStatusCode(err)

	switch status {
	case http.StatusUnauthorized:
		return status, 2
	case http.StatusForbidden:
		return status, 3
	case http.StatusNotFound:
		return status, 4
	case http.StatusUnprocessableEntity:
		return status, 5
	}

	if isNetwork(err) {
		return status, 6
	}

	if status != 0 {
		return status, 1
	}
	return 1, 1
}

func isNetwork(err error) bool {
	var netErr net.Error
	return errors.As(err, &netErr)
}

// httpStatusCode extracts the GitHub API HTTP status code from err, or 0 if
// err did not originate from a GitHub API response.
func httpStatusCode(err error) int {
	var errResp *github.ErrorResponse
	if errors.As(err, &errResp) && errResp.Response != nil {
		return errResp.Response.StatusCode
	}
	return 0
}
