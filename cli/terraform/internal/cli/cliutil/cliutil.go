// @author Seok Kyun. Choi.
// @since 2026-11-04

// Package cliutil holds what every terraform-cli command shares: the guard,
// output mode, confirm prompt, runner from flags and error classification.
package cliutil

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/hive-ao/go-platform-cli/pkg/agent"
	"github.com/hive-ao/go-platform-cli/pkg/guard"
	"github.com/hive-ao/go-platform-cli/pkg/output"

	"github.com/hive-ao/go-platform-cli/cli/terraform/internal/runner"
)

// BinName is this CLI's name in the shared allow file (pkg/guard).
const BinName = "terraform-cli"

// Guard keeps an irreversible command closed unless a person allowed its
// command path (plus flag, if given) for terraform-cli in the allow file.
func Guard(cmd *cobra.Command, reason string, flag ...string) error {
	if err := guard.Check(BinName, guard.Op(cmd.CommandPath(), flag...), reason); err != nil {
		return &notAllowed{err: err}
	}
	return nil
}

// AgentMode reports whether --agent was given.
func AgentMode(cmd *cobra.Command) bool {
	v, _ := cmd.Flags().GetBool("agent")
	return v
}

// Structured reports whether the result is JSON (--agent or --json) — then
// terraform runs with -json where it can and its output is parsed.
func Structured(cmd *cobra.Command) bool {
	j, _ := cmd.Flags().GetBool("json")
	return j || AgentMode(cmd)
}

// ResolveAgentMode looks for --agent in raw args, for errors Cobra raises
// before any command runs.
func ResolveAgentMode(args []string) bool {
	fs := pflag.NewFlagSet("terraform-cli-agent-detect", pflag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.ParseErrorsAllowlist.UnknownFlags = true
	v := fs.Bool("agent", false, "")
	if err := fs.Parse(args); err != nil {
		return false
	}
	return *v
}

// WriteResult writes data: the success envelope with --agent, plain JSON with
// --json, otherwise human (a table when data is an output.Tabler).
func WriteResult(cmd *cobra.Command, data any, meta *agent.Meta) error {
	w := cmd.OutOrStdout()
	if AgentMode(cmd) {
		return agent.WriteSuccess(w, data, meta)
	}
	if j, _ := cmd.Flags().GetBool("json"); j {
		return output.Write(w, output.FormatJSON, data)
	}
	return output.WriteHuman(w, data)
}

// Runner resolves the terraform binary (--terraform-bin > TERRAFORM_CLI_BIN >
// PATH) and the working directory (--dir).
func Runner(cmd *cobra.Command) (*runner.Runner, error) {
	binFlag, _ := cmd.Flags().GetString("terraform-bin")
	bin, err := runner.Resolve(binFlag)
	if err != nil {
		return nil, err
	}
	dir, _ := cmd.Flags().GetString("dir")
	return &runner.Runner{Bin: bin, Dir: dir}, nil
}

// Confirm asks before an irreversible command in human mode. It returns true
// without asking when --yes or --agent is given. With --json (no --agent) there
// is no one to show the plan to, so --yes is required.
func Confirm(cmd *cobra.Command, prompt string) (bool, error) {
	if yes, _ := cmd.Flags().GetBool("yes"); yes || AgentMode(cmd) {
		return true, nil
	}
	if j, _ := cmd.Flags().GetBool("json"); j {
		return false, Usagef("--json으로 실행하려면 --yes를 주세요(확인 프롬프트를 띄울 수 없습니다)")
	}
	out := cmd.ErrOrStderr()
	if _, err := fmt.Fprintf(out, "%s [y/N] ", prompt); err != nil {
		return false, err
	}
	line, err := bufio.NewReader(cmd.InOrStdin()).ReadString('\n')
	if err != nil && err != io.EOF {
		return false, fmt.Errorf("입력을 읽을 수 없습니다: %w", err)
	}
	answer := strings.ToLower(strings.TrimSpace(line))
	if answer == "y" || answer == "yes" {
		return true, nil
	}
	fmt.Fprintln(out, "취소했습니다.")
	return false, nil
}

// AddYesFlag adds --yes to a guarded command.
func AddYesFlag(cmd *cobra.Command) {
	cmd.Flags().Bool("yes", false, "확인 프롬프트 건너뜀")
}
