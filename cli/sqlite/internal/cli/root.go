// @author Seok Kyun. Choi.
// @since 2026-11-04
package cli

import (
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/sqlite/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/sqlite/internal/cli/query"
	"github.com/hive-ao/go-platform-cli/cli/sqlite/internal/cli/schema"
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
		Use:           "sqlite-cli",
		SilenceUsage:  true,
		SilenceErrors: true,
		Short:         "SQLite DB 파일에 SQL 한 문장을 보내 결과를 돌려주는 CLI",
		Long: `sqlite-cli는 go-platform-cli/pkg/sqlite(순수 Go 드라이버 modernc.org/sqlite) 위에 얹은 CLI로,
SQLite DB 파일에 SQL 한 문장을 보내 결과를 돌려준다. 표 목록(tables)·CREATE 문(schema)도 본다.

SELECT·VALUES·WITH·EXPLAIN·읽기 전용 PRAGMA·INSERT·UPDATE·CREATE TABLE/INDEX/VIEW·ALTER TABLE로
시작하는 문장만 받는다. DELETE·DROP·REPLACE·VACUUM은 사람이 ~/.config/hive-cli/allow.yaml에
"query <키워드>"를 넣었을 때만 열린다. ATTACH·DETACH·load_extension·CREATE TRIGGER·PRAGMA 값 설정·
여러 문장은 늘 거절한다. 거절은 DB 파일을 열기 전에 한다(pkg/sqlite 가드).

없는 DB 파일은 만들지 않는다(query --create일 때만 만든다). 읽기 문장·tables·schema는 파일을
읽기 전용으로 연다.

--agent를 주면 결과와 오류를 항상 JSON으로 stdout에 쓴다.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	cmd.PersistentFlags().Bool("agent", false, "AI 에이전트 모드 (결과·오류를 JSON으로 stdout에 출력)")
	cmd.PersistentFlags().Bool("json", false, "결과를 JSON으로 출력 (--agent면 늘 JSON 봉투)")

	cmd.AddCommand(query.NewCommand(), schema.NewTablesCommand(), schema.NewSchemaCommand())

	return cmd
}
