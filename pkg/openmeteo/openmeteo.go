// @author Seok Kyun. Choi.
// @since 2026-12-10

// Package openmeteo는 Open-Meteo(https://open-meteo.com) 날씨 API의 읽기 전용
// 클라이언트다. 예보(forecast)·지오코딩(geocoding)·대기질(air quality)·과거
// 관측 재분석(archive)을 타입 있는 메서드로, 그 밖의 API(marine·flood·climate·
// ensemble 등)는 Raw로 덮는다. 이 API에는 쓰기가 없고 클라이언트에 Delete* 도 없다
// (Raw도 DELETE를 거부한다).
//
// 키 없이 부르면 무료 주소(비상업 조건, 하루 10,000회·시간 5,000회·분 600회)로,
// APIKey가 있으면 상업용 주소(customer-*)로 바뀐다. 키는 쿼리 문자열
// (apikey=)로만 보내고 오류·로그에 싣지 않는다. 자료는 CC BY 4.0이라 사용처가
// Attribution을 표기해야 한다.
package openmeteo

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Attribution은 Open-Meteo 자료를 보일 때 함께 적어야 하는 출처 표기(CC BY 4.0)다.
const Attribution = "Weather data by Open-Meteo.com, CC BY 4.0"

// Service는 Open-Meteo의 API 묶음(주소가 다르다)이다.
type Service string

// 지원하는 API 묶음.
const (
	ServiceForecast   Service = "forecast"
	ServiceGeocoding  Service = "geocoding"
	ServiceAirQuality Service = "air-quality"
	ServiceArchive    Service = "archive"
	ServiceMarine     Service = "marine"
	ServiceFlood      Service = "flood"
	ServiceClimate    Service = "climate"
	ServiceEnsemble   Service = "ensemble"
)

// hosts는 무료 주소의 호스트다. 상업용은 앞에 "customer-"가 붙고 문법은 같다.
var hosts = map[Service]string{
	ServiceForecast:   "api.open-meteo.com",
	ServiceGeocoding:  "geocoding-api.open-meteo.com",
	ServiceAirQuality: "air-quality-api.open-meteo.com",
	ServiceArchive:    "archive-api.open-meteo.com",
	ServiceMarine:     "marine-api.open-meteo.com",
	ServiceFlood:      "flood-api.open-meteo.com",
	ServiceClimate:    "climate-api.open-meteo.com",
	ServiceEnsemble:   "ensemble-api.open-meteo.com",
}

// routes는 Raw가 경로(첫 두 마디)로 API 묶음을 고르는 표다. 없으면 예보 주소다.
var routes = map[string]Service{
	"v1/forecast":    ServiceForecast,
	"v1/elevation":   ServiceForecast,
	"v1/search":      ServiceGeocoding,
	"v1/get":         ServiceGeocoding,
	"v1/air-quality": ServiceAirQuality,
	"v1/archive":     ServiceArchive,
	"v1/marine":      ServiceMarine,
	"v1/flood":       ServiceFlood,
	"v1/climate":     ServiceClimate,
	"v1/ensemble":    ServiceEnsemble,
}

// Options는 클라이언트 설정이다.
type Options struct {
	// APIKey는 상업용 키(선택)다. 있으면 customer-* 주소로 부른다.
	APIKey string
	// BaseURL이 있으면 모든 API 묶음이 이 주소(예: 가짜 서버·프록시) 아래의
	// 같은 경로(/v1/forecast …)로 간다. 키가 이 주소로 가므로 믿는 곳만 적는다.
	BaseURL string
	// Timeout은 요청 한 건의 제한이다(기본 30초). HTTPClient가 있으면 무시한다.
	Timeout time.Duration
	// HTTPClient는 기본 http.Client 대신 쓸 클라이언트다.
	HTTPClient *http.Client
}

// Client는 Open-Meteo 클라이언트다.
type Client struct {
	key   string
	base  string
	httpc *http.Client
}

// New는 클라이언트를 만든다. 요청은 보내지 않는다. 키는 없어도 된다.
func New(o Options) *Client {
	hc := o.HTTPClient
	if hc == nil {
		t := o.Timeout
		if t <= 0 {
			t = 30 * time.Second
		}
		hc = &http.Client{Timeout: t}
	}
	return &Client{key: strings.TrimSpace(o.APIKey), base: strings.TrimRight(o.BaseURL, "/"), httpc: hc}
}

// Commercial은 상업용 키로 부르는지다.
func (c *Client) Commercial() bool { return c.key != "" }

// Endpoint는 API 묶음의 기본 주소(경로 앞까지)다. 키가 있으면 customer-* 주소다.
func (c *Client) Endpoint(s Service) string {
	if c.base != "" {
		return c.base
	}
	h, ok := hosts[s]
	if !ok {
		h = hosts[ServiceForecast]
	}
	if c.key != "" {
		h = "customer-" + h
	}
	return "https://" + h
}

