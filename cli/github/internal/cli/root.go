// @author Seok Kyun. Choi.
// @since 2026-07-12
package cli

import (
	"fmt"
	"os"

	"github.com/hive-ao/go-platform-cli/cli/github/internal/cli/apicmd"
	"github.com/hive-ao/go-platform-cli/cli/github/internal/cli/auth"
	"github.com/hive-ao/go-platform-cli/cli/github/internal/cli/release"
	"github.com/hive-ao/go-platform-cli/cli/github/internal/cli/secret"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/github/internal/cli/actions"
	"github.com/hive-ao/go-platform-cli/cli/github/internal/cli/cliutil"
	clicfg "github.com/hive-ao/go-platform-cli/cli/github/internal/cli/config"
	"github.com/hive-ao/go-platform-cli/cli/github/internal/cli/credential"
	"github.com/hive-ao/go-platform-cli/cli/github/internal/cli/file"
	"github.com/hive-ao/go-platform-cli/cli/github/internal/cli/issue"
	"github.com/hive-ao/go-platform-cli/cli/github/internal/cli/label"
	"github.com/hive-ao/go-platform-cli/cli/github/internal/cli/pr"
	"github.com/hive-ao/go-platform-cli/cli/github/internal/cli/repo"
	"github.com/hive-ao/go-platform-cli/cli/github/internal/cli/run"
	"github.com/hive-ao/go-platform-cli/cli/github/internal/cli/variable"
	"github.com/hive-ao/go-platform-cli/cli/github/internal/cli/webhook"
	"github.com/hive-ao/go-platform-cli/cli/github/internal/cli/workflow"
)

// Execute runs the root command and returns the process exit code. On
// error it prints the JSON error envelope (AI 에이전트 모드) or plain text,
// matching whichever agent-mode resolution the failed command itself would
// have used — see cliutil.ResolveAgentMode.
func Execute() int {
	agentMode := cliutil.ResolveAgentMode(os.Args[1:])

	err := newRootCmd().Execute()
	if err == nil {
		return 0
	}

	if agentMode {
		cliutil.PrintAgentError(os.Stderr, err)
	} else {
		fmt.Fprintln(os.Stderr, err)
	}

	return cliutil.ExitCode(err)
}

func newRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:           "github-cli",
		SilenceUsage:  true,
		SilenceErrors: true,
		Short:         "GitHub 저장소·이슈·PR·라벨을 관리하는 CLI",
		Long: `github-cli는 GitHub(github.com·GitHub Enterprise Server)를 대상으로 저장소, 이슈, Pull Request,
라벨, 댓글, 코드리뷰를 터미널에서 관리하는 CLI다.

설정은 --config 플래그로 지정하거나 기본값 ~/.github-cli/config.yaml을 사용하며,
CLI 플래그 > 환경변수(GITHUB_CLI_*) > config.yaml 순으로 병합된다.
계정(토큰)·GitHub Enterprise 호스트가 여럿이면 profiles.<이름>에 나눠 두고
--profile(또는 GITHUB_CLI_PROFILE, default.profile)로 고른다.

--agent 플래그를 주면 확인 프롬프트 없이 JSON으로 결과를 출력해
n8n, Claude Code 같은 자동화 도구에서 호출하기 적합하다.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	cmd.PersistentFlags().String("config", "", "설정 파일 경로 (기본값: ~/.github-cli/config.yaml)")
	cmd.PersistentFlags().String("profile", "", "연결 프로필 이름 (기본값: GITHUB_CLI_PROFILE → default.profile → default)")
	cmd.PersistentFlags().String("token", "", "접근 토큰 (config·로그인 토큰 오버라이드)")
	cmd.PersistentFlags().String("repo", "", "저장소(owner/repo 형식, issue/pr/label/webhook 커맨드에서 사용)")
	cmd.PersistentFlags().Bool("json", false, "JSON 형식으로 출력")
	cmd.PersistentFlags().Bool("yaml", false, "YAML 형식으로 출력")
	cmd.PersistentFlags().Bool("no-color", false, "컬러 출력 비활성화")
	cmd.PersistentFlags().Bool("agent", false, "AI 에이전트 모드 (프롬프트 없음, JSON 출력)")
	cmd.PersistentFlags().Bool("debug", false, "HTTP 요청/응답 디버그 출력")

	cmd.AddCommand(clicfg.NewCommand())
	cmd.AddCommand(auth.NewCommand())
	cmd.AddCommand(repo.NewCommand())
	cmd.AddCommand(issue.NewCommand())
	cmd.AddCommand(pr.NewCommand())
	cmd.AddCommand(label.NewCommand())
	cmd.AddCommand(webhook.NewCommand())
	cmd.AddCommand(file.NewCommand())
	cmd.AddCommand(workflow.NewCommand())
	cmd.AddCommand(run.NewCommand())
	cmd.AddCommand(variable.NewCommand())
	cmd.AddCommand(actions.NewCommand())
	cmd.AddCommand(release.NewCommand())
	cmd.AddCommand(secret.NewCommand())
	cmd.AddCommand(apicmd.NewCommand())
	cmd.AddCommand(credential.NewCommand())

	return cmd
}
