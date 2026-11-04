// @author Seok Kyun. Choi.
// @since 2026-11-04
package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/pkg/agent"

	"github.com/hive-ao/go-platform-cli/cli/terraform/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/terraform/internal/runner"
	"github.com/hive-ao/go-platform-cli/cli/terraform/internal/tfjson"
)

func newStateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "state",
		Short: "상태 조회(list·show)와 상태 고치기(rm·mv·push·replace-provider — 기본으로 막힘)",
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}
	cmd.AddCommand(newStateListCmd(), newStateShowCmd(), newStateRmCmd(), newStateMvCmd(), newStatePushCmd(), newStateReplaceProviderCmd())
	return cmd
}

func newStateListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list [주소…]",
		Short: "상태의 리소스 주소 목록 (terraform state list)",
		RunE: func(cmd *cobra.Command, args []string) error {
			var a []string
			if id, _ := cmd.Flags().GetString("id"); id != "" {
				a = append(a, "-id="+id)
			}
			spec := runner.Spec{Sub: []string{"state", "list"}, Args: append(a, args...)}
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
			addrs := tfjson.Lines(res.Stdout)
			return cliutil.WriteResult(cmd, addrs, &agent.Meta{Total: len(addrs)})
		},
	}
	cmd.Flags().String("id", "", "이 id를 가진 리소스만 (-id)")
	return cmd
}

func newStateShowCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "show <주소>",
		Short: "상태의 리소스 하나 (terraform state show)",
		Long: `상태의 리소스 하나를 보여 준다. 사람용은 terraform state show 그대로다.

--agent·--json이면 terraform show -json에서 그 주소의 리소스를 찾아 돌려준다(민감 값은 가림,
--show-sensitive면 그대로). 없으면 terraform 오류.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			r, err := cliutil.Runner(cmd)
			if err != nil {
				return err
			}
			if !cliutil.Structured(cmd) {
				_, err := stream(cmd, r, runner.Spec{Sub: []string{"state", "show"}, Args: args})
				return err
			}
			v, err := showJSON(cmd, r, runner.Spec{Sub: []string{"show"}})
			if err != nil {
				return err
			}
			res := tfjson.FindResource(v, args[0])
			if res == nil {
				return &cliutil.TerraformError{Command: "state show", ExitCode: 1, Message: fmt.Sprintf("상태에 %s가 없습니다 — terraform-cli state list로 주소를 확인하세요", args[0])}
			}
			return cliutil.WriteResult(cmd, res, nil)
		},
	}
	cmd.Flags().Bool("show-sensitive", false, showSensitiveUsage)
	return cmd
}

// guarded runs an irreversible text-output command: guard (unless dryRun),
// confirm, then terraform.
func guarded(cmd *cobra.Command, reason, prompt string, dryRun bool, spec runner.Spec, fill func(*opResult), guardFlags ...string) error {
	if !dryRun {
		if err := cliutil.Guard(cmd, reason); err != nil {
			return err
		}
		for _, f := range guardFlags {
			if err := cliutil.Guard(cmd, reason, f); err != nil {
				return err
			}
		}
		ok, err := cliutil.Confirm(cmd, prompt)
		if err != nil || !ok {
			return err
		}
	}
	return runText(cmd, spec, fill)
}

func newStateRmCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "rm <주소…>",
		Short: "상태에서 리소스를 뺀다 (terraform state rm) — 기본으로 막힘, --dry-run은 열림",
		Long: `상태에서 리소스를 빼 terraform이 더는 관리하지 않게 한다(인프라는 남는다). 다시 넣으려면 import해야 해
