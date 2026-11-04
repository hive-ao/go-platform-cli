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
)

// PrintAgentError writes err to w as the JSON error envelope documented in
// docs/design.md.
func PrintAgentError(w io.Writer, err error) {
	code, _ := classify(err)
	_ = agent.WriteError(w, code, err.Error())
}

// ExitCode maps err to the exit code scheme documented in docs/design.md:
// 2=401, 3=403, 4=404, 5=422 또는 존재하지 않는 프로필 지정, 6=network/timeout, 1=everything else.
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

	var netErr net.Error
	if errors.As(err, &netErr) {
		return status, 6
	}

	if status != 0 {
		return status, 1
	}
	return 1, 1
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
