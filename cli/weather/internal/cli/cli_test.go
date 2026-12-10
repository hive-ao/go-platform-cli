// @author Seok Kyun. Choi.
// @since 2026-12-10
package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hive-ao/go-platform-cli/pkg/guard"
)

// env는 테스트마다 환경을 비우고 가짜 서버·빈 허용 목록을 건다. extra는 설정 YAML에 더한다.
func env(t *testing.T, extra string, h http.HandlerFunc) string {
	t.Helper()
	for _, n := range []string{"WEATHER_CLI_APIKEY", "WEATHER_CLI_CONFIG_DATA", "WEATHER_CLI_AGENT_MODE", "WEATHER_CLI_OUTPUT", "WEATHER_CLI_TIMEOUT",
		"WEATHER_CLI_BASE_URL", "WEATHER_CLI_LANGUAGE", "WEATHER_CLI_LOCATION_NAME", "WEATHER_CLI_LOCATION_LATITUDE", "WEATHER_CLI_LOCATION_LONGITUDE"} {
		t.Setenv(n, "")
	}
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	t.Cleanup(guard.SetPathForTest(filepath.Join(t.TempDir(), "allow.yaml")))
	cfgPath := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(cfgPath, []byte("base_url: "+srv.URL+"\n"+extra), 0o600); err != nil {
		t.Fatal(err)
	}
	return cfgPath
}

func exec(t *testing.T, cfgPath string, args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	cmd := newRootCmd()
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(append([]string{"--config", cfgPath}, args...))
	err := cmd.Execute()
	return out.String(), err
}

type envelope struct {
	Status string          `json:"status"`
	Data   json.RawMessage `json:"data"`
	Meta   struct{ Total int }
}

func agentOut(t *testing.T, s string) (envelope, map[string]any) {
	t.Helper()
	var e envelope
	if err := json.Unmarshal([]byte(s), &e); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, s)
	}
	var d map[string]any
	_ = json.Unmarshal(e.Data, &d)
	return e, d
}

const forecastBody = `{"latitude":37.55,"longitude":127.0,"elevation":38,"utc_offset_seconds":32400,"timezone":"Asia/Seoul","timezone_abbreviation":"GMT+9",
"current_units":{"temperature_2m":"°C","weather_code":"wmo code"},"current":{"time":"2026-12-10T12:00","temperature_2m":3.1,"weather_code":3},
"daily_units":{"temperature_2m_max":"°C"},"daily":{"time":["2026-12-10","2026-12-11"],"weather_code":[0,61],"temperature_2m_max":[5.2,7]}}`

const seoulPlace = `{"results":[{"id":1835848,"name":"서울특별시","latitude":37.566,"longitude":126.9784,"country":"대한민국","admin1":"서울","timezone":"Asia/Seoul"}]}`

func TestForecastByCoordinates(t *testing.T) {
	cfg := env(t, "", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/forecast" {
			t.Errorf("path = %s", r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("latitude") != "37.57" || q.Get("longitude") != "126.98" || q.Get("hourly") != "temperature_2m,precipitation" ||
			q.Get("forecast_days") != "2" || q.Get("timezone") != "auto" || q.Get("temperature_unit") != "fahrenheit" || q.Get("models") != "icon_seamless" {
			t.Errorf("query = %v", q)
		}
		if q.Has("current") || q.Has("daily") {
			t.Errorf("기본 변수를 섞었다: %v", q)
		}
		_, _ = w.Write([]byte(forecastBody))
	})
	out, err := exec(t, cfg, "forecast", "--lat", "37.57", "--lon", "126.98", "--hourly", "temperature_2m,precipitation",
		"--days", "2", "--temperature-unit", "fahrenheit", "--model", "icon_seamless", "--agent")
	if err != nil {
		t.Fatal(err)
	}
	e, d := agentOut(t, out)
	if e.Status != "success" || d["attribution"] != "Weather data by Open-Meteo.com, CC BY 4.0" {
		t.Errorf("out = %s", out)
	}
	if d["timezone"] != "Asia/Seoul" || d["latitude"] != 37.55 {
		t.Errorf("data = %v", d)
	}
	cur := d["current"].(map[string]any)
	if cur["weather_code_text"] != "흐림" {
		t.Errorf("current = %v", cur)
	}
	daily := d["daily"].(map[string]any)
	if txt := daily["weather_code_text"].([]any); txt[0] != "맑음" || txt[1] != "약한 비" {
		t.Errorf("daily text = %v", txt)
	}
}

