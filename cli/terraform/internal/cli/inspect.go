// @author Seok Kyun. Choi.
// @since 2026-11-04
package cli

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/pkg/agent"

	"github.com/hive-ao/go-platform-cli/cli/terraform/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/terraform/internal/runner"
	"github.com/hive-ao/go-platform-cli/cli/terraform/internal/tfjson"
)

const showSensitiveUsage = "민감 값을 가리지 않고 그대로 보인다 (기본: \"" + tfjson.Redacted + "\"로 가림)"

func newShowCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "show [계획 파일|상태 파일]",
		Short: "상태 또는 저장한 계획 보기 (terraform show)",
		Long: `상태(인자 없음) 또는 저장한 계획·상태 파일(--dir 기준 경로)을 보여 준다.

--agent·--json이면 terraform show -json을 돌려준다. terraform은 JSON에 민감 값을 그대로 쓰므로
terraform이 sensitive로 표시한 값(sensitive_values·*_sensitive·sensitive 출력·변수)은 가린다.
--show-sensitive면 가리지 않는다. 사람용 출력은 terraform이 이미 가린다.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			r, err := cliutil.Runner(cmd)
			if err != nil {
				return err
			}
			spec := runner.Spec{Sub: []string{"show"}, Args: args}
			if !cliutil.Structured(cmd) {
				_, err := stream(cmd, r, spec)
				return err
			}
			v, err := showJSON(cmd, r, spec)
			if err != nil {
				return err
			}
			return cliutil.WriteResult(cmd, v, nil)
		},
	}
	cmd.Flags().Bool("show-sensitive", false, showSensitiveUsage)
	return cmd
}

// showJSON runs show -json and redacts it unless --show-sensitive.
func showJSON(cmd *cobra.Command, r *runner.Runner, spec runner.Spec) (any, error) {
	spec.JSON = true
	res, err := capture(cmd, r, spec)
	if err != nil {
		return nil, err
	}
	v, err := tfjson.Decode(res.Stdout)
	if err != nil {
		return nil, &cliutil.TerraformError{Command: "show", Message: err.Error()}
	}
	if show, _ := cmd.Flags().GetBool("show-sensitive"); !show {
		v = tfjson.Redact(v)
	}
	return v, nil
}

// outputTable renders outputs for a person.
type outputTable []tfjson.Output

func (t outputTable) Header() []string { return []string{"NAME", "TYPE", "SENSITIVE", "VALUE"} }

func (t outputTable) Rows() [][]string {
	rows := make([][]string, len(t))
	for i, o := range t {
		rows[i] = []string{o.Name, compact(o.Type), fmt.Sprint(o.Sensitive), compact(o.Value)}
	}
	return rows
}

// compact renders a JSON value on one line; a string as itself.
func compact(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprint(v)
	}
	return string(b)
}

func newOutputCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "output [이름]",
		Short: "루트 모듈 출력값 (terraform output -json) — 민감 값은 가림",
		Long: `루트 모듈 출력값을 보여 준다. 늘 terraform output -json으로 읽는다.

sensitive 출력은 값을 "` + tfjson.Redacted + `"로 가리고 redacted: true를 붙인다. --show-sensitive면 그대로 보인다.
이름을 주면 그 출력 하나 — 사람용으로는 값만(문자열은 따옴표 없이) 쓴다.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			r, err := cliutil.Runner(cmd)
			if err != nil {
				return err
			}
			res, err := capture(cmd, r, runner.Spec{Sub: []string{"output"}, JSON: true})
			if err != nil {
				return err
			}
			show, _ := cmd.Flags().GetBool("show-sensitive")
			outs, err := tfjson.ParseOutputs(res.Stdout, show)
			if err != nil {
				return &cliutil.TerraformError{Command: "output", Message: err.Error()}
			}
			if len(args) == 0 {
				if cliutil.Structured(cmd) {
					return cliutil.WriteResult(cmd, outs, &agent.Meta{Total: len(outs)})
				}
				return cliutil.WriteResult(cmd, outputTable(outs), nil)
			}
			for _, o := range outs {
				if o.Name == args[0] {
					if cliutil.Structured(cmd) {
						return cliutil.WriteResult(cmd, o, nil)
					}
					return cliutil.WriteResult(cmd, compact(o.Value), nil)
				}
			}
			return &cliutil.TerraformError{Command: "output", ExitCode: 1, Message: fmt.Sprintf("출력 %q가 없습니다 — terraform-cli output으로 이름을 확인하세요", args[0])}
		},
	}
	cmd.Flags().Bool("show-sensitive", false, showSensitiveUsage)
	return cmd
}
