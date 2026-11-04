// @author Seok Kyun. Choi.
// @since 2026-11-04
package cliutil

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/hive-ao/go-platform-cli/pkg/agent"
	"github.com/hive-ao/go-platform-cli/pkg/guard"

	"github.com/hive-ao/go-platform-cli/cli/terraform/internal/runner"
	"github.com/hive-ao/go-platform-cli/cli/terraform/internal/tfjson"
)

// Error codes reported in the agent-mode error envelope (docs/design.md
// 「출력 계약」).
const (
	CodeUsage      = "usage"
	CodeTerraform  = "terraform"
	CodeNotFound   = "not_found"
	CodeNotAllowed = guard.Code
)

// Exit codes per error code.
const (
	ExitTerraform  = 1
	ExitUsage      = 2
	ExitNotAllowed = 3
	ExitNotFound   = 4
)

// UsageError is a command-line mistake terraform-cli catches itself.
type UsageError struct{ Message string }

func (e *UsageError) Error() string { return e.Message }

// Usagef returns a *UsageError.
func Usagef(format string, a ...any) error {
	return &UsageError{Message: fmt.Sprintf(format, a...)}
}

// TerraformError reports that terraform exited non-zero (or printed output
// terraform-cli could not read).
type TerraformError struct {
	// Command is the terraform subcommand path, e.g. "plan" or "state show".
	Command string
	// ExitCode is terraform's own exit code (0 when terraform succeeded but its
	// output was unusable).
	ExitCode int
	// Message is the one-line explanation; built from Diagnostics or Stderr
	// when empty.
	Message     string
	Diagnostics []tfjson.Diagnostic
	// Stderr is terraform's stderr, used for the message when there are no
	// error diagnostics.
	Stderr string
	// Output is extra text for the agent envelope (fmt's diff).
	Output string
}

func (e *TerraformError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	head := fmt.Sprintf("terraform %s가 종료 코드 %d로 끝났습니다", e.Command, e.ExitCode)
	var parts []string
	for _, d := range tfjson.Errors(e.Diagnostics) {
		s := d.Summary
		if d.Detail != "" {
			s += ": " + d.Detail
		}
		if d.Filename != "" {
			s += fmt.Sprintf(" (%s:%d)", d.Filename, d.Line)
		}
		parts = append(parts, s)
	}
	if len(parts) == 0 {
		if s := strings.TrimSpace(e.Stderr); s != "" {
			parts = append(parts, tail(s, 2000))
		}
	}
	if len(parts) == 0 {
		return head
	}
	return head + ": " + strings.Join(parts, "; ")
}

func tail(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return "…" + s[len(s)-n:]
}

// notAllowed wraps any error from guard.Check — a closed command, or an allow
// file that cannot be read (nothing opens then either).
type notAllowed struct{ err error }

func (e *notAllowed) Error() string { return e.err.Error() }
func (e *notAllowed) Unwrap() error { return e.err }

// ErrorCode returns the error.code reported for err.
func ErrorCode(err error) string {
	code, _ := classify(err)
	return code
}

// ExitCode maps err to the process exit code.
func ExitCode(err error) int {
	_, exit := classify(err)
	return exit
}

func classify(err error) (string, int) {
	var na *notAllowed
	var nf *runner.NotFoundError
	var tf *TerraformError
	switch {
	case guard.IsNotAllowed(err), errors.As(err, &na):
		return CodeNotAllowed, ExitNotAllowed
	case errors.As(err, &nf):
		return CodeNotFound, ExitNotFound
	case errors.As(err, &tf):
		return CodeTerraform, ExitTerraform
	}
	// Cobra's own errors (unknown flag, wrong argument count) and UsageError.
	return CodeUsage, ExitUsage
}

type errorEnvelope struct {
	Status string      `json:"status"`
	Error  errorDetail `json:"error"`
}

// errorDetail is pkg/agent's {code,message} plus terraform's details — the
// common fields keep the shared envelope shape.
type errorDetail struct {
	Code        string              `json:"code"`
	Message     string              `json:"message"`
	ExitCode    *int                `json:"exit_code,omitempty"`
	Diagnostics []tfjson.Diagnostic `json:"diagnostics,omitempty"`
	Output      string              `json:"output,omitempty"`
}

// PrintAgentError writes err to w as the JSON error envelope. A terraform
// failure also carries terraform's exit code, its diagnostics and extra output.
func PrintAgentError(w io.Writer, err error) {
	code, _ := classify(err)
	var tf *TerraformError
	if !errors.As(err, &tf) {
		_ = agent.WriteError(w, code, err.Error())
		return
	}
	exit := tf.ExitCode
	_ = agent.Encode(w, errorEnvelope{Status: "error", Error: errorDetail{
		Code: code, Message: err.Error(), ExitCode: &exit, Diagnostics: tf.Diagnostics, Output: tf.Output,
	}})
}
