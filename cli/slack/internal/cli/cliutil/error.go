// @author Seok Kyun. Choi.
// @since 2026-08-23
package cliutil

import (
	"context"
	"errors"
	"io"
	"net"

	"github.com/hive-ao/go-platform-cli/pkg/agent"

	"github.com/hive-ao/go-platform-cli/cli/slack/internal/config"

	"github.com/hive-ao/go-platform-cli/pkg/configsrc"
)

// PrintAgentError writes err to w as the JSON error envelope documented in
// docs/design.md.
func PrintAgentError(w io.Writer, err error) {
	code, _ := classify(err)
	_ = agent.WriteError(w, code, err.Error())
}

// ExitCode maps err to the exit code scheme documented in docs/design.md:
// 5=존재하지 않는 프로필 지정, 6=network/timeout, 1=everything else (including Slack's own {"ok":false}
// API errors, e.g. rate limiting or an invalid channel — those come back as
// plain errors from slack-go, not net.Error).
func ExitCode(err error) int {
	_, exit := classify(err)
	return exit
}

// classify reports a semantic error code and the corresponding process
// exit code, splitting "timeout" from "network" by net.Error.Timeout() —
// see go-kafka-cli's cliutil/error.go for why a refused/reset connection
// (net.Error but not a timeout) must not be reported as "timeout". An
// unknown --profile is an input error: "invalid_argument", exit 5.
func classify(err error) (code string, exitCode int) {
	if errors.Is(err, configsrc.ErrReadOnly) {
		return "invalid_argument", 2
	}
	var profileErr *config.ProfileError
	if errors.As(err, &profileErr) {
		return "invalid_argument", 5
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
