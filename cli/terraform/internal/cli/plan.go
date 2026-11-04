// @author Seok Kyun. Choi.
// @since 2026-11-04
package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/terraform/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/terraform/internal/runner"
	"github.com/hive-ao/go-platform-cli/cli/terraform/internal/tfjson"
)

// planExitNoChanges and planExitChanges are plan -detailed-exitcode's success
// codes; 1 is an error.
const (
	planExitNoChanges = 0
	planExitChanges   = 2
)

// planResult is the structured plan result: the -json stream summary plus
// whether anything would change and where the plan was saved.
type planResult struct {
	*tfjson.Summary
	HasChanges bool   `json:"has_changes"`
	PlanFile   string `json:"plan_file,omitempty"`
}

// applyResult is the structured apply/destroy result.
type applyResult struct {
	// Plan is the plan terraform-cli made and applied (absent when a saved plan
	// file was given).
	Plan *planResult `json:"plan,omitempty"`
	// Applied is false when the plan had no changes, so nothing was applied.
	Applied bool            `json:"applied"`
	Apply   *tfjson.Summary `json:"apply,omitempty"`
}

func newPlanCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "plan",
		Short: "변경 계획 (terraform plan) — 바꾸지 않는다. --destroy도 계획일 뿐이다",
		Long: `변경 계획을 세운다(terraform plan -detailed-exitcode). 인프라·상태를 바꾸지 않아 막지 않는다
(--refresh-only·--destroy도 계획만 세운다).

--agent·--json이면 plan -json 스트림을 읽어 추가·변경·삭제 수, 리소스별 변경, 진단을 돌려준다.
--out으로 계획을 저장하면 terraform-cli apply <파일>로 그 계획 그대로 적용할 수 있다(경로는 --dir 기준).`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			r, err := cliutil.Runner(cmd)
			if err != nil {
				return err
			}
			out, _ := cmd.Flags().GetString("out")
			destroy, _ := cmd.Flags().GetBool("destroy")
			refreshOnly, _ := cmd.Flags().GetBool("refresh-only")
			if destroy && refreshOnly {
				return cliutil.Usagef("--destroy와 --refresh-only는 함께 쓸 수 없습니다")
			}
			spec := planSpec(cmd, out, destroy, refreshOnly)
			if !cliutil.Structured(cmd) {
				_, err := stream(cmd, r, spec, planExitNoChanges, planExitChanges)
				return err
			}
			p, err := capturePlan(cmd, r, spec)
			if err != nil {
				return err
			}
			p.PlanFile = out
			return cliutil.WriteResult(cmd, p, nil)
		},
	}
	cmd.Flags().String("out", "", "계획을 이 파일에 저장 (-out, --dir 기준 경로)")
	cmd.Flags().Bool("destroy", false, "모두 지우는 계획 (-destroy) — 계획만 세운다")
	cmd.Flags().Bool("refresh-only", false, "실제 인프라와 상태의 차이만 (-refresh-only)")
	addVarFlags(cmd)
	addTargetFlag(cmd)
	return cmd
}

func planSpec(cmd *cobra.Command, out string, destroy, refreshOnly bool) runner.Spec {
	a := []string{"-detailed-exitcode"}
	if out != "" {
		a = append(a, "-out="+out)
	}
	if destroy {
		a = append(a, "-destroy")
	}
	if refreshOnly {
		a = append(a, "-refresh-only")
	}
	return runner.Spec{Sub: []string{"plan"}, Input: true, Args: append(a, varArgs(cmd)...)}
}

func capturePlan(cmd *cobra.Command, r *runner.Runner, spec runner.Spec) (*planResult, error) {
	spec.JSON = true
	res, err := capture(cmd, r, spec, planExitNoChanges, planExitChanges)
	if err != nil {
		return nil, err
	}
	return &planResult{Summary: tfjson.ParseStream(res.Stdout), HasChanges: res.ExitCode == planExitChanges}, nil
}

func newApplyCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "apply [계획 파일]",
		Short: "변경 적용 (terraform apply) — 기본으로 막힘, 허용 목록에 있어야 함",
		Long: `인프라를 실제로 만들고 바꾸고 지운다. 되돌릴 수 없어 기본으로 막혀 있다.
사람이 ~/.config/hive-cli/allow.yaml의 terraform-cli 목록에 "apply"를 넣어야 열린다.

계획 파일을 주면(plan --out으로 저장한 것, --dir 기준 경로) 그 계획 그대로 적용한다 — 권장.
주지 않으면 먼저 계획을 임시 파일에 세워 보여 주고, 그 계획만 적용한다(-auto-approve로 새로 계획하지 않는다).
변경이 없으면 적용하지 않는다.

열려도 확인 프롬프트가 있다(--yes·--agent면 생략, --json만 주면 --yes가 필요하다).`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cliutil.Guard(cmd, "인프라를 실제로 만들고 바꾸고 지운다"); err != nil {
				return err
			}
			if len(args) == 1 {
				if changedAny(cmd, "var", "var-file", "target", "replace", "refresh-only") {
					return cliutil.Usagef("계획 파일을 적용할 때는 --var·--var-file·--target·--replace·--refresh-only를 줄 수 없습니다 — 계획을 세울 때 주세요")
				}
				return applySavedPlan(cmd, args[0])
			}
			refreshOnly, _ := cmd.Flags().GetBool("refresh-only")
			return planThenApply(cmd, false, refreshOnly)
		},
	}
	cmd.Flags().Bool("refresh-only", false, "실제 인프라와 상태의 차이만 상태에 반영 (-refresh-only, 계획 파일이 없을 때)")
	addVarFlags(cmd)
	addTargetFlag(cmd)
	cliutil.AddYesFlag(cmd)
	return cmd
}

func newDestroyCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "destroy",
		Short: "관리하는 인프라를 모두 지운다 (terraform destroy) — 기본으로 막힘, 허용 목록에 있어야 함",
		Long: `관리하는 인프라를 모두 지운다. 되돌릴 수 없어 기본으로 막혀 있다.
사람이 ~/.config/hive-cli/allow.yaml의 terraform-cli 목록에 "destroy"를 넣어야 열린다.

먼저 삭제 계획(plan -destroy)을 임시 파일에 세워 보여 주고, 그 계획만 적용한다.
지울 것이 없으면 적용하지 않는다. 삭제 계획만 보려면 terraform-cli plan --destroy(막지 않는다).

열려도 확인 프롬프트가 있다(--yes·--agent면 생략, --json만 주면 --yes가 필요하다).`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cliutil.Guard(cmd, "관리하는 인프라를 모두 지운다"); err != nil {
				return err
			}
			return planThenApply(cmd, true, false)
		},
	}
	addVarFlags(cmd)
	cmd.Flags().StringArray("target", nil, "이 리소스 주소만 대상으로 (-target, 여러 번)")
	cliutil.AddYesFlag(cmd)
	return cmd
}

// applySavedPlan applies a plan file. In human mode it shows the plan
// (terraform show) and asks first.
func applySavedPlan(cmd *cobra.Command, planFile string) error {
	r, err := cliutil.Runner(cmd)
	if err != nil {
		return err
	}
	if !cliutil.Structured(cmd) {
		if yes, _ := cmd.Flags().GetBool("yes"); !yes {
			if _, err := stream(cmd, r, runner.Spec{Sub: []string{"show"}, Args: []string{planFile}}); err != nil {
				return err
			}
		}
	}
	ok, err := cliutil.Confirm(cmd, fmt.Sprintf("계획 파일 %s를 적용하시겠습니까? (되돌릴 수 없습니다)", planFile))
	if err != nil || !ok {
		return err
	}
	return runApply(cmd, r, planFile, nil)
}

// planThenApply plans into a temporary file, shows it, asks, and applies
// exactly that plan — the same thing terraform apply does interactively, but
// without -auto-approve.
func planThenApply(cmd *cobra.Command, destroy, refreshOnly bool) error {
	r, err := cliutil.Runner(cmd)
	if err != nil {
		return err
	}
	// --json without --agent and without --yes cannot ask: fail before planning.
	if j, _ := cmd.Flags().GetBool("json"); j && !cliutil.AgentMode(cmd) {
		if yes, _ := cmd.Flags().GetBool("yes"); !yes {
			_, err := cliutil.Confirm(cmd, "")
			return err
		}
	}

	tmp, err := os.MkdirTemp("", "terraform-cli-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	// Absolute, so -chdir does not move it.
	planFile := filepath.Join(tmp, "plan.tfplan")
	spec := planSpec(cmd, planFile, destroy, refreshOnly)

	var plan *planResult
	if cliutil.Structured(cmd) {
		if plan, err = capturePlan(cmd, r, spec); err != nil {
			return err
		}
	} else {
		res, err := stream(cmd, r, spec, planExitNoChanges, planExitChanges)
		if err != nil {
			return err
		}
		plan = &planResult{HasChanges: res.ExitCode == planExitChanges}
	}

	if !plan.HasChanges {
		if cliutil.Structured(cmd) {
			return cliutil.WriteResult(cmd, applyResult{Plan: plan, Applied: false}, nil)
		}
		fmt.Fprintln(cmd.OutOrStdout(), "변경 사항이 없어 적용하지 않습니다.")
		return nil
	}

	prompt := "위 계획을 적용하시겠습니까? (되돌릴 수 없습니다)"
	if destroy {
		prompt = "위 계획대로 지우시겠습니까? (되돌릴 수 없습니다)"
	}
	ok, err := cliutil.Confirm(cmd, prompt)
	if err != nil || !ok {
		return err
	}
	return runApply(cmd, r, planFile, plan)
}

// runApply applies a saved plan file — terraform does not prompt for a saved
// plan, so no -auto-approve is passed.
func runApply(cmd *cobra.Command, r *runner.Runner, planFile string, plan *planResult) error {
	spec := runner.Spec{Sub: []string{"apply"}, Input: true, Args: []string{planFile}}
	if !cliutil.Structured(cmd) {
		_, err := stream(cmd, r, spec)
		return err
	}
	spec.JSON = true
	res, err := capture(cmd, r, spec)
	if err != nil {
		return err
	}
	return cliutil.WriteResult(cmd, applyResult{Plan: plan, Applied: true, Apply: tfjson.ParseStream(res.Stdout)}, nil)
}
