// @author Seok Kyun. Choi.
// @since 2026-12-10
package cli

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"time"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/pkg/openmeteo"
)

func newAuthCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "auth",
		Short: "인증 상태를 본다 (status) — 키 없이 쓰는 CLI라 로그인은 없다",
		Long: `Open-Meteo는 키 없이 부른다(무료 주소, 비상업 조건: 하루 10,000회·시간 5,000회·분 600회).
상업 용도면 선택 칸 apikey(상업용 키)를 설정하면 상업용 주소(customer-*)로 바꿔 부른다.
하이브가 쓸 때는 키 저장소의 값을 WEATHER_CLI_APIKEY 환경변수로 넣는다.`,
	}
	cmd.AddCommand(newStatusCmd())
	return cmd
}

// mask는 키를 끝 4자만 남기고 가린다.
func mask(s string) string {
	if len(s) <= 8 {
		return "****"
	}
	return "****" + s[len(s)-4:]
}

type statusResult struct {
	// Mode는 "free"(키 없음) 또는 "commercial"(상업 키 사용)이다.
	Mode        string `json:"mode" yaml:"mode"`
	Description string `json:"description" yaml:"description"`
	Endpoint    string `json:"endpoint" yaml:"endpoint"`
	APIKey      string `json:"apikey,omitempty" yaml:"apikey,omitempty"`
	KeySource   string `json:"apikey_source,omitempty" yaml:"apikey_source,omitempty"`
	// DefaultLocation은 기본 위치가 설정돼 있는지만 보인다(값은 개인 정보라 싣지 않는다).
	DefaultLocation bool   `json:"default_location_set" yaml:"default_location_set"`
	Path            string `json:"path" yaml:"path"`
	Verified        *bool  `json:"verified,omitempty" yaml:"verified,omitempty"`
	Error           string `json:"error,omitempty" yaml:"error,omitempty"`
	Attribution     string `json:"attribution" yaml:"attribution"`
}

func newStatusCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "status",
		Short: "무료(키 없음)인지 상업 키 사용인지 보이고, --verify면 호출해 확인한다",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, c, err := connect(cmd)
			if err != nil {
				return err
			}
			res := statusResult{
				Mode:            "free",
				Description:     "키 없음(무료·비상업 조건)",
				Endpoint:        c.Endpoint(openmeteo.ServiceForecast),
				DefaultLocation: cfg.Location.Set(),
				Path:            cfg.Path,
				Attribution:     openmeteo.Attribution,
			}
			if c.Commercial() {
				res.Mode, res.Description = "commercial", "상업 키 사용"
				res.APIKey, res.KeySource = mask(cfg.APIKey), cfg.KeySource
			}
			// 호출 주소의 호스트만 보인다(base_url에 자격이 들어 있을 수 있다).
			if u, err := url.Parse(res.Endpoint); err == nil && u.Host != "" {
				res.Endpoint = u.Scheme + "://" + u.Host
			}
			if v, _ := cmd.Flags().GetBool("verify"); v {
				ctx, cancel := context.WithTimeout(cmd.Context(), time.Duration(cfg.Timeout)*time.Second)
				defer cancel()
				// 개인 위치를 보내지 않도록 (0,0)의 현재 기온 한 값을 부른다.
				_, perr := c.Forecast(ctx, openmeteo.Params{Current: []string{"temperature_2m"}})
				ok := perr == nil
				res.Verified = &ok
				if perr != nil {
					res.Error = perr.Error()
				}
			}
			return emit(cmd, cfg, res, func(w io.Writer) error {
				fmt.Fprintf(w, "%s — %s\n", res.Description, res.Endpoint)
				if res.APIKey != "" {
					fmt.Fprintf(w, "상업 키 %s (출처: %s)\n", res.APIKey, res.KeySource)
				}
				if res.Verified != nil {
					if *res.Verified {
						fmt.Fprintln(w, "확인됨")
					} else {
						fmt.Fprintln(w, "확인 실패: "+res.Error)
					}
				}
				return nil
			}, nil)
		},
	}
	cmd.Flags().Bool("verify", false, "한 번 호출해 확인(호출 한도 1회 소모)")
	return cmd
}
