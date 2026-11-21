// @author Seok Kyun. Choi.
// @since 2026-07-19
package cliutil

import (
	"errors"
	"io"
	"net"
	"net/http"

	"github.com/hive-ao/go-platform-cli/pkg/agent"

	"github.com/hive-ao/go-integrations-sdk/pkg/grafana"
	"github.com/hive-ao/go-platform-cli/cli/grafana/internal/config"

	"github.com/hive-ao/go-platform-cli/pkg/configsrc"
)

// PrintAgentError writes err to w as the JSON error envelope documented in
// docs/design.md.
func PrintAgentError(w io.Writer, err error) {
	code, _ := classify(err)
	_ = agent.WriteError(w, code, err.Error())
}

// ExitCode maps err to the exit code scheme documented in docs/design.md:
// 2=401, 3=403, 4=404, 6=network/timeout, 1=everything else
// (including a missing host/token or an unknown profile, reported as error
// code 400).
func ExitCode(err error) int {
	_, exit := classify(err)
	return exit
}

// classify returns the HTTP status code to report in the JSON error
// envelope (0 if err did not originate from a Grafana API response) and the
// corresponding process exit code.
func classify(err error) (httpCode, exitCode int) {
	if errors.Is(err, configsrc.ErrReadOnly) {
		return http.StatusBadRequest, 2
	}
	var missing *config.MissingError
	if errors.As(err, &missing) {
		return http.StatusBadRequest, 1
	}
	var profileErr *config.ProfileError
	if errors.As(err, &profileErr) {
		return http.StatusBadRequest, 1
	}

	status := httpStatusCode(err)

	switch status {
	case http.StatusUnauthorized:
		return status, 2
	case http.StatusForbidden:
		return status, 3
	case http.StatusNotFound:
		return status, 4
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

// httpStatusCode extracts the Grafana API HTTP status code from err, or 0
// if err did not originate from a Grafana API response.
func httpStatusCode(err error) int {
	var apiErr *grafana.APIError
	if errors.As(err, &apiErr) {
		return apiErr.StatusCode
	}
	return 0
}
