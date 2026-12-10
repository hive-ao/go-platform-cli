// @author Seok Kyun. Choi.
// @since 2026-12-10
package cli

import (
	"context"
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/weather/internal/config"
	"github.com/hive-ao/go-platform-cli/pkg/openmeteo"
)

// 변수를 하나도 주지 않았을 때 쓰는 기본값이다.
var (
	defaultForecastCurrent = []string{"temperature_2m", "apparent_temperature", "relative_humidity_2m", "precipitation", "weather_code", "wind_speed_10m", "wind_direction_10m"}
	defaultForecastDaily   = []string{"weather_code", "temperature_2m_max", "temperature_2m_min", "precipitation_sum", "precipitation_probability_max", "sunrise", "sunset"}
	defaultAirCurrent      = []string{"pm10", "pm2_5", "ozone", "nitrogen_dioxide", "uv_index", "us_aqi", "european_aqi"}
	defaultHistoryDaily    = []string{"weather_code", "temperature_2m_max", "temperature_2m_min", "precipitation_sum"}
)

// weatherResult는 forecast·air·history의 결과다. 변수 값은 API의 모양 그대로고,
// 위치를 설정의 기본 위치로 정했으면 좌표(격자 위치≈집)를 싣지 않는다.
type weatherResult struct {
	Place             *placeInfo `json:"place,omitempty" yaml:"place,omitempty"`
	openmeteo.Weather `yaml:",inline"`
	Attribution       string `json:"attribution" yaml:"attribution"`
}

// 사람용 출력이 보이는 순서(요청한 변수 순서)를 위해 어떤 변수를 물었는지 기억한다.
type asked struct{ current, hourly, daily []string }

func newWeatherResult(w *openmeteo.Weather, loc *location) *weatherResult {
	if loc.FromConfig {
		w.Latitude, w.Longitude, w.Elevation = nil, nil, nil
	}
	addCodeText(w)
	return &weatherResult{Place: loc.info(), Weather: *w, Attribution: openmeteo.Attribution}
}

// addCodeText는 weather_code(WMO)마다 한국어 설명 weather_code_text를 곁들인다.
func addCodeText(w *openmeteo.Weather) {
	text := func(v any) any {
		f, ok := v.(float64)
		if !ok {
			return nil
		}
		if s := openmeteo.WeatherCodeText(int(f)); s != "" {
			return s
		}
		return nil
	}
	if v, ok := w.Current["weather_code"]; ok {
		w.Current["weather_code_text"] = text(v)
	}
	for _, blk := range []map[string]any{w.Hourly, w.Daily} {
		if arr, ok := blk["weather_code"].([]any); ok {
			out := make([]any, len(arr))
			for i, v := range arr {
				out[i] = text(v)
			}
			blk["weather_code_text"] = out
		}
	}
}

// orderedKeys는 time 먼저, 요청한 변수 순서, 나머지는 이름순이다.
func orderedKeys(block map[string]any, requested []string) []string {
	seen := map[string]bool{}
	var keys []string
	add := func(k string) {
		if _, ok := block[k]; ok && !seen[k] {
			seen[k] = true
			keys = append(keys, k)
		}
	}
	add("time")
	for _, k := range requested {
		add(k)
		add(k + "_text") // weather_code_text
	}
	for _, k := range openmeteo.SortedKeys(block) {
		add(k)
	}
	return keys
}

func cell(v any) string {
	switch x := v.(type) {
	case nil:
		return "-"
	case float64:
		return fmt.Sprintf("%g", x)
	}
	return fmt.Sprint(v)
}

func head(k string, units map[string]string) string {
	if u := units[k]; u != "" && k != "time" {
		return k + " (" + u + ")"
	}
	return k
}

