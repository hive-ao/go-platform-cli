// @author Seok Kyun. Choi.
// @since 2026-10-10
package cliutil

import (
	"errors"
	"io"

	"github.com/hive-ao/go-platform-cli/pkg/agent"

	"github.com/spf13/cobra"
)

// Error codes reported in the agent-mode JSON error envelope.
const (
	CodeInvalidArgument = "invalid_argument"
	CodeNotFound        = "not_found"
	CodeError           = "error"
)

// ArgError marks invalid user input (bad --limit, not a git repository,
// unknown base ref, ...).
type ArgError struct{ Err error }

// Error implements the error interface.
func (e *ArgError) Error() string { return e.Err.Error() }

// Unwrap returns the wrapped error.
func (e *ArgError) Unwrap() error { return e.Err }

// NotFoundError marks a missing coverage report.
type NotFoundError struct{ Err error }

// Error implements the error interface.
func (e *NotFoundError) Error() string { return e.Err.Error() }

// Unwrap returns the wrapped error.
func (e *NotFoundError) Unwrap() error { return e.Err }

// AddFlags registers the global --agent and --json flags on cmd.
func AddFlags(cmd *cobra.Command) {
	cmd.PersistentFlags().Bool("agent", false, "AI 에이전트 모드 (JSON 봉투 {\"status\":\"ok\"|\"error\"}로 출력)")
	cmd.PersistentFlags().Bool("json", false, "JSON으로 출력")
}

// ResolveAgent reports whether args contain --agent. It is used for errors
// raised before cobra has parsed the flags (e.g. an unknown flag).
func ResolveAgent(args []string) bool {
	for _, a := range args {
		if a == "--agent" || a == "--agent=true" {
			return true
		}
	}
	return false
}

// Encode writes v as indented JSON without HTML escaping.
//
// quality-cli's envelopes keep their own shape ({"status":"ok",…} as a map,
// keys in alphabetical order) — only the encoding is shared.
func Encode(w io.Writer, v any) error { return agent.Encode(w, v) }

// WriteAgentResult writes data in the {"status":"ok","data":...} envelope.
func WriteAgentResult(w io.Writer, data any) error {
	return Encode(w, map[string]any{"status": "ok", "data": data})
}

// PrintAgentError writes err in the {"status":"error","error":{code,message}} envelope.
func PrintAgentError(w io.Writer, err error) {
	code, _ := classify(err)
	_ = Encode(w, map[string]any{
		"status": "error",
		"error":  map[string]string{"code": code, "message": err.Error()},
	})
}

// ExitCode maps err to the process exit code: 3=invalid_argument,
// 4=not_found, 1=everything else.
func ExitCode(err error) int {
	_, exit := classify(err)
	return exit
}

func classify(err error) (code string, exitCode int) {
	var argErr *ArgError
	var nfErr *NotFoundError
	switch {
	case errors.As(err, &argErr):
		return CodeInvalidArgument, 3
	case errors.As(err, &nfErr):
		return CodeNotFound, 4
	}
	return CodeError, 1
}
