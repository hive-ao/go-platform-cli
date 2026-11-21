// @author Seok Kyun. Choi.
// @since 2026-08-23
package cliutil

import (
	"context"
	"errors"
	"io"
	"net"

	"github.com/hive-ao/go-platform-cli/pkg/agent"

	"github.com/hive-ao/go-platform-cli/cli/kafka/internal/config"

	"github.com/hive-ao/go-platform-cli/pkg/configsrc"
)

// PrintAgentError writes err to w as the JSON error envelope documented in
// docs/design.md.
func PrintAgentError(w io.Writer, err error) {
	code, _ := classify(err)
	_ = agent.WriteError(w, code, err.Error())
}

// ExitCode maps err to the exit code scheme documented in docs/design.md:
// 5=존재하지 않는 프로필 지정, 6=network/timeout, 1=everything else.
func ExitCode(err error) int {
	_, exit := classify(err)
	return exit
}

// classify reports a semantic error code and the corresponding process
// exit code. A deadline/network error is reported distinctly because
// FetchRecords treats its own timeout as a normal (non-error) stop — a
// timeout surfaced as a CLI error instead means the *connection itself*
// timed out, which is worth telling apart from other Kafka errors.
//
// "timeout" and "network" are split by net.Error.Timeout(): a refused or
// reset connection fails immediately and is not a timeout, even though it
// still implements net.Error (confirmed against a real closed port —
// dialing a refused port surfaces as *net.OpError, which satisfies
// net.Error unconditionally regardless of the actual failure reason).
func classify(err error) (code string, exitCode int) {
	if errors.Is(err, configsrc.ErrReadOnly) {
		return "invalid_argument", 2
	}
	var profileErr *config.ProfileError
	if errors.As(err, &profileErr) {
		return "profile", 5
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return "timeout", 6
	}
	var netErr net.Error
	if errors.As(err, &netErr) {
		if netErr.Timeout() {
			return "timeout", 6
		}
		return "network", 6
	}
	return "error", 1
}