func (r *weatherResult) writeHuman(w io.Writer, a asked) error {
	if r.Place != nil {
		fmt.Fprintf(w, "위치: %s\n", clip(strings.TrimSpace(strings.Join([]string{r.Place.Name, r.Place.Admin1, r.Place.Country}, " ")), 60))
	}
	if r.Timezone != "" {
		fmt.Fprintf(w, "시간대: %s (%s)\n", r.Timezone, r.TimezoneAbbreviation)
	}
	if len(r.Current) > 0 {
		fmt.Fprintln(w, "\n[현재]")
		t := table{header: []string{"VARIABLE", "VALUE"}}
		for _, k := range orderedKeys(r.Current, a.current) {
			v := cell(r.Current[k])
			if u := r.CurrentUnits[k]; u != "" && k != "time" && r.Current[k] != nil {
				v += " " + u
			}
			t.rows = append(t.rows, []string{k, v})
		}
		if err := writeTable(w, t); err != nil {
			return err
		}
	}
	for _, s := range []struct {
		title string
		blk   map[string]any
		units map[string]string
		req   []string
	}{{"시간별", r.Hourly, r.HourlyUnits, a.hourly}, {"일별", r.Daily, r.DailyUnits, a.daily}} {
		if len(s.blk) == 0 {
			continue
		}
		fmt.Fprintf(w, "\n[%s]\n", s.title)
		keys := orderedKeys(s.blk, s.req)
		t := table{}
		for _, k := range keys {
			t.header = append(t.header, head(k, s.units))
		}
		n := 0
		if times, ok := s.blk["time"].([]any); ok {
			n = len(times)
		}
		for i := 0; i < n; i++ {
			row := make([]string, 0, len(keys))
			for _, k := range keys {
				arr, _ := s.blk[k].([]any)
				if i < len(arr) {
					row = append(row, cell(arr[i]))
				} else {
					row = append(row, "-")
				}
			}
			t.rows = append(t.rows, row)
		}
		if err := writeTable(w, t); err != nil {
			return err
		}
	}
	return nil
}

// unitFlags·commonParams는 세 명령이 같이 쓰는 플래그다.
func addUnitFlags(cmd *cobra.Command) {
	f := cmd.Flags()
	f.String("temperature-unit", "", "celsius|fahrenheit (설정 temperature_unit이 기본)")
	f.String("wind-speed-unit", "", "kmh|ms|mph|kn (설정 wind_speed_unit이 기본)")
	f.String("precipitation-unit", "", "mm|inch (설정 precipitation_unit이 기본)")
}

func addVarFlags(cmd *cobra.Command, current, hourly, daily bool) {
	f := cmd.Flags()
	if current {
		f.StringSlice("current", nil, "현재 변수(쉼표로 가른다, 예: temperature_2m,weather_code)")
	}
	if hourly {
		f.StringSlice("hourly", nil, "시간별 변수(쉼표로 가른다, 예: temperature_2m,precipitation)")
	}
	if daily {
		f.StringSlice("daily", nil, "일별 변수(쉼표로 가른다, 예: temperature_2m_max,sunrise)")
	}
	f.String("timezone", "auto", "IANA 시간대 또는 auto(좌표의 시간대)")
}

// baseParams는 위치·시간대·단위 플래그(와 설정 기본 단위)로 Params를 만든다.
func baseParams(cmd *cobra.Command, cfg *config.Config, loc *location) openmeteo.Params {
	f := cmd.Flags()
	pick := func(flag, def string) string {
		if v, _ := f.GetString(flag); v != "" {
			return v
		}
		return def
	}
	p := openmeteo.Params{Latitude: loc.Lat, Longitude: loc.Lon}
	p.Timezone, _ = f.GetString("timezone")
	if f.Lookup("temperature-unit") != nil {
		p.TemperatureUnit = pick("temperature-unit", cfg.TemperatureUnit)
		p.WindSpeedUnit = pick("wind-speed-unit", cfg.WindSpeedUnit)
		p.PrecipitationUnit = pick("precipitation-unit", cfg.PrecipitationUnit)
	}
	if f.Lookup("model") != nil {
		p.Models, _ = f.GetStringSlice("model")
	}
	return p
}

func intFlag(cmd *cobra.Command, name string, lo, hi int) (int, error) {
	n, _ := cmd.Flags().GetInt(name)
	if n < lo || n > hi {
		return 0, argf("--%s는 %d~%d여야 합니다: %d", name, lo, hi, n)
	}
	return n, nil
}

