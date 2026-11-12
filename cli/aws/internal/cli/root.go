// @author Seok Kyun. Choi.
// @since 2026-10-09
package cli

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/aws/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/aws/internal/cli/codedeploy"
	configcmd "github.com/hive-ao/go-platform-cli/cli/aws/internal/cli/config"
	"github.com/hive-ao/go-platform-cli/cli/aws/internal/cli/ec2"
	"github.com/hive-ao/go-platform-cli/cli/aws/internal/cli/ecr"
	"github.com/hive-ao/go-platform-cli/cli/aws/internal/cli/ecs"
	"github.com/hive-ao/go-platform-cli/cli/aws/internal/cli/logs"
	"github.com/hive-ao/go-platform-cli/cli/aws/internal/cli/passthrough"
	"github.com/hive-ao/go-platform-cli/cli/aws/internal/cli/rds"
	"github.com/hive-ao/go-platform-cli/cli/aws/internal/cli/s3"
	"github.com/hive-ao/go-platform-cli/cli/aws/internal/cli/secrets"
	"github.com/hive-ao/go-platform-cli/cli/aws/internal/cli/ssm"
	"github.com/hive-ao/go-platform-cli/cli/aws/internal/cli/whoami"
)

// Execute runs the root command and returns the process exit code. On error
// it prints the JSON error envelope (AI 에이전트 모드) or plain text.
func Execute() int {
	agentMode := cliutil.ResolveAgentMode(os.Args[1:])

	err := dispatch(context.Background(), newRootCmd(), os.Args[1:], passthrough.IO{Out: os.Stdout, Err: os.Stderr})
	if err == nil {
		return 0
	}

	switch {
	case err.Error() == "":
		// 넘긴 aws가 이미 메시지를 썼다.
	case agentMode:
		cliutil.PrintAgentError(os.Stderr, err)
	default:
		fmt.Fprintln(os.Stderr, err)
	}
	return cliutil.ExitCode(err)
}

// dispatch sends a "<서비스> <작업>" that no typed command answers to the
// official aws CLI (passthrough) and everything else to cobra.
func dispatch(ctx context.Context, root *cobra.Command, args []string, std passthrough.IO) error {
	if passthrough.Matches(root, args) {
		return passthrough.Run(ctx, args, std)
	}
	root.SetArgs(args)
	return root.ExecuteContext(ctx)
}

func newRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:           "aws-ro-cli",
		SilenceUsage:  true,
		SilenceErrors: true,
		Short:         "AWS 리소스를 조회하는 읽기 전용 CLI",
		Long: `aws-ro-cli는 go-integrations-sdk/pkg/aws(공식 aws-sdk-go-v2 기반 조회 클라이언트) 위에 얹은
CLI로, 공식 aws 명령과 겹치지 않도록 이름을 달리했다. STS·EC2·ECS·CloudWatch Logs·S3·RDS·SSM을
조회한다.

조회 전용이다 — 생성·수정·삭제는 하지 않는다. S3 객체 본문과 SSM 파라미터 값은 읽지 않는다.

인증은 aws-ro-cli 설정 파일(~/.aws-ro-cli/config.yaml, 권한 600, --config로 바꿈)의 프로필만 쓴다.
환경변수 AWS_*·~/.aws·SSO·인스턴스 역할은 보지 않는다. 프로필은 --profile → AWS_RO_CLI_PROFILE →
default.profile → default 순으로 고르고, 'aws-ro-cli config init --profile <이름>'으로 넣는다.
--region은 그 호출만 프로필의 리전을 덮는다.

--agent 플래그(또는 AWS_RO_CLI_AGENT_MODE=true)를 주면 항상 JSON으로 결과를 출력해
n8n, Claude Code, MCP 서버가 호출하기 적합하다.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	cliutil.AddGlobalFlags(cmd.PersistentFlags())

	cmd.AddCommand(configcmd.NewCommand())
	cmd.AddCommand(whoami.NewCommand())
	cmd.AddCommand(ec2.NewCommand())
	cmd.AddCommand(ecs.NewCommand())
	cmd.AddCommand(codedeploy.NewCommand())
	cmd.AddCommand(ecr.NewCommand())
	cmd.AddCommand(logs.NewCommand())
	cmd.AddCommand(s3.NewCommand())
	cmd.AddCommand(rds.NewCommand())
	cmd.AddCommand(secrets.NewCommand())
	cmd.AddCommand(ssm.NewCommand())

	return cmd
}