// ServiceOf는 Raw 경로가 가는 API 묶음이다(모르는 경로는 예보 주소).
func ServiceOf(path string) Service {
	segs := strings.SplitN(strings.Trim(path, "/"), "/", 3)
	if len(segs) >= 2 {
		if s, ok := routes[segs[0]+"/"+segs[1]]; ok {
			return s
		}
	}
	return ServiceForecast
}

// APIError는 2xx가 아닌 응답이다.
type APIError struct {
	StatusCode int
	// Reason은 오류 본문(reason)의 설명이다. 없으면 비어 있다.
	Reason string
}

// Error는 error 인터페이스를 구현한다. 키는 싣지 않는다.
func (e *APIError) Error() string {
	msg := fmt.Sprintf("open-meteo: HTTP %d", e.StatusCode)
	if e.Reason != "" {
		msg += ": " + e.Reason
	}
	if e.StatusCode == http.StatusTooManyRequests {
		msg += " — 호출 한도(무료: 하루 10,000회·시간 5,000회·분 600회)를 넘었습니다. 한도가 풀릴 때까지 기다리거나 상업용 키(apikey)를 설정하세요"
	}
	return msg
}

// Response는 원본 응답이다.
type Response struct {
	Status int
	Body   []byte
}

// Raw는 요청을 그대로 보낸다. path는 주소 뒤 경로(예: "v1/forecast")이고 API 묶음은
// 경로로 고른다. DELETE는 어떤 경우에도 보내지 않는다. POST 등을 열지는 호출 쪽
// (CLI의 허용 목록)이 정한다. query의 apikey는 버리고 클라이언트의 키를 쓴다.
func (c *Client) Raw(ctx context.Context, method, path string, query url.Values, body []byte) (*Response, error) {
	return c.do(ctx, ServiceOf(path), method, path, query, body)
}

func (c *Client) do(ctx context.Context, svc Service, method, path string, query url.Values, body []byte) (*Response, error) {
	if method == "" {
		method = http.MethodGet
	}
	method = strings.ToUpper(method)
	if method == http.MethodDelete {
		return nil, errors.New("open-meteo: DELETE는 보내지 않습니다")
	}
	q := url.Values{}
	for k, vs := range query {
		if strings.EqualFold(k, "apikey") {
			continue
		}
		q[k] = vs
	}
	if c.key != "" {
		q.Set("apikey", c.key)
	}
	u := c.Endpoint(svc) + "/" + strings.TrimLeft(path, "/")
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	var rd io.Reader
	if len(body) > 0 {
		rd = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, u, rd)
	if err != nil {
		return nil, c.redact(err)
	}
	if rd != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")
	resp, err := c.httpc.Do(req)
	if err != nil {
		return nil, c.redact(err)
	}
	defer resp.Body.Close()
	rb, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return nil, fmt.Errorf("open-meteo: 응답을 읽을 수 없습니다: %w", err)
	}
	out := &Response{Status: resp.StatusCode, Body: rb}
	if resp.StatusCode/100 != 2 {
		ae := &APIError{StatusCode: resp.StatusCode}
		var eb struct {
			Reason string `json:"reason"`
		}
		if json.Unmarshal(rb, &eb) == nil {
			ae.Reason = eb.Reason
		}
		return out, ae
	}
	return out, nil
}

// redact는 전송 오류 문구(요청 주소를 담는다)에 키가 섞여 들어가지 않게 한다.
// 원인 오류는 잇지 않는다 — 시간 초과 같은 net.Error 성질은 그대로 보존한다.
func (c *Client) redact(err error) error {
	if c.key == "" || !strings.Contains(err.Error(), c.key) {
		return err
	}
	return &redacted{msg: strings.ReplaceAll(err.Error(), c.key, "***"), err: err}
}

type redacted struct {
	msg string
	err error
}

func (r *redacted) Error() string { return r.msg }

// Timeout·Temporary는 원인이 net.Error면 그 값을 따른다(시간 초과 분류용).
func (r *redacted) Timeout() bool {
	var t interface{ Timeout() bool }
	return errors.As(r.err, &t) && t.Timeout()
}
func (r *redacted) Temporary() bool { return false }

func (c *Client) getJSON(ctx context.Context, svc Service, path string, q url.Values, out any) error {
	resp, err := c.do(ctx, svc, http.MethodGet, path, q, nil)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(resp.Body, out); err != nil {
		return fmt.Errorf("open-meteo: 응답을 해석할 수 없습니다: %w", err)
	}
	return nil
}

