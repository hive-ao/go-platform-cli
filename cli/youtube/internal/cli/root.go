// @author Seok Kyun. Choi.
// @since 2026-10-09
package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/youtube/internal/cli/analytics"
	"github.com/hive-ao/go-platform-cli/cli/youtube/internal/cli/apicmd"
	"github.com/hive-ao/go-platform-cli/cli/youtube/internal/cli/auth"
	"github.com/hive-ao/go-platform-cli/cli/youtube/internal/cli/caption"
	"github.com/hive-ao/go-platform-cli/cli/youtube/internal/cli/channel"
	"github.com/hive-ao/go-platform-cli/cli/youtube/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/youtube/internal/cli/comment"
	configcmd "github.com/hive-ao/go-platform-cli/cli/youtube/internal/cli/config"
	"github.com/hive-ao/go-platform-cli/cli/youtube/internal/cli/playlist"
	"github.com/hive-ao/go-platform-cli/cli/youtube/internal/cli/search"
	"github.com/hive-ao/go-platform-cli/cli/youtube/internal/cli/video"
)

// Execute runs the root command and returns the process exit code. On
// error it prints the JSON error envelope (AI 에이전트 모드) or plain text,
// matching whichever agent-mode resolution the failed command itself would
// have used — see cliutil.ResolveAgentMode.
func Execute() int {
	agentMode := cliutil.ResolveAgentMode(os.Args[1:])

	err := NewRootCmd().Execute()
	if err == nil {
		return 0
	}

	if agentMode {
		cliutil.PrintAgentError(os.Stderr, err)
	} else {
		fmt.Fprintln(os.Stderr, cliutil.HumanMessage(err))
	}

	return cliutil.ExitCode(err)
}

// NewRootCmd builds the full command tree.
func NewRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:           "youtube-cli",
		SilenceUsage:  true,
		SilenceErrors: true,
		Short:         "YouTube 채널의 업로드·조회·통계를 다루는 CLI",
		Long: `youtube-cli는 go-integrations-sdk/pkg/youtube 위에 얹은 CLI로, YouTube Data API v3와
YouTube Analytics API v2로 채널·영상·검색·재생목록·댓글·자막·통계를 터미널에서 다룬다.

인증은 OAuth 사용자 동의다(서비스 계정은 YouTube 채널에 쓸 수 없다). Google Cloud에서 만든
"OAuth 클라이언트 ID(데스크톱 앱)" JSON을 ~/.youtube-cli/client_secret.json에 두고
'youtube-cli auth login'으로 한 번 로그인하면 리프레시 토큰(~/.youtube-cli/token.json, 권한 600)이
저장되어 이후 자동 갱신된다. --profile로 채널을 여럿 둘 수 있다.

삭제 명령은 없다. 업로드 기본 공개 상태는 private이며 public은 --privacy public으로 명시해야 한다.
Data API 쿼터는 기본 하루 10,000단위(업로드 약 1,600, 검색 100)다.

설정은 --config 플래그 또는 ~/.youtube-cli/config.yaml이며
CLI 플래그 > 환경변수(YOUTUBE_CLI_*) > config.yaml 순으로 병합된다.

--agent 플래그를 주면 항상 JSON으로 결과를 출력해
n8n, Claude Code 같은 자동화 도구에서 호출하기 적합하다.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	cmd.PersistentFlags().String("config", "", "설정 파일 경로 (기본값: ~/.youtube-cli/config.yaml)")
	cmd.PersistentFlags().String("client-secret-file", "", "OAuth 클라이언트 JSON 경로 (config 오버라이드)")
	cmd.PersistentFlags().String("profile", "", "프로필 이름 — 채널마다 토큰 파일을 따로 쓴다 (기본값: default)")
	cmd.PersistentFlags().Bool("json", false, "JSON 형식으로 출력")
	cmd.PersistentFlags().Bool("yaml", false, "YAML 형식으로 출력")
	cmd.PersistentFlags().Bool("no-color", false, "컬러 출력 비활성화")
	cmd.PersistentFlags().Bool("agent", false, "AI 에이전트 모드 (항상 JSON 출력)")

	cmd.AddCommand(apicmd.NewCommand())
	cmd.AddCommand(configcmd.NewCommand())
	cmd.AddCommand(auth.NewCommand())
	cmd.AddCommand(channel.NewCommand())
	cmd.AddCommand(video.NewCommand())
	cmd.AddCommand(search.NewCommand())
	cmd.AddCommand(playlist.NewCommand())
	cmd.AddCommand(comment.NewCommand())
	cmd.AddCommand(caption.NewCommand())
	cmd.AddCommand(analytics.NewCommand())

	return cmd
}
