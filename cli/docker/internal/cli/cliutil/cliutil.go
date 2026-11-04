// @author Seok Kyun. Choi.
// @since 2026-11-04

// Package cliutil holds docker-cli's agent-mode detection, error
// classification, guard and confirmation helpers.
package cliutil

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/hive-ao/go-platform-cli/pkg/agent"
	"github.com/hive-ao/go-platform-cli/pkg/guard"

	"github.com/hive-ao/go-platform-cli/cli/docker/internal/runner"
)

// BinName is this CLI's name in the shared allow file (pkg/guard).
const BinName = "docker-cli"

// Error codes reported in the agent-mode error envelope (docs/design.md
// 「출력 계약」).
const (
	CodeUsage      = "usage"
	CodeNotFound   = string(runner.KindNotFound)
	CodeDocker     = string(runner.KindDocker)
	CodeDaemon     = string(runner.KindDaemon)
	CodeNotAllowed = guard.Code
)

// UsageError marks a command-line mistake docker-cli finds itself (a name
// starting with "-", a missing "--" before a command …).
type UsageError struct{ Msg string }

func (e *UsageError) Error() string { return e.Msg }

// Usagef returns a *UsageError.
func Usagef(format string, a ...any) error {
	return &UsageError{Msg: fmt.Sprintf(format, a...)}
}

// guardFileError marks an allow file that exists but cannot be read — the
// command stays closed, so it reports not_allowed too.
type guardFileError struct{ err error }

func (e *guardFileError) Error() string { return e.err.Error() }
func (e *guardFileError) Unwrap() error { return e.err }

// AgentMode reports whether --agent was given.
func AgentMode(cmd *cobra.Command) bool {
	v, _ := cmd.Flags().GetBool("agent")
	return v
}

// JSONMode reports whether --json was given.
func JSONMode(cmd *cobra.Command) bool {
	v, _ := cmd.Flags().GetBool("json")
	return v
}

// ResolveAgentMode looks for --agent in raw command-line args, for errors
// Cobra raises before any command runs (unknown flag, wrong arg count).
func ResolveAgentMode(args []string) bool {
	fs := pflag.NewFlagSet("docker-cli-agent-detect", pflag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.ParseErrorsAllowlist.UnknownFlags = true
	agentMode := fs.Bool("agent", false, "")
	if err := fs.Parse(args); err != nil {
		for _, a := range args {
			if a == "--" {
				break
			}
			if a == "--agent" {
				return true
			}
		}
		return false
	}
	return *agentMode
}

// PrintAgentError writes err to w as the JSON error envelope.
func PrintAgentError(w io.Writer, err error) {
	code, _ := classify(err)
	_ = agent.WriteError(w, code, err.Error())
}

// ErrorCode returns the error.code reported for err.
func ErrorCode(err error) string {
	code, _ := classify(err)
	return code
}

// ExitCode maps err to the process exit code: docker=1, not_allowed=2,
// usage=3, not_found=4, daemon=6.
func ExitCode(err error) int {
	_, exit := classify(err)
	return exit
}

func classify(err error) (string, int) {
	var gf *guardFileError
	if guard.IsNotAllowed(err) || errors.As(err, &gf) {
		return CodeNotAllowed, 2
	}
	var re *runner.Error
	if errors.As(err, &re) {
		switch re.Kind {
		case runner.KindDaemon:
			return CodeDaemon, 6
		case runner.KindNotFound:
			return CodeNotFound, 4
		}
		return CodeDocker, 1
	}
	return CodeUsage, 3
}

// Guard keeps an irreversible command closed unless a person allowed it in
// ~/.config/hive-cli/allow.yaml (pkg/guard). Call it first in RunE. flag names
// the irreversible flag of cmd when that is what is guarded.
func Guard(cmd *cobra.Command, reason string, flag ...string) error {
	err := guard.Check(BinName, guard.Op(cmd.CommandPath(), flag...), reason)
	if err != nil && !guard.IsNotAllowed(err) {
		return &guardFileError{err: err}
	}
	return err
}

// Confirm asks y/N on stderr unless --yes or --agent was given. It reports
// whether to go on.
func Confirm(cmd *cobra.Command, prompt string) (bool, error) {
	if yes, _ := cmd.Flags().GetBool("yes"); yes || AgentMode(cmd) {
		return true, nil
	}
	if _, err := fmt.Fprintf(cmd.ErrOrStderr(), "%s [y/N] ", prompt); err != nil {
		return false, err
	}
	line, err := bufio.NewReader(cmd.InOrStdin()).ReadString('\n')
	if err != nil && err != io.EOF {
		return false, fmt.Errorf("입력을 읽을 수 없습니다: %w", err)
	}
	answer := strings.ToLower(strings.TrimSpace(line))
	return answer == "y" || answer == "yes", nil
}
