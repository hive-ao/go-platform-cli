// @author Seok Kyun. Choi.
// @since 2026-07-19
package cliutil

import (
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"

	"github.com/hive-ao/go-platform-cli/cli/grafana/internal/config"
	"github.com/hive-ao/go-integrations-sdk/pkg/grafana"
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
	_ = enc.Encode(errorEnvelope{Status: "error", Error: errorDetail{Code: code, Message: err.Error()}})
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