// Weather는 예보·대기질·과거 관측 응답이다. 변수 값은 API의 모양 그대로다:
// Hourly·Daily는 "time"과 변수 이름을 키로 한 같은 길이의 배열, Current는 단일 값이다.
type Weather struct {
	Latitude             *float64          `json:"latitude,omitempty" yaml:"latitude,omitempty"`
	Longitude            *float64          `json:"longitude,omitempty" yaml:"longitude,omitempty"`
	Elevation            *float64          `json:"elevation,omitempty" yaml:"elevation,omitempty"`
	GenerationTimeMS     float64           `json:"generationtime_ms,omitempty" yaml:"generationtime_ms,omitempty"`
	UTCOffsetSeconds     int               `json:"utc_offset_seconds" yaml:"utc_offset_seconds"`
	Timezone             string            `json:"timezone,omitempty" yaml:"timezone,omitempty"`
	TimezoneAbbreviation string            `json:"timezone_abbreviation,omitempty" yaml:"timezone_abbreviation,omitempty"`
	CurrentUnits         map[string]string `json:"current_units,omitempty" yaml:"current_units,omitempty"`
	Current              map[string]any    `json:"current,omitempty" yaml:"current,omitempty"`
	HourlyUnits          map[string]string `json:"hourly_units,omitempty" yaml:"hourly_units,omitempty"`
	Hourly               map[string]any    `json:"hourly,omitempty" yaml:"hourly,omitempty"`
	DailyUnits           map[string]string `json:"daily_units,omitempty" yaml:"daily_units,omitempty"`
	Daily                map[string]any    `json:"daily,omitempty" yaml:"daily,omitempty"`
}

// Params는 예보·대기질·과거 관측 공통 질의 매개변수다. 빈 값은 보내지 않는다.
type Params struct {
	Latitude, Longitude float64
	// Hourly·Daily·Current는 변수 이름 목록이다(API가 이름을 검사해 틀리면 400 reason).
	Hourly, Daily, Current []string
	// ForecastDays(1~16)·PastDays는 0이면 보내지 않는다.
	ForecastDays int
	PastDays     int
	// StartDate·EndDate는 YYYY-MM-DD다. 과거 관측(History)은 필수다.
	StartDate, EndDate string
	// Timezone은 IANA 이름 또는 "auto"다. 일별 값에는 필수다(없으면 API가 400).
	Timezone string
	// TemperatureUnit(celsius|fahrenheit)·WindSpeedUnit(kmh|ms|mph|kn)·
	// PrecipitationUnit(mm|inch)는 그대로 넘긴다.
	TemperatureUnit, WindSpeedUnit, PrecipitationUnit string
	// Models는 예보·재분석 모델 이름 목록이다(그대로 넘긴다).
	Models []string
	// Domains는 대기질 영역(auto|cams_europe|cams_global)이다.
	Domains string
	// Extra는 위에 없는 매개변수를 그대로 더한다.
	Extra url.Values
}

func (p Params) values() url.Values {
	v := url.Values{}
	v.Set("latitude", strconv.FormatFloat(p.Latitude, 'f', -1, 64))
	v.Set("longitude", strconv.FormatFloat(p.Longitude, 'f', -1, 64))
	list := func(k string, s []string) {
		if len(s) > 0 {
			v.Set(k, strings.Join(s, ","))
		}
	}
	set := func(k, s string) {
		if s != "" {
			v.Set(k, s)
		}
	}
	list("hourly", p.Hourly)
	list("daily", p.Daily)
	list("current", p.Current)
	list("models", p.Models)
	if p.ForecastDays > 0 {
		v.Set("forecast_days", strconv.Itoa(p.ForecastDays))
	}
	if p.PastDays > 0 {
		v.Set("past_days", strconv.Itoa(p.PastDays))
	}
	set("start_date", p.StartDate)
	set("end_date", p.EndDate)
	set("timezone", p.Timezone)
	set("temperature_unit", p.TemperatureUnit)
	set("wind_speed_unit", p.WindSpeedUnit)
	set("precipitation_unit", p.PrecipitationUnit)
	set("domains", p.Domains)
	for k, vs := range p.Extra {
		for _, s := range vs {
			v.Add(k, s)
		}
	}
	return v
}

// Forecast는 예보(현재·시간별·일별)를 부른다.
func (c *Client) Forecast(ctx context.Context, p Params) (*Weather, error) {
	var w Weather
	if err := c.getJSON(ctx, ServiceForecast, "v1/forecast", p.values(), &w); err != nil {
		return nil, err
	}
	return &w, nil
}

// AirQuality는 대기질(PM10·PM2.5·오존·자외선·AQI 등)을 부른다.
func (c *Client) AirQuality(ctx context.Context, p Params) (*Weather, error) {
	var w Weather
	if err := c.getJSON(ctx, ServiceAirQuality, "v1/air-quality", p.values(), &w); err != nil {
		return nil, err
	}
	return &w, nil
}

