// @author Seok Kyun. Choi.
// @since 2026-12-10

// Package cli builds apple-cli's command tree.
package cli

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/apple/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/apple/internal/osa"
)

// newRunner makes the osascript runner; tests replace it.
var newRunner = osa.New

// Execute runs the root command with the process arguments and returns the
// exit code.
func Execute() int {
	return Run(context.Background(), os.Args[1:], os.Stdin, os.Stdout, os.Stderr)
}

// Run runs the root command with args and returns the exit code. In agent
// mode (--agent) results and errors go to stdout as JSON; otherwise errors go
// to stderr as one line.
func Run(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	cmd := newRootCmd()
	cmd.SetArgs(args)
	cmd.SetIn(stdin)
	cmd.SetOut(stdout)
	cmd.SetErr(stderr)

	err := cmd.ExecuteContext(ctx)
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
		Use:           "apple-cli",
		SilenceUsage:  true,
		SilenceErrors: true,
		Short:         "맥의 메일·메모·캘린더·iCloud 드라이브를 다루는 CLI (macOS 전용)",
		Long: `apple-cli는 맥에 깔린 Mail·Notes·Calendar 앱을 osascript(JXA)로 부르고,
iCloud 드라이브 폴더(~/Library/Mobile Documents/com~apple~CloudDocs)를 파일로 읽고 복사한다.
Apple에는 이 앱들의 공개 HTTP API가 없어 api 명령과 계정 키는 없다 — 인증은 맥의 권한이다.

처음 쓸 때 macOS가 "터미널이 Mail을 제어하려고 합니다" 같은 허용 창을 띄운다(앱마다 한 번).
허용하면 이후 묻지 않는다. 거절했거나 창이 안 뜨면 apple-cli verify가 앱별 상태와 고치는 방법을 알려 준다.

되돌릴 수 없는 명령(mail send — 보낸 메일은 취소할 수 없다, drive get·put --force — 덮어쓰기)은
기본으로 막혀 있다. 사람이 ~/.config/hive-cli/allow.yaml의 apple-cli 목록에 명령 경로
(예: "mail send", "drive put --force")를 넣어야 열린다. 열려도 확인 프롬프트가 있다(--yes·--agent면 생략).
삭제 명령은 없다.

--agent를 주면 결과와 오류를 항상 JSON으로 stdout에 쓴다(프롬프트 없음).
macOS가 아니면 모든 명령이 mac_only 오류(종료 코드 6)를 낸다.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	cmd.PersistentFlags().Bool("agent", false, "AI 에이전트 모드 (결과·오류를 JSON으로 stdout에 출력, 확인 프롬프트 없음)")
	cmd.PersistentFlags().Bool("json", false, "결과를 JSON으로 출력 (--agent면 늘 JSON 봉투)")

	cmd.AddCommand(newMailCmd(), newNotesCmd(), newCalendarCmd(), newDriveCmd(), newAuthCmd(), newVerifyCmd())
	return cmd
}
