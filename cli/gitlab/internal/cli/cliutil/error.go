// @author Seok Kyun. Choi.
// @since 2026-07-02
package cliutil

import (
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"

	"github.com/xanzy/go-gitlab"

	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
)

type errorEnvelope struct {
	Status string      `json:"status"`
	Error  errorDetail `json:"error"`
}

type errorDetail struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// PrintAgentError writes err to w as the JSON error envelope documented in
// docs/design.md.
func PrintAgentError(w io.Writer, err error) {
	code, _ := classify(err)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	_ = enc.Encode(errorEnvelope{Status: "error", Error: errorDetail{Code: code, Message: FormatError(err)}})
}

// tokenLocationHint tells the user where to put a token once they have
// one — the one piece api.ExplainAPIError can't know, since it's this
// CLI's own config file path, not a GitLab API fact.
const tokenLocationHint = "발급한 토큰은 ~/.gitlab-cli/config.yaml의 default.token(또는 GITLAB_CLI_TOKEN 환경변수)에 설정하세요."

// FormatError returns err's message, enriched with actionable setup
// guidance when it's a 401/403 from the GitLab API. Both the plain-text
// stderr path and PrintAgentError funnel through this so the guidance
// appears everywhere an error can surface, not just in a doc a human has
// to go find. The "what scope do I need" part comes from
// api.ExplainAPIError (pkg/gitlab/error.go) — that's GitLab API knowledge
// the SDK owns, not something this CLI should duplicate — so gitlab-mcp
// (which just forwards this CLI's --agent error message) picks up the
// same guidance without any change on its side.
func FormatError(err error) string {
	hint := api.ExplainAPIError(err)
	if hint == "" {
		return err.Error()
	}
	return err.Error() + " — " + hint + " " + tokenLocationHint
}

// ExitCode maps err to the exit code scheme documented in docs/design.md:
// 2=401, 3=403, 4=404, 5=422 또는 존재하지 않는 프로필 지정, 6=network/timeout, 1=everything else.
func ExitCode(err error) int {
	_, exit := classify(err)
	return exit
}

// classify returns the HTTP status code to report in the JSON error
// envelope (0 if err did not originate from a GitLab API response) and the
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

// httpStatusCode extracts the GitLab API HTTP status code from err, or 0 if
// err did not originate from a GitLab API response.
func httpStatusCode(err error) int {
	var errResp *gitlab.ErrorResponse
	if errors.As(err, &errResp) && errResp.Response != nil {
		return errResp.Response.StatusCode
	}
	return 0
}
