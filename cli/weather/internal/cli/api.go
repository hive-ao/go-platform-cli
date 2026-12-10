// @author Seok Kyun. Choi.
// @since 2026-12-10
package cli

import (
	"io"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/pkg/openmeteo"
	"github.com/hive-ao/go-platform-cli/pkg/output"
	"github.com/hive-ao/go-platform-cli/pkg/rawapi"
)

// policy에는 값 노출 경로가 없다 — Open-Meteo는 읽기 API뿐이다.
var policy = rawapi.Policy{Bin: bin}

// apiResult는 `api`의 결과다. 응답은 그대로 두고 출처 표기만 곁든다.
type apiResult struct {
	Response    any    `json:"response" yaml:"response"`
	Attribution string `json:"attribution" yaml:"attribution"`
}

func newAPICmd() *cobra.Command {
	var f *rawapi.Flags
	cmd := &cobra.Command{
		Use:   "api <경로>",
		Short: "Open-Meteo API를 직접 부른다 (GET·HEAD 그대로, POST·PUT·PATCH는 허용 목록, DELETE 불가)",
		Long: `Open-Meteo API 경로를 부르고 응답을 그대로 돌려준다(response 칸, 출처 attribution 곁들임).
경로는 주소 뒤 부분(예: v1/forecast, v1/marine, v1/flood, v1/elevation)이고 API 묶음(주소)은 경로로 고른다.
-f key=value는 쿼리 문자열이다. apikey는 -f로 넣을 수 없다(설정의 키만 쓴다).
POST·PUT·PATCH는 ~/.config/hive-cli/allow.yaml의 weather-cli에 "api POST"처럼 사람이 적어 둔
메서드만 보내고, 본문은 --input <파일|->로 준다. DELETE는 allow.yaml로도 열리지 않는다.`,
		Example: `  weather-cli api v1/elevation -f latitude=37.57 -f longitude=126.98
  weather-cli api v1/marine -f latitude=35.1 -f longitude=129.0 -f hourly=wave_height`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			req, err := f.Parse(args[0], cmd.InOrStdin())
			if err != nil {
				return argf("%v", err)
			}
			if err := policy.Check(req); err != nil {
				return err
			}
			cfg, c, err := connect(cmd)
			if err != nil {
				return err
			}
			resp, err := c.Raw(cmd.Context(), req.Method, req.Path, req.Query, req.Body)
			if err != nil {
				return err
			}
			body := rawapi.Data(resp.Body)
			return emit(cmd, cfg, apiResult{Response: body, Attribution: openmeteo.Attribution}, func(w io.Writer) error {
				return output.WriteHuman(w, body)
			}, nil)
		},
	}
	f = rawapi.Bind(cmd.Flags())
	return cmd
}
