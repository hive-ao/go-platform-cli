// @author Seok Kyun. Choi.
// @since 2026-11-04
package cli

import (
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/terraform/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/terraform/internal/runner"
	"github.com/hive-ao/go-platform-cli/cli/terraform/internal/tfjson"
)

// capture runs spec and keeps its output. An exit code outside okExits (0 when
// none are given) is a *cliutil.TerraformError; for a -json stream its error
// diagnostics become the message.
func capture(cmd *cobra.Command, r *runner.Runner, spec runner.Spec, okExits ...int) (*runner.Result, error) {
	res, err := r.Capture(cmd.Context(), spec)
	if err != nil {
		return nil, err
	}
	if !exitOK(res.ExitCode, okExits) {
		tfErr := &cliutil.TerraformError{Command: subName(spec), ExitCode: res.ExitCode, Stderr: string(res.Stderr)}
		if spec.JSON {
			s := tfjson.ParseStream(res.Stdout)
			tfErr.Diagnostics = s.Diagnostics
			if len(s.Other) > 0 && strings.TrimSpace(tfErr.Stderr) == "" {
				tfErr.Stderr = strings.Join(s.Other, "\n")
			}
		}
		return res, tfErr
	}
	return res, nil
}

// stream runs spec with terraform's output going to the terminal (human mode).
// terraform already printed its errors there, so the error says only which
// command ended with which code.
func stream(cmd *cobra.Command, r *runner.Runner, spec runner.Spec, okExits ...int) (*runner.Result, error) {
	res, err := r.Stream(cmd.Context(), spec, cmd.OutOrStdout(), cmd.ErrOrStderr())
	if err != nil {
		return nil, err
	}
	if !exitOK(res.ExitCode, okExits) {
		return res, &cliutil.TerraformError{Command: subName(spec), ExitCode: res.ExitCode}
	}
	return res, nil
}

func exitOK(code int, okExits []int) bool {
	if len(okExits) == 0 {
		return code == 0
	}
	return slices.Contains(okExits, code)
}

func subName(spec runner.Spec) string {
	return strings.Join(spec.Sub, " ")
}

// opResult is the structured result of a command whose terraform output is
// plain text (init, import, state rm, workspace new …).
type opResult struct {
	Command   string `json:"command"`
	Address   string `json:"address,omitempty"`
	ID        string `json:"id,omitempty"`
	Workspace string `json:"workspace,omitempty"`
	DryRun    bool   `json:"dry_run,omitempty"`
	Output    string `json:"output"`
}

// runText runs a text-output command: streamed in human mode, captured into
// opResult (filled by fill) with --json/--agent.
func runText(cmd *cobra.Command, spec runner.Spec, fill func(*opResult)) error {
	r, err := cliutil.Runner(cmd)
	if err != nil {
		return err
	}
	if !cliutil.Structured(cmd) {
		_, err := stream(cmd, r, spec)
		return err
	}
	res, err := capture(cmd, r, spec)
	if err != nil {
		return err
	}
	out := opResult{Command: subName(spec), Output: strings.TrimRight(string(res.Stdout), "\n")}
	if fill != nil {
		fill(&out)
	}
	return cliutil.WriteResult(cmd, out, nil)
}

// addVarFlags adds --var and --var-file (repeatable).
func addVarFlags(cmd *cobra.Command) {
	cmd.Flags().StringArray("var", nil, "입력 변수 이름=값 (-var, 여러 번)")
	cmd.Flags().StringArray("var-file", nil, "변수 파일 (-var-file, 여러 번, --dir 기준 경로)")
}

// addTargetFlag adds --target and --replace (repeatable).
func addTargetFlag(cmd *cobra.Command) {
	cmd.Flags().StringArray("target", nil, "이 리소스 주소만 대상으로 (-target, 여러 번)")
	cmd.Flags().StringArray("replace", nil, "이 리소스를 지우고 다시 만드는 계획 (-replace, 여러 번)")
}

// varArgs turns --var/--var-file/--target/--replace into terraform flags.
func varArgs(cmd *cobra.Command) []string {
	var out []string
	for _, f := range []string{"var", "var-file", "target", "replace"} {
		if cmd.Flags().Lookup(f) == nil {
			continue
		}
		vals, _ := cmd.Flags().GetStringArray(f)
		for _, v := range vals {
			out = append(out, "-"+f+"="+v)
		}
	}
	return out
}

// changedAny reports whether any of the named flags was set.
func changedAny(cmd *cobra.Command, names ...string) bool {
	for _, n := range names {
		if cmd.Flags().Changed(n) {
			return true
		}
	}
	return false
}
