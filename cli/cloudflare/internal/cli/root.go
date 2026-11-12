// @author Seok Kyun. Choi.
// @since 2026-10-09
package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/cloudflare/internal/cli/apicmd"
	"github.com/hive-ao/go-platform-cli/cli/cloudflare/internal/cli/cliutil"
	configcmd "github.com/hive-ao/go-platform-cli/cli/cloudflare/internal/cli/config"
	"github.com/hive-ao/go-platform-cli/cli/cloudflare/internal/cli/dns"
	"github.com/hive-ao/go-platform-cli/cli/cloudflare/internal/cli/pages"
	"github.com/hive-ao/go-platform-cli/cli/cloudflare/internal/cli/worker"
	"github.com/hive-ao/go-platform-cli/cli/cloudflare/internal/cli/zone"
)

// Execute runs the root command and returns the process exit code. On
// error it prints the JSON error envelope (AI 에이전트 모드) or plain text.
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
		Use:           "cloudflare-cli",
		SilenceUsage:  true,
		SilenceErrors: true,
		Short:         "Cloudflare 존·DNS·Workers·Pages를 조회하는 CLI",
		Long: `cloudflare-cli는 go-integrations-sdk/pkg/cloudflare 위에 얹은 CLI로, 존·DNS 레코드·
Workers 스크립트·Pages 프로젝트/배포를 터미널에서 조회하고 DNS 레코드를 추가한다.

수정·삭제 기능은 제공하지 않는다. DNS 레코드 추가도 같은 타입·이름이 이미 있으면 만들지 않는다.

인증은 API 토큰이며 프로필로 나눈다(--profile, 기본 "default"). 토큰은 설정 파일
~/.cloudflare-cli/config.yaml(권한 600) 또는 CLOUDFLARE_CLI_API_TOKEN 환경변수에서 읽고 출력·로그에 남기지 않는다.

--agent 플래그를 주면 항상 JSON으로 결과를 출력해 n8n, Claude Code 같은 자동화 도구에서 호출하기 적합하다.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	cmd.PersistentFlags().String("config", "", "설정 파일 경로 (기본값: ~/.cloudflare-cli/config.yaml)")
	cmd.PersistentFlags().String("profile", "", "사용할 프로필 (기본값: default.profile 또는 \"default\")")
	cmd.PersistentFlags().Bool("json", false, "JSON 형식으로 출력")
	cmd.PersistentFlags().Bool("yaml", false, "YAML 형식으로 출력")
	cmd.PersistentFlags().Bool("no-color", false, "컬러 출력 비활성화")
	cmd.PersistentFlags().Bool("agent", false, "AI 에이전트 모드 (항상 JSON 출력)")

	cmd.AddCommand(apicmd.NewCommand())
	cmd.AddCommand(configcmd.NewCommand())
	cmd.AddCommand(zone.NewCommand())
	cmd.AddCommand(dns.NewCommand())
	cmd.AddCommand(worker.NewCommand())
	cmd.AddCommand(pages.NewCommand())

	return cmd
}