// History는 지난 날짜의 관측 재분석(archive)을 부른다. StartDate·EndDate가 필요하다.
func (c *Client) History(ctx context.Context, p Params) (*Weather, error) {
	if p.StartDate == "" || p.EndDate == "" {
		return nil, errors.New("open-meteo: 과거 관측은 StartDate·EndDate가 필요합니다")
	}
	var w Weather
	if err := c.getJSON(ctx, ServiceArchive, "v1/archive", p.values(), &w); err != nil {
		return nil, err
	}
	return &w, nil
}

// Place는 지오코딩 결과 한 곳이다.
type Place struct {
	ID          int64    `json:"id" yaml:"id"`
	Name        string   `json:"name" yaml:"name"`
	Latitude    float64  `json:"latitude" yaml:"latitude"`
	Longitude   float64  `json:"longitude" yaml:"longitude"`
	Elevation   *float64 `json:"elevation,omitempty" yaml:"elevation,omitempty"`
	FeatureCode string   `json:"feature_code,omitempty" yaml:"feature_code,omitempty"`
	CountryCode string   `json:"country_code,omitempty" yaml:"country_code,omitempty"`
	Country     string   `json:"country,omitempty" yaml:"country,omitempty"`
	Admin1      string   `json:"admin1,omitempty" yaml:"admin1,omitempty"`
	Admin2      string   `json:"admin2,omitempty" yaml:"admin2,omitempty"`
	Admin3      string   `json:"admin3,omitempty" yaml:"admin3,omitempty"`
	Admin4      string   `json:"admin4,omitempty" yaml:"admin4,omitempty"`
	Timezone    string   `json:"timezone,omitempty" yaml:"timezone,omitempty"`
	Population  int64    `json:"population,omitempty" yaml:"population,omitempty"`
	Postcodes   []string `json:"postcodes,omitempty" yaml:"postcodes,omitempty"`
}

// GeocodeOptions는 지오코딩 선택 매개변수다.
type GeocodeOptions struct {
	// Count는 결과 수(1~100, 0이면 API 기본 10)다.
	Count int
	// Language는 이름 언어(ko·en …, 비면 API 기본 en)다.
	Language string
	// CountryCode는 ISO-3166-1 alpha2로 결과를 한 나라로 좁힌다.
	CountryCode string
}

// Geocode는 지명으로 좌표를 찾는다. 찾은 곳이 없으면 빈 목록과 nil 오류다 —
// 안내는 호출 쪽이 한다(한글 줄임 이름은 빈 결과가 올 수 있다).
func (c *Client) Geocode(ctx context.Context, name string, o GeocodeOptions) ([]Place, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("open-meteo: 지명이 비어 있습니다")
	}
	q := url.Values{}
	q.Set("name", name)
	q.Set("format", "json")
	if o.Count > 0 {
		q.Set("count", strconv.Itoa(o.Count))
	}
	if o.Language != "" {
		q.Set("language", o.Language)
	}
	if o.CountryCode != "" {
		q.Set("countryCode", o.CountryCode)
	}
	var r struct {
		Results []Place `json:"results"`
	}
	if err := c.getJSON(ctx, ServiceGeocoding, "v1/search", q, &r); err != nil {
		return nil, err
	}
	return r.Results, nil
}

// SortedKeys는 시간별·일별 블록의 변수 이름을 "time" 먼저, 나머지는 이름순으로 돌려준다.
func SortedKeys(block map[string]any) []string {
	keys := make([]string, 0, len(block))
	for k := range block {
		if k != "time" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	if _, ok := block["time"]; ok {
		keys = append([]string{"time"}, keys...)
	}
	return keys
}

// WeatherCodeText는 WMO 날씨 코드(weather_code)의 한국어 설명이다. 모르는 코드는 "".
func WeatherCodeText(code int) string {
	return wmo[code]
}

var wmo = map[int]string{
	0: "맑음", 1: "대체로 맑음", 2: "구름 조금", 3: "흐림",
	45: "안개", 48: "서리 안개",
	51: "약한 이슬비", 53: "이슬비", 55: "강한 이슬비",
	56: "약한 어는 이슬비", 57: "강한 어는 이슬비",
	61: "약한 비", 63: "비", 65: "강한 비",
	66: "약한 어는 비", 67: "강한 어는 비",
	71: "약한 눈", 73: "눈", 75: "강한 눈", 77: "싸락눈",
	80: "약한 소나기", 81: "소나기", 82: "강한 소나기",
	85: "약한 눈 소나기", 86: "강한 눈 소나기",
	95: "뇌우", 96: "약한 우박을 동반한 뇌우", 99: "강한 우박을 동반한 뇌우",
}