func strs(cmd *cobra.Command, name string) []string {
	v, _ := cmd.Flags().GetStringSlice(name)
	return v
}

// fetch는 위치를 정하고 제한 시간 안에서 call을 불러 결과를 쓴다.
func fetch(cmd *cobra.Command, build func(cfg *config.Config, loc *location) (openmeteo.Params, asked, error),
	call func(ctx context.Context, c *openmeteo.Client, p openmeteo.Params) (*openmeteo.Weather, error)) error {
	cfg, c, err := connect(cmd)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(cmd.Context(), time.Duration(cfg.Timeout)*time.Second)
	defer cancel()
	loc, err := resolveLocation(ctx, cmd, cfg, c)
	if err != nil {
		return err
	}
	p, a, err := build(cfg, loc)
	if err != nil {
		return err
	}
	w, err := call(ctx, c, p)
	if err != nil {
		return err
	}
	res := newWeatherResult(w, loc)
	return emit(cmd, cfg, res, func(out io.Writer) error { return res.writeHuman(out, a) }, nil)
}

func newForecastCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "forecast",
		Short: "날씨 예보(현재·시간별·일별)",
		Long: `Open-Meteo 예보 API(/v1/forecast)다. 위치는 --lat/--lon, --place <이름>, 설정의 기본 위치 순이다.
변수를 하나도 주지 않으면 현재(기온·체감·습도·강수·날씨 코드·바람)와 앞으로 3일의 일별 값을 보인다.
변수 이름은 https://open-meteo.com/en/docs 의 목록 그대로다(틀리면 API의 reason을 그대로 보인다).
weather_code가 있으면 한국어 설명 weather_code_text를 곁들인다.`,
		Example: `  weather-cli forecast --place Seoul
  weather-cli forecast --lat 37.57 --lon 126.98 --hourly temperature_2m,precipitation_probability --days 2
  weather-cli forecast --place 서울특별시 --daily temperature_2m_max,temperature_2m_min --temperature-unit fahrenheit --agent`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return fetch(cmd, func(cfg *config.Config, loc *location) (openmeteo.Params, asked, error) {
				p := baseParams(cmd, cfg, loc)
				p.Current, p.Hourly, p.Daily = strs(cmd, "current"), strs(cmd, "hourly"), strs(cmd, "daily")
				var err error
				if p.ForecastDays, err = intFlag(cmd, "days", 0, 16); err != nil {
					return p, asked{}, err
				}
				if p.PastDays, err = intFlag(cmd, "past-days", 0, 92); err != nil {
					return p, asked{}, err
				}
				if len(p.Current)+len(p.Hourly)+len(p.Daily) == 0 {
					p.Current, p.Daily = defaultForecastCurrent, defaultForecastDaily
					if p.ForecastDays == 0 {
						p.ForecastDays = 3
					}
				}
				return p, asked{p.Current, p.Hourly, p.Daily}, nil
			}, func(ctx context.Context, c *openmeteo.Client, p openmeteo.Params) (*openmeteo.Weather, error) {
				return c.Forecast(ctx, p)
			})
		},
	}
	addLocationFlags(cmd)
	addVarFlags(cmd, true, true, true)
	addUnitFlags(cmd)
	f := cmd.Flags()
	f.Int("days", 0, "예보 일수(1~16, 0이면 API 기본 7일. 변수를 안 주면 3일)")
	f.Int("past-days", 0, "지난 날짜 포함(0~92)")
	f.StringSlice("model", nil, "예보 모델(쉼표로 가른다, 예: icon_seamless,gfs_seamless — 그대로 넘긴다)")
	return cmd
}

func newAirCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "air",
		Short: "대기질(PM10·PM2.5·오존·자외선·AQI 등)",
		Long: `Open-Meteo 대기질 API(/v1/air-quality)다. 위치는 forecast와 같다.
변수를 하나도 주지 않으면 현재의 pm10·pm2_5·ozone·nitrogen_dioxide·uv_index·us_aqi·european_aqi를 보인다.
대기질 API에는 일별 변수가 없다(시간별·현재만).`,
		Example: `  weather-cli air --place Seoul
  weather-cli air --lat 37.57 --lon 126.98 --hourly pm10,pm2_5 --days 2`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return fetch(cmd, func(cfg *config.Config, loc *location) (openmeteo.Params, asked, error) {
				p := baseParams(cmd, cfg, loc)
				p.Current, p.Hourly = strs(cmd, "current"), strs(cmd, "hourly")
				p.Domains, _ = cmd.Flags().GetString("domains")
				var err error
				if p.ForecastDays, err = intFlag(cmd, "days", 0, 7); err != nil {
					return p, asked{}, err
				}
				if p.PastDays, err = intFlag(cmd, "past-days", 0, 92); err != nil {
					return p, asked{}, err
				}
				if len(p.Current)+len(p.Hourly) == 0 {
					p.Current = defaultAirCurrent
				}
				return p, asked{current: p.Current, hourly: p.Hourly}, nil
			}, func(ctx context.Context, c *openmeteo.Client, p openmeteo.Params) (*openmeteo.Weather, error) {
				return c.AirQuality(ctx, p)
			})
		},
	}
	addLocationFlags(cmd)
	addVarFlags(cmd, true, true, false)
	f := cmd.Flags()
	f.Int("days", 0, "예보 일수(1~7, 0이면 API 기본 5일)")
	f.Int("past-days", 0, "지난 날짜 포함(0~92)")
	f.String("domains", "", "auto|cams_europe|cams_global (비우면 API 기본 auto)")
	return cmd
}

var dateRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

func parseDate(flag, s string) (time.Time, error) {
	if !dateRe.MatchString(s) {
		return time.Time{}, argf("--%s는 YYYY-MM-DD여야 합니다: %q", flag, s)
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return time.Time{}, argf("--%s가 올바른 날짜가 아닙니다: %q", flag, s)
	}
	return t, nil
}

func newHistoryCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "history",
		Short: "지난 날짜의 관측 재분석(아카이브)",
		Long: `Open-Meteo 아카이브 API(/v1/archive)다. --start·--end(YYYY-MM-DD)가 필요하다.
1940년부터의 재분석 자료이고 최근 며칠은 아직 없을 수 있다(그 값은 null).
변수를 하나도 주지 않으면 일별 weather_code·최고·최저 기온·강수량을 보인다.`,
		Example: `  weather-cli history --place Seoul --start 2024-07-01 --end 2024-07-07
  weather-cli history --lat 37.57 --lon 126.98 --start 2024-01-01 --end 2024-01-02 --hourly temperature_2m`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return fetch(cmd, func(cfg *config.Config, loc *location) (openmeteo.Params, asked, error) {
				p := baseParams(cmd, cfg, loc)
				p.Hourly, p.Daily = strs(cmd, "hourly"), strs(cmd, "daily")
				start, _ := cmd.Flags().GetString("start")
				end, _ := cmd.Flags().GetString("end")
				if start == "" || end == "" {
					return p, asked{}, argf("--start와 --end(YYYY-MM-DD)가 필요합니다")
				}
				ts, err := parseDate("start", start)
				if err != nil {
					return p, asked{}, err
				}
				te, err := parseDate("end", end)
				if err != nil {
					return p, asked{}, err
				}
				if te.Before(ts) {
					return p, asked{}, argf("--end가 --start보다 앞입니다")
				}
				p.StartDate, p.EndDate = start, end
				if len(p.Hourly)+len(p.Daily) == 0 {
					p.Daily = defaultHistoryDaily
				}
				return p, asked{hourly: p.Hourly, daily: p.Daily}, nil
			}, func(ctx context.Context, c *openmeteo.Client, p openmeteo.Params) (*openmeteo.Weather, error) {
				return c.History(ctx, p)
			})
		},
	}
	addLocationFlags(cmd)
	addVarFlags(cmd, false, true, true)
	addUnitFlags(cmd)
	f := cmd.Flags()
	f.String("start", "", "시작 날짜 YYYY-MM-DD (필수)")
	f.String("end", "", "끝 날짜 YYYY-MM-DD (필수)")
	f.StringSlice("model", nil, "재분석 모델(쉼표로 가른다, 예: era5,ecmwf_ifs — 그대로 넘긴다)")
	return cmd
}
