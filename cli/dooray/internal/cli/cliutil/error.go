// @author Seok Kyun. Choi.
// @since 2026-07-03
package cliutil

import (
	"errors"
	"io"
	"net/http"
	"net/url"

	"github.com/hive-ao/go-platform-cli/pkg/agent"
	"github.com/hive-ao/go-platform-cli/pkg/guard"

	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/config"

	"github.com/hive-ao/go-platform-cli/pkg/configsrc"
)

// PrintAgentError writes err to w as the JSON error envelope documented in
// docs/design.md.
func PrintAgentError(w io.Writer, err error) {
	code, _ := classify(err)
	_ = agent.WriteError(w, code, err.Error())
}

// ExitCode maps err to the exit code scheme documented in docs/design.md:
// 2=401, 3=403, 4=404, 5=400 또는 존재하지 않는 프로필 지정, 6=network/timeout, 7=409, 8=429, 1=everything else.
func ExitCode(err error) int {
	_, exit := classify(err)
	return exit
}

// classify returns the HTTP status code to report in the JSON error
// envelope (0 if err did not originate from a Dooray API response) and the
// corresponding process exit code.
func classify(err error) (httpCode, exitCode int) {
	if errors.Is(err, configsrc.ErrReadOnly) {
		return http.StatusBadRequest, 2
	}
	var profileErr *config.ProfileError
	if errors.As(err, &profileErr) {
		return http.StatusBadRequest, 5
	}

	if guard.IsNotAllowed(err) {
		return http.StatusForbidden, 3
	}

	status := httpStatusCode(err)

	switch status {
	case http.StatusBadRequest:
		return status, 5
	case http.StatusUnauthorized:
		return status, 2
	case http.StatusForbidden:
		return status, 3
	case http.StatusNotFound:
		return status, 4
	case http.StatusConflict:
		return status, 7
	case http.StatusTooManyRequests:
		return status, 8
	}

	// *url.Error is what net/http wraps genuine network-level failures in
	// (DNS, connection refused, timeout). The broader net.Error interface
	// is NOT used here: syscall.Errno (e.g. a local file-not-found error
	// from mdparse.Parse) implements Timeout() and so satisfies net.Error
	// too, which would misclassify unrelated local I/O errors as network
	// errors.
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return status, 6
	}

	if status != 0 {
		return status, 1
	}
	return 1, 1
}

// httpStatusCode extracts the Dooray API HTTP status code from err, or 0 if
// err did not originate from a Dooray API response.
func httpStatusCode(err error) int {
	var apiErr *dooray.APIError
	if errors.As(err, &apiErr) {
		return apiErr.StatusCode
	}
	return 0
}
