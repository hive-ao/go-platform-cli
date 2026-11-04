// @author Seok Kyun. Choi.
// @since 2026-10-22
package cliutil

import (
	"context"
	"errors"
	"io"
	"net"

	"github.com/hive-ao/go-platform-cli/pkg/guard"

	"github.com/hive-ao/go-platform-cli/pkg/agent"

	"github.com/hive-ao/go-platform-cli/pkg/mariadb"

	"github.com/hive-ao/go-platform-cli/cli/mariadb/internal/config"
)

// Error codes reported in the agent-mode error envelope (docs/design.md
// 「출력 계약」).
const (
	CodeBlocked = "blocked"
	CodeConfig  = "config"
	CodeNetwork = "network"
	CodeQuery   = "query"
	// CodeUsage covers command-line mistakes Cobra reports itself, such as a
	// missing --sql or an unknown flag.
	CodeUsage = "usage"
)

// ConnectError marks a failure to reach or log in to the server, as opposed
// to the server rejecting the statement. Commands wrap the error from
// connecting in it so that ExitCode reports network.
type ConnectError struct {
	Err error
}

// Error implements the error interface.
func (e *ConnectError) Error() string {
	return e.Err.Error()
}

// Unwrap allows errors.Is/errors.As to reach the underlying cause.
func (e *ConnectError) Unwrap() error {
	return e.Err
}

// PrintAgentError writes err to w as the JSON error envelope.
func PrintAgentError(w io.Writer, err error) {
	code, _ := classify(err)
	_ = agent.WriteError(w, code, err.Error(), agent.Compact())
}

// ErrorCode returns the error.code reported for err.
func ErrorCode(err error) string {
	code, _ := classify(err)
	return code
}

// ExitCode maps err to the process exit code: blocked=2, network=6,
// everything else 1.
func ExitCode(err error) int {
	_, exit := classify(err)
	return exit
}

func classify(err error) (code string, exit int) {
	// A deleting statement closed by the allow list keeps mariadb-cli's
	// "blocked" contract (the hive mariadb-sql node reads it); only the message
	// tells how a person opens it.
	if guard.IsNotAllowed(err) {
		return CodeBlocked, 2
	}
	var blocked *mariadb.BlockedError
	if errors.As(err, &blocked) {
		return CodeBlocked, 2
	}
	var missing *config.MissingError
	if errors.As(err, &missing) {
		return CodeConfig, 1
	}
	var connErr *ConnectError
	if errors.As(err, &connErr) {
		return CodeNetwork, 6
	}
	var netErr net.Error
	if errors.As(err, &netErr) || errors.Is(err, context.DeadlineExceeded) {
		return CodeNetwork, 6
	}
	var apiErr *mariadb.APIError
	if errors.As(err, &apiErr) {
		return CodeQuery, 1
	}
	return CodeUsage, 1
}
