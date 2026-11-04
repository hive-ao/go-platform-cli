// @author Seok Kyun. Choi.
// @since 2026-11-04
package cli

import (
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/client/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/client/internal/cli/dnscmd"
	"github.com/hive-ao/go-platform-cli/cli/client/internal/cli/httpcmd"
	"github.com/hive-ao/go-platform-cli/cli/client/internal/cli/sockcmd"
	"github.com/hive-ao/go-platform-cli/cli/client/internal/cli/tlscmd"
	"github.com/hive-ao/go-platform-cli/cli/client/internal/cli/wscmd"
)

// Execute runs the root command with the process arguments and returns the
// exit code.
func Execute() int {
	return Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr)
}

// Run runs the root command with args and returns the exit code. In agent
// mode (--agent) both results and errors go to stdout as JSON; otherwise
// errors go to stderr as one line.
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
		Use:           "client-cli",
		SilenceUsage:  true,
		SilenceErrors: true,
		Short:         "HTTP·TCP·UDP·TLS·DNS·WebSocket 통신을 한 번 해 보고 결과를 돌려주는 CLI",
		Long: `client-cli는 AI 에이전트가 curl 대신 쓰는 네트워크 클라이언트다.

  http   HTTP(S) 요청 (GET·HEAD·OPTIONS·POST·PUT·PATCH, DELETE는 허용 목록)
  tcp    TCP 연결 확인·주고받기
  udp    UDP 데이터그램 주고받기
  tls    TLS 핸드셰이크·인증서 체인
  dns    DNS 조회 (A·AAAA·CNAME·MX·TXT·NS·SRV·PTR)
  ws     WebSocket 연결·주고받기

HTTP DELETE는 되돌릴 수 없어 기본으로 막혀 있다. 사람이 ~/.config/hive-cli/allow.yaml의
"client-cli" 목록에 "http DELETE"를 넣어야 열린다.

Authorization·Cookie·Set-Cookie·*Token*·*Api-Key* 같은 헤더 값은 출력에서 <redacted>로
가린다(--show-secrets로 보임). URL의 비밀번호도 가린다.

--agent를 주면 결과와 오류를 항상 JSON 한 줄로 stdout에 쓴다.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	cmd.PersistentFlags().Bool("agent", false, "AI 에이전트 모드 (결과·오류를 JSON으로 stdout에 출력)")
	cmd.PersistentFlags().Bool("json", false, "결과를 JSON으로 출력 (--agent면 늘 JSON 봉투)")
	cmd.PersistentFlags().Bool("show-secrets", false, "비밀 헤더 값(Authorization·Cookie 등)을 가리지 않고 출력")

	cmd.AddCommand(
		httpcmd.NewCommand(),
		sockcmd.NewTCPCommand(),
		sockcmd.NewUDPCommand(),
		tlscmd.NewCommand(),
		dnscmd.NewCommand(),
		wscmd.NewCommand(),
	)

	return cmd
}
