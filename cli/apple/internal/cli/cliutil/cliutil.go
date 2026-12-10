// @author Seok Kyun. Choi.
// @since 2026-12-10

// Package cliutil holds apple-cli's agent-mode detection, error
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

	"github.com/hive-ao/go-platform-cli/cli/apple/internal/osa"
)

// BinName is this CLI's name in the shared allow file (pkg/guard).
const BinName = "apple-cli"

// Error codes reported in the agent-mode error envelope (docs/design.md
// 「출력 계약」).
const (
	CodeUsage      = "usage"
	CodeNotFound   = string(osa.KindNotFound)
	CodeOSA        = string(osa.KindOSA)
	CodePermission = string(osa.KindPermission)
	CodeApp        = string(osa.KindApp)
	CodeMacOnly    = string(osa.KindMacOnly)
	CodeNotAllowed = guard.Code
)

// UsageError marks a command-line mistake apple-cli finds itself (a bad date, a
// negative limit, a path outside iCloud Drive …).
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
	fs := pflag.NewFlagSet("apple-cli-agent-detect", pflag.ContinueOnError)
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

// ExitCode maps err to the process exit code: osascript=1, not_allowed=2,
// usage=3, not_found=4, permission=5, mac_only=6, app=7.
func ExitCode(err error) int {
	_, exit := classify(err)
	return exit
}

func classify(err error) (string, int) {
	var gf *guardFileError
	if guard.IsNotAllowed(err) || errors.As(err, &gf) {
		return CodeNotAllowed, 2
	}
	var re *osa.Error
	if errors.As(err, &re) {
		switch re.Kind {
		case osa.KindPermission:
			return CodePermission, 5
		case osa.KindMacOnly:
			return CodeMacOnly, 6
		case osa.KindApp:
			return CodeApp, 7
		case osa.KindNotFound:
			return CodeNotFound, 4
		}
		return CodeOSA, 1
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
