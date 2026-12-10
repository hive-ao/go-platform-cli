// @author Seok Kyun. Choi.
// @since 2026-12-10

// Package cli는 brave-cli의 명령 트리다.
package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// Execute는 루트 명령을 실행하고 종료 코드를 돌려준다. 오류는 에이전트 모드면 JSON
// 봉투로, 아니면 글로 표준 오류에 쓴다.
func Execute() int {
	agentMode := resolveAgentMode(os.Args[1:])
	err := newRootCmd().Execute()
	if err == nil {
		return 0
	}
	if agentMode {
		printAgentError(os.Stderr, err)
	} else {
		fmt.Fprintln(os.Stderr, err)
	}
	return exitCode(err)
}

func newRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:           "brave-cli",
		SilenceUsage:  true,
		SilenceErrors: true,
		Short:         "Brave Search API(웹·뉴스·이미지·동영상 검색, 자동완성, 요약)를 쓰는 읽기 전용 CLI",
		Long: `brave-cli는 Brave Search API(https://api.search.brave.com/res/v1) 위에 얹은 CLI다.
웹·뉴스·이미지·동영상 검색, 자동완성, 맞춤법, 요약, 지역 장소 조회와 범용 api 명령을 한다.
이 API에는 쓰기가 없어 읽기 전용이다. 요금제에서 허용하지 않는 기능(요약·지역·추가 발췌 등)은
서버가 403·422로 답하고, 호출 한도(초당·월간)를 넘으면 429 — quota 오류(종료 코드 5)로 안내한다.

토큰: 'brave-cli auth login'으로 저장하거나 BRAVE_CLI_TOKEN 환경변수로 준다.
설정: --config(기본 ~/.brave-cli/config.yaml), BRAVE_CLI_* 환경변수, BRAVE_CLI_CONFIG_DATA(설정 내용).
--agent를 주면 항상 JSON으로 출력하고 프롬프트를 쓰지 않는다.`,
		RunE: func(cmd *cobra.Command, args []string) error { return cmd.Help() },
	}
	pf := cmd.PersistentFlags()
	pf.String("config", "", "설정 파일 경로 (기본값: ~/.brave-cli/config.yaml)")
	pf.Bool("json", false, "JSON 형식으로 출력")
	pf.Bool("yaml", false, "YAML 형식으로 출력")
	pf.Bool("agent", false, "AI 에이전트 모드 (항상 JSON 출력, 프롬프트 없음)")

	cmd.AddCommand(newWebCmd(), newNewsCmd(), newImagesCmd(), newVideosCmd(),
		newSuggestCmd(), newSpellcheckCmd(), newSummarizeCmd(), newLocalCmd(),
		newAPICmd(), newAuthCmd())
	return cmd
}
