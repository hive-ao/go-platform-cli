// @author Seok Kyun. Choi.
// @since 2026-12-10
package cli

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/pkg/openmeteo"
)

// geocodeResult는 `geocode`의 결과다.
type geocodeResult struct {
	Query       string            `json:"query" yaml:"query"`
	Places      []openmeteo.Place `json:"places" yaml:"places"`
	Attribution string            `json:"attribution" yaml:"attribution"`
}

func newGeocodeCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "geocode <이름>",
		Short: "지명을 좌표로 찾는다 (지오코딩)",
		Long: `Open-Meteo 지오코딩 API(/v1/search)다. 이름 언어는 --language(기본: 설정 language, 없으면 ko).
한글 줄임 이름(「서울」)은 빈 결과가 올 수 있다 — 그러면 not_found(종료 코드 4)로 영문 이름이나
행정구역 전체 이름(예: Seoul·서울특별시)으로 다시 찾으라고 안내한다.`,
		Example: `  weather-cli geocode 서울특별시
  weather-cli geocode Busan --count 3 --country-code KR --agent`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := strings.TrimSpace(strings.Join(args, " "))
			if name == "" {
				return argf("지명이 비어 있습니다")
			}
			count, err := intFlag(cmd, "count", 1, 100)
			if err != nil {
				return err
			}
			cfg, c, err := connect(cmd)
			if err != nil {
				return err
			}
			lang, _ := cmd.Flags().GetString("language")
			if lang == "" {
				lang = cfg.Language
			}
			cc, _ := cmd.Flags().GetString("country-code")
			ctx, cancel := context.WithTimeout(cmd.Context(), time.Duration(cfg.Timeout)*time.Second)
			defer cancel()
			ps, err := c.Geocode(ctx, name, openmeteo.GeocodeOptions{Count: count, Language: lang, CountryCode: strings.ToUpper(cc)})
			if err != nil {
				return err
			}
			if len(ps) == 0 {
				return notFoundPlace(name)
			}
			res := geocodeResult{Query: name, Places: ps, Attribution: openmeteo.Attribution}
			return emit(cmd, cfg, res, func(w io.Writer) error {
				t := table{header: []string{"NAME", "COUNTRY", "ADMIN1", "LATITUDE", "LONGITUDE", "TIMEZONE", "POPULATION"}}
				for _, p := range ps {
					pop := ""
					if p.Population > 0 {
						pop = fmt.Sprint(p.Population)
					}
					t.rows = append(t.rows, []string{p.Name, p.Country, p.Admin1, fmt.Sprintf("%.4f", p.Latitude), fmt.Sprintf("%.4f", p.Longitude), p.Timezone, pop})
				}
				return writeTable(w, t)
			}, &meta{Total: len(ps)})
		},
	}
	f := cmd.Flags()
	f.Int("count", 5, "결과 수(1~100)")
	f.String("language", "", "이름 언어(ko·en …, 설정 language가 기본, 없으면 ko)")
	f.String("country-code", "", "ISO-3166-1 alpha2로 한 나라로 좁힌다(예: KR)")
	return cmd
}
