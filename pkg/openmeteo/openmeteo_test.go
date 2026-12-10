// @author Seok Kyun. Choi.
// @since 2026-12-10
package openmeteo

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// rtFunc는 네트워크 없이 요청 주소만 잡는 전송 계층이다.
type rtFunc func(*http.Request) (*http.Response, error)

func (f rtFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func capture(t *testing.T, got *[]string) *http.Client {
	t.Helper()
	return &http.Client{Transport: rtFunc(func(r *http.Request) (*http.Response, error) {
		*got = append(*got, r.URL.String())
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{}`)), Header: http.Header{}, Request: r}, nil
	})}
}

func TestEndpointDependsOnAPIKey(t *testing.T) {
	free := New(Options{})
	paid := New(Options{APIKey: "KEY"})
	cases := map[Service][2]string{
		ServiceForecast:   {"https://api.open-meteo.com", "https://customer-api.open-meteo.com"},
		ServiceGeocoding:  {"https://geocoding-api.open-meteo.com", "https://customer-geocoding-api.open-meteo.com"},
		ServiceAirQuality: {"https://air-quality-api.open-meteo.com", "https://customer-air-quality-api.open-meteo.com"},
		ServiceArchive:    {"https://archive-api.open-meteo.com", "https://customer-archive-api.open-meteo.com"},
	}
	for s, want := range cases {
		if got := free.Endpoint(s); got != want[0] {
			t.Errorf("%s 무료 = %s, want %s", s, got, want[0])
		}
		if got := paid.Endpoint(s); got != want[1] {
			t.Errorf("%s 상업 = %s, want %s", s, got, want[1])
		}
	}
	if free.Commercial() || !paid.Commercial() {
		t.Error("Commercial")
	}
}

func TestRequestURLByKey(t *testing.T) {
	var got []string
	hc := capture(t, &got)
	free := New(Options{HTTPClient: hc})
	paid := New(Options{HTTPClient: hc, APIKey: "KEY"})
	p := Params{Latitude: 37.5, Longitude: 127}
	for _, c := range []*Client{free, paid} {
		if _, err := c.Forecast(context.Background(), p); err != nil {
			t.Fatal(err)
		}
	}
	if !strings.HasPrefix(got[0], "https://api.open-meteo.com/v1/forecast?") || strings.Contains(got[0], "apikey") {
		t.Errorf("무료 요청 = %s", got[0])
	}
	if !strings.HasPrefix(got[1], "https://customer-api.open-meteo.com/v1/forecast?") || !strings.Contains(got[1], "apikey=KEY") {
		t.Errorf("상업 요청 = %s", got[1])
	}
}

func TestEachResourceHostAndPath(t *testing.T) {
	var got []string
	c := New(Options{HTTPClient: capture(t, &got)})
	ctx := context.Background()
	p := Params{Latitude: 1, Longitude: 2, StartDate: "2024-01-01", EndDate: "2024-01-02"}
	if _, err := c.AirQuality(ctx, p); err != nil {
		t.Fatal(err)
	}
	if _, err := c.History(ctx, p); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Geocode(ctx, "Seoul", GeocodeOptions{}); err != nil {
		t.Fatal(err)
	}
	for i, want := range []string{
		"https://air-quality-api.open-meteo.com/v1/air-quality?",
		"https://archive-api.open-meteo.com/v1/archive?",
		"https://geocoding-api.open-meteo.com/v1/search?",
	} {
		if !strings.HasPrefix(got[i], want) {
			t.Errorf("요청 %d = %s, want 접두 %s", i, got[i], want)
		}
	}
}

func TestForecastParamsAndDecode(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/forecast" {
			t.Errorf("path = %s", r.URL.Path)
		}
		q := r.URL.Query()
		want := map[string]string{
			"latitude": "37.5", "longitude": "127", "hourly": "temperature_2m,precipitation",
			"daily": "temperature_2m_max", "current": "temperature_2m", "forecast_days": "3", "past_days": "1",
			"timezone": "auto", "temperature_unit": "fahrenheit", "wind_speed_unit": "ms",
			"precipitation_unit": "inch", "models": "icon_seamless,gfs_seamless", "extra": "x",
		}
		for k, v := range want {
			if q.Get(k) != v {
				t.Errorf("%s = %q, want %q", k, q.Get(k), v)
			}
		}
		if q.Has("domains") || q.Has("start_date") {
			t.Errorf("빈 값을 보냈다: %v", q)
		}
		_, _ = w.Write([]byte(`{"latitude":37.5,"longitude":127,"elevation":38,"utc_offset_seconds":32400,"timezone":"Asia/Seoul","timezone_abbreviation":"GMT+9",
"current_units":{"temperature_2m":"°C"},"current":{"time":"2026-12-10T12:00","temperature_2m":3.1},
"hourly_units":{"temperature_2m":"°C"},"hourly":{"time":["a","b"],"temperature_2m":[1.5,2.5]}}`))
	}))
	defer srv.Close()
	c := New(Options{BaseURL: srv.URL})
	w, err := c.Forecast(context.Background(), Params{
		Latitude: 37.5, Longitude: 127,
		Hourly: []string{"temperature_2m", "precipitation"}, Daily: []string{"temperature_2m_max"}, Current: []string{"temperature_2m"},
		ForecastDays: 3, PastDays: 1, Timezone: "auto",
		TemperatureUnit: "fahrenheit", WindSpeedUnit: "ms", PrecipitationUnit: "inch",
		Models: []string{"icon_seamless", "gfs_seamless"}, Extra: map[string][]string{"extra": {"x"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if *w.Latitude != 37.5 || w.Timezone != "Asia/Seoul" || w.UTCOffsetSeconds != 32400 {
		t.Errorf("w = %+v", w)
	}
	if w.CurrentUnits["temperature_2m"] != "°C" || w.Current["temperature_2m"] != 3.1 {
		t.Errorf("current = %v %v", w.CurrentUnits, w.Current)
	}
	if h, _ := w.Hourly["temperature_2m"].([]any); len(h) != 2 || h[1] != 2.5 {
		t.Errorf("hourly = %v", w.Hourly)
	}
	if got := SortedKeys(w.Hourly); got[0] != "time" || got[1] != "temperature_2m" {
		t.Errorf("SortedKeys = %v", got)
	}
}

func TestHistoryRequiresDates(t *testing.T) {
	c := New(Options{})
	if _, err := c.History(context.Background(), Params{}); err == nil {
		t.Error("날짜 없이 통과")
	}
}

func TestGeocode(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/search" {
			t.Errorf("path = %s", r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("name") != "서울특별시" || q.Get("count") != "2" || q.Get("language") != "ko" || q.Get("countryCode") != "KR" || q.Get("format") != "json" {
			t.Errorf("query = %v", q)
		}
		_, _ = w.Write([]byte(`{"results":[{"id":1835848,"name":"서울특별시","latitude":37.566,"longitude":126.9784,"elevation":38,"country_code":"KR","country":"대한민국","admin1":"서울","timezone":"Asia/Seoul","population":10349312}],"generationtime_ms":0.5}`))
	}))
	defer srv.Close()
	c := New(Options{BaseURL: srv.URL})
	ps, err := c.Geocode(context.Background(), "서울특별시", GeocodeOptions{Count: 2, Language: "ko", CountryCode: "KR"})
	if err != nil {
		t.Fatal(err)
	}
	if len(ps) != 1 || ps[0].Name != "서울특별시" || ps[0].Latitude != 37.566 || ps[0].Timezone != "Asia/Seoul" {
		t.Errorf("ps = %+v", ps)
	}
	if _, err := c.Geocode(context.Background(), "  ", GeocodeOptions{}); err == nil {
		t.Error("빈 지명 통과")
	}
}

func TestGeocodeEmptyIsNotAnError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"generationtime_ms":0.4}`))
	}))
	defer srv.Close()
	ps, err := New(Options{BaseURL: srv.URL}).Geocode(context.Background(), "서울", GeocodeOptions{})
	if err != nil || len(ps) != 0 {
		t.Errorf("ps=%v err=%v", ps, err)
	}
}

