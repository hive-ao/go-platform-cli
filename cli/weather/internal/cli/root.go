// @author Seok Kyun. Choi.
// @since 2026-12-10

// Package cli는 weather-cli의 명령 트리다.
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
		Use:           "weather-cli",
		SilenceUsage:  true,
		SilenceErrors: true,
		Short:         "Open-Meteo(키 없음)로 날씨 예보·대기질·과거 관측·지오코딩을 보는 읽기 전용 CLI",
		Long: `weather-cli는 Open-Meteo(https://open-meteo.com) 위에 얹은 CLI다.
예보(forecast)·대기질(air)·과거 관측(history)·지명 찾기(geocode)와 범용 api 명령을 한다.
이 API에는 쓰기가 없어 읽기 전용이다. 키 없이 부른다(무료 주소는 비상업 조건, 하루 10,000회).
호출 한도를 넘으면 429 — quota 오류(종료 코드 5)로 안내한다. 자료는 CC BY 4.0이라
사람용 출력 끝에 출처 한 줄을, JSON·YAML·--agent 출력에 attribution 칸을 넣는다.

위치: --lat/--lon, --place <이름>, 없으면 설정의 location(기본 위치, 개인 정보라 출력하지 않는다).
설정: --config(기본 ~/.weather-cli/config.yaml), WEATHER_CLI_* 환경변수, WEATHER_CLI_CONFIG_DATA(설정 내용).
상업 용도면 선택 칸 apikey(WEATHER_CLI_APIKEY)를 넣는다 — 상업용 주소로 바꿔 부른다.
--agent를 주면 항상 JSON으로 출력하고 프롬프트를 쓰지 않는다.`,
		RunE: func(cmd *cobra.Command, args []string) error { return cmd.Help() },
	}
	pf := cmd.PersistentFlags()
	pf.String("config", "", "설정 파일 경로 (기본값: ~/.weather-cli/config.yaml)")
	pf.Bool("json", false, "JSON 형식으로 출력")
	pf.Bool("yaml", false, "YAML 형식으로 출력")
	pf.Bool("agent", false, "AI 에이전트 모드 (항상 JSON 출력, 프롬프트 없음)")

	cmd.AddCommand(newForecastCmd(), newAirCmd(), newHistoryCmd(), newGeocodeCmd(), newAPICmd(), newAuthCmd())
	return cmd
}
