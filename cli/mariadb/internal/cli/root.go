// @author Seok Kyun. Choi.
// @since 2026-10-22
package cli

import (
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/mariadb/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/mariadb/internal/cli/query"
	"github.com/hive-ao/go-platform-cli/cli/mariadb/internal/config"
)

// Execute runs the root command with the process arguments and returns the
// exit code.
func Execute() int {
	return Run(os.Args[1:], os.Stdout, os.Stderr)
}

// Run runs the root command with args and returns the exit code. In agent
// mode (--agent) both results and errors go to stdout as JSON; otherwise
// errors go to stderr as one line.
func Run(args []string, stdout, stderr io.Writer) int {
	cmd := newRootCmd()
	cmd.SetArgs(args)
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
		Use:           "mariadb-cli",
		SilenceUsage:  true,
		SilenceErrors: true,
		Short:         "MariaDB에 SQL 한 문장을 보내 결과를 돌려주는 CLI",
		Long: `mariadb-cli는 go-platform-cli/pkg/mariadb 위에 얹은 CLI로, MariaDB에 SQL 한 문장을
보내 결과를 돌려준다.

SELECT·SHOW·DESC·DESCRIBE·EXPLAIN·WITH(…SELECT)·VALUES·HELP·INSERT·UPDATE로 시작하는 문장만
받는다. DELETE·DROP·TRUNCATE·EXECUTE·PREPARE·CALL·OUTFILE·DUMPFILE이 들어 있거나 여러
문장이면 DB에 접속하기 전에 거절한다(pkg/mariadb 가드). DELETE·DROP·TRUNCATE와 ALTER는
사람이 ~/.config/hive-cli/allow.yaml에 "query <키워드>"를 넣었을 때만 열린다.

접속 값은 플래그 > 환경변수(MARIADB_HOST·MARIADB_PORT·MARIADB_USER·MARIADB_DATABASE) >
설정 파일(~/.mariadb-cli/config.yaml, --config로 변경) > 기본값 순으로 정한다. 설정 파일은
default와 profiles.<이름>을 두며 --profile 또는 MARIADB_CLI_PROFILE로 고른다. 비밀번호는
MARIADB_PASSWORD 환경변수나 설정 파일로만 받는다.

--agent를 주면 결과와 오류를 항상 JSON으로 stdout에 쓴다.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	cmd.PersistentFlags().Bool("agent", false, "AI 에이전트 모드 (결과·오류를 JSON으로 stdout에 출력)")
	cmd.PersistentFlags().String("config", "", "설정 파일 경로 (기본값: ~/.mariadb-cli/config.yaml)")
	cmd.PersistentFlags().String("profile", "", "설정 파일의 프로필 (기본값: "+config.EnvProfile+" → default)")
	cmd.PersistentFlags().Bool("json", false, "결과를 JSON으로 출력 (--agent면 늘 JSON 봉투)")

	cmd.AddCommand(query.NewCommand())

	return cmd
}