func TestForecastDefaultVariables(t *testing.T) {
	cfg := env(t, "", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if !strings.Contains(q.Get("current"), "temperature_2m") || !strings.Contains(q.Get("daily"), "temperature_2m_max") || q.Get("forecast_days") != "3" {
			t.Errorf("query = %v", q)
		}
		_, _ = w.Write([]byte(forecastBody))
	})
	if _, err := exec(t, cfg, "forecast", "--lat", "1", "--lon", "2", "--agent"); err != nil {
		t.Fatal(err)
	}
}

func TestForecastPlaceGeocodesFirst(t *testing.T) {
	var geocoded bool
	cfg := env(t, "language: ja\n", func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/search":
			geocoded = true
			q := r.URL.Query()
			if q.Get("name") != "서울특별시" || q.Get("count") != "1" || q.Get("language") != "ja" {
				t.Errorf("geocode query = %v", q)
			}
			_, _ = w.Write([]byte(seoulPlace))
		case "/v1/forecast":
			if !geocoded {
				t.Error("지오코딩 전에 예보를 불렀다")
			}
			q := r.URL.Query()
			if q.Get("latitude") != "37.566" || q.Get("longitude") != "126.9784" {
				t.Errorf("forecast query = %v", q)
			}
			_, _ = w.Write([]byte(forecastBody))
		default:
			t.Errorf("unexpected %s", r.URL.Path)
		}
	})
	out, err := exec(t, cfg, "forecast", "--place", "서울특별시", "--agent")
	if err != nil {
		t.Fatal(err)
	}
	_, d := agentOut(t, out)
	p := d["place"].(map[string]any)
	if p["name"] != "서울특별시" || p["admin1"] != "서울" {
		t.Errorf("place = %v", p)
	}
}

