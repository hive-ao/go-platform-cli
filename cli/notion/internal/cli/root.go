// @author Seok Kyun. Choi.
// @since 2026-12-10
package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/notion/internal/cli/apicmd"
	"github.com/hive-ao/go-platform-cli/cli/notion/internal/cli/auth"
	"github.com/hive-ao/go-platform-cli/cli/notion/internal/cli/block"
	"github.com/hive-ao/go-platform-cli/cli/notion/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/notion/internal/cli/comment"
	"github.com/hive-ao/go-platform-cli/cli/notion/internal/cli/database"
	"github.com/hive-ao/go-platform-cli/cli/notion/internal/cli/page"
	"github.com/hive-ao/go-platform-cli/cli/notion/internal/cli/search"
	"github.com/hive-ao/go-platform-cli/cli/notion/internal/cli/user"
)

// Execute는 루트 명령을 실행하고 종료 코드를 돌려준다. 오류는 --agent면 JSON 봉투로, 아니면 글로 stderr에 쓴다.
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
		Use:           "notion-cli",
		SilenceUsage:  true,
		SilenceErrors: true,
		Short:         "Notion 페이지·블록·데이터베이스·댓글·사용자를 다루는 CLI",
		Long: `notion-cli는 Notion 공개 API 위에 얹은 CLI로, 검색·페이지·블록·데이터베이스·댓글·사용자를
터미널에서 읽고 쓴다. 인증은 노션에서 만든 내부 통합(integration) 토큰이며 auth login으로 저장한다.
통합이 볼 페이지·데이터베이스는 노션에서 그 통합에 공유(연결)해야 한다.

삭제 성격의 명령(page·block·database archive)과 HTTP DELETE는 기본으로 막혀 있다.
허용은 사람이 ~/.config/hive-cli/allow.yaml의 notion-cli 목록에 명령 경로를 넣는 것뿐이다.
타입 명령에 없는 API는 api 명령으로 부른다.

설정은 --config(기본 ~/.notion-cli/config.yaml)의 프로필(default, profiles.<이름>)이고,
값은 플래그 > 환경변수(NOTION_CLI_*) > 프로필 순이다. 설정 파일 내용은
NOTION_CLI_CONFIG_DATA로도 줄 수 있다(그때 auth login·logout은 거절).

--agent는 항상 JSON({"status":"success",...})으로 출력해 자동화 도구에서 쓰기 좋다.`,
		RunE: func(cmd *cobra.Command, args []string) error { return cmd.Help() },
	}
	pf := cmd.PersistentFlags()
	pf.String("config", "", "설정 파일 경로 (기본값: ~/.notion-cli/config.yaml)")
	pf.String("profile", "", "프로필 이름 (기본값: default, 환경변수 NOTION_CLI_PROFILE)")
	pf.String("url", "", "API 주소 (프로필 오버라이드, 기본 https://api.notion.com)")
	pf.Bool("json", false, "JSON 형식으로 출력")
	pf.Bool("yaml", false, "YAML 형식으로 출력")
	pf.Bool("agent", false, "AI 에이전트 모드 (항상 JSON 출력)")

	cmd.AddCommand(auth.NewCommand())
	cmd.AddCommand(search.NewCommand())
	cmd.AddCommand(page.NewCommand())
	cmd.AddCommand(block.NewCommand())
	cmd.AddCommand(database.NewCommand())
	cmd.AddCommand(comment.NewCommand())
	cmd.AddCommand(user.NewCommand())
	cmd.AddCommand(apicmd.NewCommand())
	return cmd
}
