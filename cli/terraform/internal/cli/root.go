// @author Seok Kyun. Choi.
// @since 2026-11-04

// Package cli builds the terraform-cli command tree.
package cli

import (
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/terraform/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/terraform/internal/runner"
)

// Execute runs the root command with the process arguments and returns the
// exit code.
func Execute() int {
	return Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr)
}

// Run runs the root command with args and returns the exit code. With --agent
// both results and errors go to stdout as JSON; otherwise errors go to stderr
// as one line.
func Run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	cmd := newRootCmd()
	cmd.SetArgs(args)
	cmd.SetIn(stdin)
	cmd.SetOut(stdout)
	cmd.SetErr(stderr)

	err := cmd.Execute()
	if err == nil {
		return 0
	}
	if cliutil.ResolveAgentMode(args) {
		cliutil.PrintAgentError(stdout, err)
	} else {
		fmt.Fprintln(stderr, err)
	}
	return cliutil.ExitCode(err)
}

func newRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:           "terraform-cli",
		SilenceUsage:  true,
		SilenceErrors: true,
		Short:         "설치된 terraform을 감싸 조회·계획은 그대로, 적용·삭제는 허용 목록으로 여는 CLI",
		Long: `terraform-cli는 설치된 terraform을 감싼다. 하위 명령마다 terraform을 -no-color로,
받는 명령(init·plan·apply·import)에는 -input=false로 부르고 TF_INPUT=0을 둔다 — 입력을 기다리지 않는다.

  terraform-cli --dir infra plan --out tfplan     # 계획(-chdir=infra)
  terraform-cli --dir infra apply tfplan          # 저장한 계획 적용(허용 목록 필요)
  terraform-cli --dir infra output --agent        # 출력값 JSON(민감 값은 가림)

되돌릴 수 없는 명령(apply·destroy·import·taint·force-unlock·state rm/mv/push/replace-provider·
workspace delete)은 기본으로 막혀 있다. 사람이 ~/.config/hive-cli/allow.yaml의 terraform-cli 목록에
명령 경로(예: "apply")를 넣어야 열린다. 열려도 확인 프롬프트가 있다(--yes·--agent면 생략).

terraform 실행 파일: --terraform-bin > TERRAFORM_CLI_BIN 환경변수 > PATH의 terraform.

--agent를 주면 terraform을 -json으로 불러 결과와 오류를 JSON 봉투로 stdout에 쓴다.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	cmd.PersistentFlags().String("dir", "", "terraform 작업 디렉터리 (-chdir로 넘김, 기본: 현재 디렉터리)")
	cmd.PersistentFlags().String("terraform-bin", "", "terraform 실행 파일 (기본: "+runner.EnvBin+" → PATH의 terraform)")
	cmd.PersistentFlags().Bool("agent", false, "AI 에이전트 모드 (프롬프트 없음, 결과·오류를 JSON 봉투로 stdout에 출력)")
	cmd.PersistentFlags().Bool("json", false, "결과를 JSON으로 출력 (--agent면 늘 JSON 봉투)")

	cmd.AddCommand(
		newVersionCmd(),
		newInitCmd(),
		newValidateCmd(),
		newFmtCmd(),
		newPlanCmd(),
		newApplyCmd(),
		newDestroyCmd(),
		newShowCmd(),
		newOutputCmd(),
		newStateCmd(),
		newProvidersCmd(),
		newGraphCmd(),
		newWorkspaceCmd(),
		newImportCmd(),
		newTaintCmd(),
		newUntaintCmd(),
		newForceUnlockCmd(),
	)
	return cmd
}
