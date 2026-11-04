// @author Seok Kyun. Choi.
// @since 2026-11-04
package cliutil

import (
	"context"
	"errors"
	"io"

	"github.com/hive-ao/go-platform-cli/pkg/agent"
	"github.com/hive-ao/go-platform-cli/pkg/guard"
	"github.com/hive-ao/go-platform-cli/pkg/sqlite"
)

// Error codes reported in the agent-mode error envelope (docs/design.md
// 「출력 계약」).
const (
	CodeBlocked  = "blocked"
	CodeNotFound = "not_found"
	CodeQuery    = "query"
	// CodeUsage covers command-line mistakes Cobra reports itself, such as a
	// missing --db or an unknown flag.
	CodeUsage = "usage"
)

// NotFoundError reports something sqlite-cli looked for and did not find
// other than the database file (schema --table).
type NotFoundError struct {
	Message string
}

// Error implements the error interface.
func (e *NotFoundError) Error() string { return e.Message }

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

// ExitCode maps err to the process exit code: blocked=2, not_found=4,
// everything else 1.
func ExitCode(err error) int {
	_, exit := classify(err)
	return exit
}

func classify(err error) (code string, exit int) {
	// A deleting statement closed by the allow list reports "blocked" like
	// any other guard refusal (the same contract as mariadb-cli); only the
	// message tells how a person opens it.
	if guard.IsNotAllowed(err) {
		return CodeBlocked, 2
	}
	var blocked *sqlite.BlockedError
	if errors.As(err, &blocked) {
		return CodeBlocked, 2
	}
	var missing *sqlite.NotFoundError
	if errors.As(err, &missing) {
		return CodeNotFound, 4
	}
	var nf *NotFoundError
	if errors.As(err, &nf) {
		return CodeNotFound, 4
	}
	var apiErr *sqlite.APIError
	if errors.As(err, &apiErr) || errors.Is(err, context.DeadlineExceeded) {
		return CodeQuery, 1
	}
	return CodeUsage, 1
}
