// @author Seok Kyun. Choi.
// @since 2026-07-03
package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/apicmd"
	cachecmd "github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/cache"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/cliutil"
	clicfg "github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/config"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/drive"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/member"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/messenger"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/milestone"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/organization"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/post"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/project"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/tag"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/wiki"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/workflow"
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
		Use:           "dooray-cli",
		SilenceUsage:  true,
		SilenceErrors: true,
		Short:         "두레이 프로젝트·업무·위키·드라이브·메신저·회원을 관리하는 CLI",
		Long: `dooray-cli는 Dooray REST API를 대상으로 프로젝트·태그·업무(포스트)·댓글·
위키·드라이브·메신저·회원·조직을 터미널에서 조회·등록·수정하는 CLI다.

설정은 --config 플래그로 지정하거나 기본값 ~/.config/dooray-cli/config.yaml을 사용하며,
CLI 플래그 > 환경변수(DOORAY_CLI_*) > config.yaml 순으로 병합된다.

--agent 플래그를 주면 확인 프롬프트 없이 JSON으로 결과를 출력해
n8n, Claude Code 같은 자동화 도구에서 호출하기 적합하다.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	cmd.PersistentFlags().String("config", "", "설정 파일 경로 (기본값: ~/.config/dooray-cli/config.yaml)")
	cmd.PersistentFlags().String("profile", "", "연결 프로필 이름 (기본값: DOORAY_CLI_PROFILE → dooray.profile → default)")
	cmd.PersistentFlags().String("host", "", "Dooray API 호스트 (config 오버라이드)")
	cmd.PersistentFlags().String("token", "", "API 토큰 (config 오버라이드)")
	cmd.PersistentFlags().String("registry", "", "레지스트리 파일 경로 (config 오버라이드)")
	cmd.PersistentFlags().String("project", "", "대상 프로젝트 코드 또는 ID")
	cmd.PersistentFlags().Bool("json", false, "JSON 형식으로 출력")
	cmd.PersistentFlags().Bool("yaml", false, "YAML 형식으로 출력")
	cmd.PersistentFlags().Bool("agent", false, "AI 에이전트 모드 (프롬프트 없음, JSON 출력)")
	cmd.PersistentFlags().Bool("refresh", false, "프로젝트/위키 캐시를 무시하고 강제로 다시 조회 후 캐시 갱신")

	cmd.AddCommand(apicmd.NewCommand())
	cmd.AddCommand(clicfg.NewCommand())
	cmd.AddCommand(project.NewCommand())
	cmd.AddCommand(tag.NewCommand())
	cmd.AddCommand(workflow.NewCommand())
	cmd.AddCommand(post.NewCommand())
	cmd.AddCommand(wiki.NewCommand())
	cmd.AddCommand(drive.NewCommand())
	cmd.AddCommand(messenger.NewCommand())
	cmd.AddCommand(member.NewCommand())
	cmd.AddCommand(milestone.NewCommand())
	cmd.AddCommand(organization.NewCommand())
	cmd.AddCommand(cachecmd.NewCommand())

	return cmd
}