func TestPlaceNotFoundGuidesAndExitCode(t *testing.T) {
	cfg := env(t, "", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"generationtime_ms":0.3}`)) // 「서울」은 결과 없이 온다
	})
	for _, args := range [][]string{{"forecast", "--place", "서울"}, {"geocode", "서울"}} {
		_, err := exec(t, cfg, append(args, "--agent")...)
		if err == nil {
			t.Fatalf("%v: 빈 결과가 통과했다", args)
		}
		code, exit := classify(err)
		if code != "not_found" || exit != 4 {
			t.Errorf("%v: classify = %s %d (%v)", args, code, exit, err)
		}
		if !strings.Contains(err.Error(), "서울특별시") || !strings.Contains(err.Error(), "영문 이름이나 행정구역 전체 이름") {
			t.Errorf("%v: 안내가 없다: %v", args, err)
		}
	}
}

func TestDefaultLocationFromConfigIsNotPrinted(t *testing.T) {
	cfg := env(t, "location:\n  name: 우리집\n  latitude: 37.123456\n  longitude: 127.654321\n", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("latitude") != "37.123456" || q.Get("longitude") != "127.654321" {
			t.Errorf("query = %v", q)
		}
		_, _ = w.Write([]byte(forecastBody))
	})
	for _, args := range [][]string{{"forecast", "--agent"}, {"forecast"}, {"forecast", "--json"}} {
		out, err := exec(t, cfg, args...)
		if err != nil {
			t.Fatal(err)
		}
		for _, leak := range []string{"37.55", "127.0", "37.123456", "127.654321", "우리집", `"latitude"`, `"elevation"`} {
			if strings.Contains(out, leak) {
				t.Errorf("%v: 위치가 출력에 샜다 %q\n%s", args, leak, out)
			}
		}
	}
	// auth status도 값은 싣지 않고 설정 여부만 보인다
	out, err := exec(t, cfg, "auth", "status", "--agent")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "37.12") || strings.Contains(out, "우리집") || !strings.Contains(out, `"default_location_set": true`) {
		t.Errorf("status = %s", out)
	}
}

func TestNoLocationAndBadLocation(t *testing.T) {
	cfg := env(t, "", func(w http.ResponseWriter, r *http.Request) { t.Errorf("호출되면 안 된다: %s", r.URL) })
	cases := [][]string{
		{"forecast"},
		{"forecast", "--lat", "1"},
		{"forecast", "--lat", "91", "--lon", "0"},
		{"forecast", "--lat", "0", "--lon", "181"},
		{"forecast", "--lat", "1", "--lon", "2", "--place", "Seoul"},
		{"forecast", "--lat", "1", "--lon", "2", "--days", "17"},
		{"air", "--lat", "1", "--lon", "2", "--days", "8"},
		{"history", "--lat", "1", "--lon", "2"},
		{"history", "--lat", "1", "--lon", "2", "--start", "2024-02-30", "--end", "2024-03-01"},
		{"history", "--lat", "1", "--lon", "2", "--start", "2024-03-02", "--end", "2024-03-01"},
		{"geocode", "x", "--count", "0"},
	}
	for _, args := range cases {
		_, err := exec(t, cfg, append(args, "--agent")...)
		if err == nil {
			t.Errorf("%v: 통과했다", args)
			continue
		}
		if code, exit := classify(err); code != "invalid_argument" || exit != 3 {
			t.Errorf("%v: classify = %s %d (%v)", args, code, exit, err)
		}
	}
}

func TestAir(t *testing.T) {
	cfg := env(t, "", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/air-quality" {
			t.Errorf("path = %s", r.URL.Path)
		}
		q := r.URL.Query()
		if !strings.Contains(q.Get("current"), "pm2_5") || q.Get("domains") != "cams_global" || q.Get("latitude") != "37.5" {
			t.Errorf("query = %v", q)
		}
		_, _ = w.Write([]byte(`{"latitude":37.5,"longitude":127,"utc_offset_seconds":32400,"timezone":"Asia/Seoul","current_units":{"pm10":"μg/m³"},"current":{"time":"t","pm10":21.4,"pm2_5":9.1}}`))
	})
	out, err := exec(t, cfg, "air", "--lat", "37.5", "--lon", "127", "--domains", "cams_global", "--agent")
	if err != nil {
		t.Fatal(err)
	}
	_, d := agentOut(t, out)
	if d["current"].(map[string]any)["pm10"] != 21.4 || d["attribution"] == "" {
		t.Errorf("data = %v", d)
	}
}

func TestHistory(t *testing.T) {
	cfg := env(t, "", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/archive" {
			t.Errorf("path = %s", r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("start_date") != "2024-07-01" || q.Get("end_date") != "2024-07-02" || !strings.Contains(q.Get("daily"), "precipitation_sum") || q.Get("timezone") != "auto" {
			t.Errorf("query = %v", q)
		}
		_, _ = w.Write([]byte(`{"latitude":37.5,"longitude":127,"utc_offset_seconds":32400,"timezone":"Asia/Seoul","daily_units":{"precipitation_sum":"mm"},"daily":{"time":["2024-07-01","2024-07-02"],"weather_code":[63,3],"precipitation_sum":[30.1,null]}}`))
	})
	out, err := exec(t, cfg, "history", "--lat", "37.5", "--lon", "127", "--start", "2024-07-01", "--end", "2024-07-02", "--agent")
	if err != nil {
		t.Fatal(err)
	}
	_, d := agentOut(t, out)
	daily := d["daily"].(map[string]any)
	if daily["weather_code_text"].([]any)[0] != "비" || daily["precipitation_sum"].([]any)[1] != nil {
		t.Errorf("daily = %v", daily)
	}
}

func TestGeocodeCommand(t *testing.T) {
	cfg := env(t, "", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.URL.Path != "/v1/search" || q.Get("name") != "Seoul" || q.Get("count") != "3" || q.Get("language") != "ko" || q.Get("countryCode") != "KR" {
			t.Errorf("%s %v", r.URL.Path, q)
		}
		_, _ = w.Write([]byte(seoulPlace))
	})
	out, err := exec(t, cfg, "geocode", "Seoul", "--count", "3", "--country-code", "kr", "--agent")
	if err != nil {
		t.Fatal(err)
	}
	e, d := agentOut(t, out)
	if e.Meta.Total != 1 || d["attribution"] == nil || !strings.Contains(string(e.Data), "서울특별시") {
		t.Errorf("out = %s", out)
	}
}

func TestHumanOutputEndsWithAttribution(t *testing.T) {
	cfg := env(t, "", func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(forecastBody)) })
	for _, args := range [][]string{{"forecast", "--lat", "1", "--lon", "2"}, {"geocode", "x"}} {
		if args[0] == "geocode" {
			cfg = env(t, "", func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(seoulPlace)) })
		}
		out, err := exec(t, cfg, args...)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasSuffix(out, "Weather data by Open-Meteo.com, CC BY 4.0\n") {
			t.Errorf("%v: 끝이 출처가 아니다:\n%s", args, out)
		}
	}
	cfg = env(t, "", func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(forecastBody)) })
	out, _ := exec(t, cfg, "forecast", "--lat", "1", "--lon", "2")
	for _, want := range []string{"[현재]", "temperature_2m", "3.1 °C", "흐림", "[일별]", "temperature_2m_max (°C)"} {
		if !strings.Contains(out, want) {
			t.Errorf("사람용 출력에 %q 없음:\n%s", want, out)
		}
	}
	out, _ = exec(t, cfg, "forecast", "--lat", "1", "--lon", "2", "--yaml")
	if !strings.Contains(out, "attribution: Weather data by Open-Meteo.com, CC BY 4.0") {
		t.Errorf("yaml에 출처가 없다:\n%s", out)
	}
}

func TestQuotaAndAPIReason(t *testing.T) {
	var status int
	var body string
	cfg := env(t, "", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	})
	cases := []struct {
		status     int
		body, code string
		exit       int
		contains   string
	}{
		{429, `{"error":true,"reason":"Daily API request limit exceeded. Please try again tomorrow."}`, "quota", 5, "하루 10,000회"},
		{400, `{"error":true,"reason":"Cannot initialize WeatherVariable from invalid String value foo for key hourly"}`, "invalid_argument", 3, "invalid String value foo"},
		{400, `{"error":true,"reason":"The supplied API key is invalid."}`, "auth", 2, "API key is invalid"},
	}
	for _, tc := range cases {
		status, body = tc.status, tc.body
		_, err := exec(t, cfg, "forecast", "--lat", "1", "--lon", "2", "--hourly", "foo", "--agent")
		if err == nil {
			t.Fatal("오류가 아니다")
		}
		code, exit := classify(err)
		if code != tc.code || exit != tc.exit || !strings.Contains(err.Error(), tc.contains) {
			t.Errorf("status %d: classify = %s %d, err = %v", tc.status, code, exit, err)
		}
	}
}

func TestAPICommandGate(t *testing.T) {
	var gotPath string
	cfg := env(t, "", func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.Method + " " + r.URL.RequestURI()
		_, _ = w.Write([]byte(`{"elevation":[38]}`))
	})
	out, err := exec(t, cfg, "api", "v1/elevation", "-f", "latitude=37.5", "-f", "longitude=127", "--agent")
	if err != nil {
		t.Fatal(err)
	}
	if gotPath != "GET /v1/elevation?latitude=37.5&longitude=127" {
		t.Errorf("gotPath = %s", gotPath)
	}
	_, d := agentOut(t, out)
	if d["response"].(map[string]any)["elevation"] == nil || d["attribution"] == nil {
		t.Errorf("out = %s", out)
	}
	// POST는 허용 목록이 없으면 막히고, DELETE는 늘 막힌다.
	for _, m := range []string{"POST", "PUT", "PATCH", "DELETE"} {
		_, err := exec(t, cfg, "api", "v1/forecast", "-X", m, "--agent")
		if err == nil {
			t.Errorf("%s가 열렸다", m)
			continue
		}
		if code, exit := classify(err); code != guard.Code || exit != 2 {
			t.Errorf("%s: classify = %s %d (%v)", m, code, exit, err)
		}
	}
	if _, err := exec(t, cfg, "api", "https://evil.example/x", "--agent"); err == nil {
		t.Error("절대 URL이 통과했다")
	}
}

func TestAuthStatus(t *testing.T) {
	cfg := env(t, "", func(w http.ResponseWriter, r *http.Request) {
		if q := r.URL.Query(); q.Get("latitude") != "0" || q.Get("longitude") != "0" {
			t.Errorf("verify가 (0,0)이 아닌 곳을 불렀다: %v", q)
		}
		_, _ = w.Write([]byte(`{"utc_offset_seconds":0,"current":{"temperature_2m":25}}`))
	})
	out, err := exec(t, cfg, "auth", "status", "--verify", "--agent")
	if err != nil {
		t.Fatal(err)
	}
	_, d := agentOut(t, out)
	if d["mode"] != "free" || d["description"] != "키 없음(무료·비상업 조건)" || d["verified"] != true {
		t.Errorf("status = %v", d)
	}

	t.Setenv("WEATHER_CLI_APIKEY", "commercial-secret-1234")
	out, err = exec(t, cfg, "auth", "status", "--agent")
	if err != nil {
		t.Fatal(err)
	}
	_, d = agentOut(t, out)
	if d["mode"] != "commercial" || d["description"] != "상업 키 사용" || d["apikey"] != "****1234" || d["apikey_source"] != "env" {
		t.Errorf("status = %v", d)
	}
	if strings.Contains(out, "commercial-secret") {
		t.Errorf("키가 샜다: %s", out)
	}
}

func TestAPIKeyAddsParameterAndNeverLeaks(t *testing.T) {
	cfg := env(t, "apikey: file-secret-5678\n", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("apikey") != "file-secret-5678" {
			t.Errorf("apikey = %q", r.URL.Query().Get("apikey"))
		}
		w.WriteHeader(400)
		_, _ = w.Write([]byte(`{"error":true,"reason":"The supplied API key is invalid."}`))
	})
	_, err := exec(t, cfg, "forecast", "--lat", "1", "--lon", "2", "--agent")
	if err == nil || strings.Contains(err.Error(), "file-secret-5678") {
		t.Errorf("err = %v", err)
	}
}