func TestAPIErrors(t *testing.T) {
	cases := []struct {
		status int
		body   string
		want   []string
	}{
		{400, `{"error":true,"reason":"Latitude must be in range of -90 to 90°. Given: 95.0."}`, []string{"HTTP 400", "Latitude must be in range"}},
		{400, `{"error":true,"reason":"Cannot initialize WeatherVariable from invalid String value foo for key hourly"}`, []string{"invalid String value foo"}},
		{429, `{"error":true,"reason":"Daily API request limit exceeded. Please try again tomorrow."}`, []string{"HTTP 429", "하루 10,000회", "Daily API request limit"}},
		{500, `oops`, []string{"HTTP 500"}},
	}
	for _, tc := range cases {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(tc.status)
			_, _ = w.Write([]byte(tc.body))
		}))
		_, err := New(Options{BaseURL: srv.URL}).Forecast(context.Background(), Params{})
		srv.Close()
		var ae *APIError
		if !errors.As(err, &ae) || ae.StatusCode != tc.status {
			t.Fatalf("err = %v", err)
		}
		for _, w := range tc.want {
			if !strings.Contains(err.Error(), w) {
				t.Errorf("%q에 %q 없음", err.Error(), w)
			}
		}
	}
}

func TestRawRoutesAndStripsAPIKey(t *testing.T) {
	var got []string
	c := New(Options{HTTPClient: capture(t, &got), APIKey: "KEY"})
	q := map[string][]string{"apikey": {"ATTACKER"}, "name": {"x"}}
	if _, err := c.Raw(context.Background(), "GET", "/v1/search", q, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Raw(context.Background(), "GET", "v1/marine", nil, nil); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(got[0], "https://customer-geocoding-api.open-meteo.com/v1/search?") || strings.Contains(got[0], "ATTACKER") || !strings.Contains(got[0], "apikey=KEY") {
		t.Errorf("요청 = %s", got[0])
	}
	if !strings.HasPrefix(got[1], "https://customer-marine-api.open-meteo.com/v1/marine?") {
		t.Errorf("요청 = %s", got[1])
	}
	if _, err := c.Raw(context.Background(), "DELETE", "v1/forecast", nil, nil); err == nil {
		t.Error("DELETE를 보냈다")
	}
}

func TestServiceOf(t *testing.T) {
	cases := map[string]Service{
		"v1/forecast": ServiceForecast, "/v1/air-quality": ServiceAirQuality, "v1/archive": ServiceArchive,
		"v1/search": ServiceGeocoding, "v1/get": ServiceGeocoding, "v1/elevation": ServiceForecast,
		"v1/ensemble": ServiceEnsemble, "v1/flood": ServiceFlood, "v1/climate": ServiceClimate,
		"v1/gfs": ServiceForecast, "x": ServiceForecast,
	}
	for p, want := range cases {
		if got := ServiceOf(p); got != want {
			t.Errorf("ServiceOf(%q) = %s, want %s", p, got, want)
		}
	}
}

func TestErrorNeverCarriesKey(t *testing.T) {
	hc := &http.Client{Transport: rtFunc(func(r *http.Request) (*http.Response, error) {
		return nil, errors.New("dial failed for " + r.URL.String())
	})}
	_, err := New(Options{HTTPClient: hc, APIKey: "SECRETKEY"}).Forecast(context.Background(), Params{})
	if err == nil || strings.Contains(err.Error(), "SECRETKEY") {
		t.Errorf("err = %v", err)
	}
}

func TestWeatherCodeText(t *testing.T) {
	if WeatherCodeText(0) != "맑음" || WeatherCodeText(95) != "뇌우" || WeatherCodeText(12345) != "" {
		t.Error("WeatherCodeText")
	}
}