기본으로 막혀 있다. 사람이 ~/.config/hive-cli/allow.yaml의 terraform-cli 목록에 "state rm"을 넣어야 열린다.
--dry-run은 무엇이 빠질지만 보여 줘 막지 않는다. 열려도 확인 프롬프트가 있다(--yes·--agent면 생략).`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			dry, _ := cmd.Flags().GetBool("dry-run")
			a := []string{}
			if dry {
				a = append(a, "-dry-run")
			}
			return guarded(cmd, "리소스가 상태에서 빠져 terraform이 더는 관리하지 않는다(다시 넣으려면 import)",
				fmt.Sprintf("상태에서 %s를 빼시겠습니까?", strings.Join(args, ", ")), dry,
				runner.Spec{Sub: []string{"state", "rm"}, Args: append(a, args...)},
				func(o *opResult) { o.Address, o.DryRun = strings.Join(args, " "), dry })
		},
	}
	cmd.Flags().Bool("dry-run", false, "빠질 리소스만 보여 준다 (-dry-run, 막지 않음)")
	cliutil.AddYesFlag(cmd)
	return cmd
}

func newStateMvCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "mv <원래 주소> <새 주소>",
		Short: "상태의 리소스 주소를 바꾼다 (terraform state mv) — 기본으로 막힘, --dry-run은 열림",
		Long: `상태의 리소스 주소를 바꾼다. 설정과 맞지 않게 옮기면 다음 apply가 지우고 다시 만들어 기본으로 막혀 있다
(설정의 moved 블록이 되돌릴 수 있는 길이다). 사람이 allow.yaml의 terraform-cli 목록에 "state mv"를 넣어야 열린다.
--dry-run은 막지 않는다. 열려도 확인 프롬프트가 있다(--yes·--agent면 생략).`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			dry, _ := cmd.Flags().GetBool("dry-run")
			a := []string{}
			if dry {
				a = append(a, "-dry-run")
			}
			return guarded(cmd, "설정과 맞지 않게 옮기면 다음 apply가 리소스를 지우고 다시 만든다",
				fmt.Sprintf("상태에서 %s를 %s로 옮기시겠습니까?", args[0], args[1]), dry,
				runner.Spec{Sub: []string{"state", "mv"}, Args: append(a, args...)},
				func(o *opResult) { o.Address, o.DryRun = args[0]+" -> "+args[1], dry })
		},
	}
	cmd.Flags().Bool("dry-run", false, "옮길 리소스만 보여 준다 (-dry-run, 막지 않음)")
	cliutil.AddYesFlag(cmd)
	return cmd
}

func newStatePushCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "push <상태 파일>",
		Short: "로컬 상태 파일로 원격 상태를 덮어쓴다 (terraform state push) — 기본으로 막힘",
		Long: `로컬 상태 파일로 원격 상태를 덮어쓴다. 기본으로 막혀 있다 — allow.yaml의 terraform-cli 목록에 "state push".
--force(계보·일련번호 검사 생략)는 "state push --force"도 있어야 한다. 열려도 확인 프롬프트가 있다.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			force, _ := cmd.Flags().GetBool("force")
			a := []string{}
			var flags []string
			if force {
				a = append(a, "-force")
				flags = append(flags, "force")
			}
			return guarded(cmd, "원격 상태를 덮어써 그 사이 다른 apply가 남긴 상태가 사라질 수 있다",
				fmt.Sprintf("%s로 원격 상태를 덮어쓰시겠습니까? (되돌릴 수 없습니다)", args[0]), false,
				runner.Spec{Sub: []string{"state", "push"}, Args: append(a, args...)}, nil, flags...)
		},
	}
	cmd.Flags().Bool("force", false, "계보·일련번호 검사 없이 덮어쓴다 (-force, 따로 허용 필요)")
	cliutil.AddYesFlag(cmd)
	return cmd
}

func newStateReplaceProviderCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "replace-provider <원래 공급자> <새 공급자>",
		Short: "상태의 공급자 주소를 바꾼다 (terraform state replace-provider) — 기본으로 막힘",
		Long: `상태에 기록된 공급자 주소를 바꾼다. 기본으로 막혀 있다 — allow.yaml의 terraform-cli 목록에
"state replace-provider". 확인은 terraform-cli가 하고 terraform에는 -auto-approve를 넘긴다.`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return guarded(cmd, "상태의 공급자 주소가 바뀐다",
				fmt.Sprintf("상태의 공급자 %s를 %s로 바꾸시겠습니까?", args[0], args[1]), false,
				runner.Spec{Sub: []string{"state", "replace-provider"}, Args: append([]string{"-auto-approve"}, args...)}, nil)
		},
	}
	cliutil.AddYesFlag(cmd)
	return cmd
}

func newImportCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "import <주소> <id>",
		Short: "기존 인프라를 상태에 넣는다 (terraform import) — 기본으로 막힘",
		Long: `기존 인프라를 상태에 넣는다. 그 뒤로 apply·destroy의 대상이 되어 기본으로 막혀 있다 —
allow.yaml의 terraform-cli 목록에 "import". 설정의 import 블록 + plan·apply가 검토할 수 있는 길이다.
열려도 확인 프롬프트가 있다(--yes·--agent면 생략).`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return guarded(cmd, "기존 인프라가 상태에 들어가 이후 apply·destroy의 대상이 된다",
				fmt.Sprintf("%s를 %s로 가져오시겠습니까?", args[1], args[0]), false,
				runner.Spec{Sub: []string{"import"}, Input: true, Args: append(varArgs(cmd), args...)},
				func(o *opResult) { o.Address, o.ID = args[0], args[1] })
		},
	}
	addVarFlags(cmd)
	cliutil.AddYesFlag(cmd)
	return cmd
}

func newTaintCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "taint <주소>",
		Short: "다음 apply에서 리소스를 지우고 다시 만들게 표시 (terraform taint) — 기본으로 막힘",
		Long: `리소스를 tainted로 표시해 다음 apply(누가 하든)가 지우고 다시 만들게 한다. 상태를 바로 바꾸고
공유 상태라면 다른 사람의 apply에도 걸려 기본으로 막혀 있다 — allow.yaml의 terraform-cli 목록에 "taint".
같은 일을 검토하며 하려면 plan·apply의 -replace(설정에 replace_triggered_by)를 쓴다.
표시를 지우는 untaint는 막지 않는다.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return guarded(cmd, "다음 apply가 리소스를 지우고 다시 만든다",
				fmt.Sprintf("%s를 다음 apply에서 지우고 다시 만들게 표시하시겠습니까?", args[0]), false,
				runner.Spec{Sub: []string{"taint"}, Args: args},
				func(o *opResult) { o.Address = args[0] })
		},
	}
	cliutil.AddYesFlag(cmd)
	return cmd
}

func newUntaintCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "untaint <주소>",
		Short: "taint 표시를 지운다 (terraform untaint) — 다시 만드는 것을 취소할 뿐이라 막지 않는다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runText(cmd, runner.Spec{Sub: []string{"untaint"}, Args: args},
				func(o *opResult) { o.Address = args[0] })
		},
	}
}

func newForceUnlockCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "force-unlock <잠금 ID>",
		Short: "상태 잠금을 강제로 푼다 (terraform force-unlock) — 기본으로 막힘",
		Long: `상태 잠금을 강제로 푼다. 다른 사람이 실행 중인 작업의 잠금이면 상태가 깨질 수 있어 기본으로 막혀 있다 —
allow.yaml의 terraform-cli 목록에 "force-unlock". 확인은 terraform-cli가 하고 terraform에는 -force를 넘긴다.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return guarded(cmd, "다른 사람이 실행 중인 작업의 잠금이면 상태가 깨질 수 있다",
				fmt.Sprintf("잠금 %s를 강제로 푸시겠습니까? (실행 중인 작업이 없는지 확인하세요)", args[0]), false,
				runner.Spec{Sub: []string{"force-unlock"}, Args: append([]string{"-force"}, args...)},
				func(o *opResult) { o.ID = args[0] })
		},
	}
	cliutil.AddYesFlag(cmd)
	return cmd
}
