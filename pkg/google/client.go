// @author Seok Kyun. Choi.
// @since 2026-12-10

// Package google은 구글 REST API(지메일·챗·캘린더·드라이브·킵·문서·스프레드시트·프레젠테이션·
// 할일·연락처·설문지·미트·서치콘솔·광고)의 얇은 클라이언트다. 광고는 조회만 한다(ads.go).
//
// 표준 라이브러리만 쓴다. 인증은 OAuth 2.0 리프레시 토큰으로 액세스 토큰을 받아 Bearer로 붙인다
// (oauth.go). 서비스마다 파일 하나(gmail.go·calendar.go·docs.go …)이고, 모두 같은 요청 경로를
// 쓴다.
//
// Delete* 메서드는 두지 않는다 — 이 저장소의 규칙이다. 삭제가 필요한 CLI 명령은 사람이
// 허용 목록(pkg/guard)으로 연 뒤에 Raw로 DELETE를 보낸다.
package google

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// API는 구글 REST API 하나(호스트·경로 접두)를 가리킨다.
type API string

// 지원하는 API.
const (
	Gmail       API = "gmail"
	Chat        API = "chat"
	Calendar    API = "calendar"
	Drive       API = "drive"
	DriveUpload API = "drive-upload" // 드라이브의 업로드 호스트(/upload/drive/v3)
	Keep        API = "keep"

	Docs          API = "docs"
	Sheets        API = "sheets"
	Slides        API = "slides"
	Tasks         API = "tasks"
	Contacts      API = "contacts" // People API
	Forms         API = "forms"
	Meet          API = "meet"
	SearchConsole API = "searchconsole"
	Ads           API = "ads" // Google Ads API (조회만)
)

// APIs는 `api` 명령이 고를 수 있는 API 이름이다(업로드 호스트는 내부용).
var APIs = []API{Gmail, Chat, Calendar, Drive, Keep, Docs, Sheets, Slides, Tasks, Contacts, Forms, Meet, SearchConsole, Ads}

var defaultBase = map[API]string{
	Gmail:       "https://gmail.googleapis.com/gmail/v1",
	Chat:        "https://chat.googleapis.com/v1",
	Calendar:    "https://www.googleapis.com/calendar/v3",
	Drive:       "https://www.googleapis.com/drive/v3",
	DriveUpload: "https://www.googleapis.com/upload/drive/v3",
	Keep:        "https://keep.googleapis.com/v1",

	Docs:          "https://docs.googleapis.com/v1",
	Sheets:        "https://sheets.googleapis.com/v4",
	Slides:        "https://slides.googleapis.com/v1",
	Tasks:         "https://tasks.googleapis.com/tasks/v1",
	Contacts:      "https://people.googleapis.com/v1",
	Forms:         "https://forms.googleapis.com/v1",
	Meet:          "https://meet.googleapis.com/v2",
	SearchConsole: "https://www.googleapis.com/webmasters/v3",
	Ads:           "https://googleads.googleapis.com/v26",
}

// ParseAPI는 이름을 API로 바꾼다.
func ParseAPI(s string) (API, error) {
	for _, a := range APIs {
		if string(a) == s {
			return a, nil
		}
	}
	names := make([]string, len(APIs))
	for i, a := range APIs {
		names[i] = string(a)
	}
	return "", fmt.Errorf("알 수 없는 API %q (%s 중 하나)", s, strings.Join(names, ", "))
}

// TokenSource는 요청마다 쓸 액세스 토큰을 준다.
type TokenSource interface {
	Token(ctx context.Context) (*Token, error)
}

// Options는 NewClient의 입력이다.
type Options struct {
	// Tokens는 액세스 토큰 공급자다(보통 *RefreshSource). 필수.
	Tokens TokenSource
	// HTTPClient가 nil이면 30초 상한이 없는 기본 클라이언트를 쓴다(상한은 ctx로 건다).
	HTTPClient *http.Client
	// BaseURL은 API별 기본 주소를 덮는다(테스트의 가짜 서버).
	BaseURL map[API]string
	// UserAgent가 비면 "go-platform-cli-google"이다.
	UserAgent string
}

// Client는 구글 API 호출자다. 동시에 써도 된다.
type Client struct {
	tokens TokenSource
	hc     *http.Client
	base   map[API]string
	ua     string
}

// NewClient는 Client를 만든다.
func NewClient(o Options) (*Client, error) {
	if o.Tokens == nil {
		return nil, errors.New("google: Tokens가 필요합니다")
	}
	hc := o.HTTPClient
	if hc == nil {
		hc = &http.Client{}
	}
	base := map[API]string{}
	for k, v := range defaultBase {
		base[k] = v
	}
	for k, v := range o.BaseURL {
		base[k] = strings.TrimRight(v, "/")
	}
	ua := o.UserAgent
	if ua == "" {
		ua = "go-platform-cli-google"
	}
	return &Client{tokens: o.Tokens, hc: hc, base: base, ua: ua}, nil
}

// Response는 성공(2xx) 응답이다.
type Response struct {
	Status int
	Header http.Header
	Body   []byte
}

// request는 한 번의 호출이다.
type request struct {
	api         API
	method      string
	path        string
	query       url.Values
	contentType string
	body        []byte
	// loginCustomerID는 광고의 관리자 계정 헤더다(없으면 보내지 않는다).
	loginCustomerID string
}

func (c *Client) newHTTPRequest(ctx context.Context, r request) (*http.Request, error) {
	base, ok := c.base[r.api]
	if !ok {
		return nil, fmt.Errorf("알 수 없는 API: %q", r.api)
	}
	if r.api == Ads {
		if err := checkAdsReadOnly(r.method, r.path, r.query); err != nil {
			return nil, err
		}
	}
	u := base + "/" + strings.TrimLeft(r.path, "/")
	if len(r.query) > 0 {
		u += "?" + r.query.Encode()
	}
	var rd io.Reader
	if r.body != nil {
		rd = bytes.NewReader(r.body)
	}
	req, err := http.NewRequestWithContext(ctx, r.method, u, rd)
	if err != nil {
		return nil, err
	}
	tok, err := c.tokens.Token(ctx)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+tok.AccessToken)
	req.Header.Set("User-Agent", c.ua)
	req.Header.Set("Accept", "application/json")
	if r.loginCustomerID != "" {
		req.Header.Set("login-customer-id", r.loginCustomerID)
	}
	if r.body != nil {
		ct := r.contentType
		if ct == "" {
			ct = "application/json; charset=UTF-8"
		}
		req.Header.Set("Content-Type", ct)
	}
	return req, nil
}

func (c *Client) do(ctx context.Context, r request) (*Response, error) {
	req, err := c.newHTTPRequest(ctx, r)
	if err != nil {
		return nil, err
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("응답을 읽을 수 없습니다: %w", err)
	}
	if resp.StatusCode >= 400 {
		return nil, parseAPIError(r.api, resp.StatusCode, body)
	}
	return &Response{Status: resp.StatusCode, Header: resp.Header, Body: body}, nil
}

// stream은 본문을 읽지 않고 돌려준다(내려받기). 호출자가 닫는다.
func (c *Client) stream(ctx context.Context, r request) (io.ReadCloser, error) {
	req, err := c.newHTTPRequest(ctx, r)
	if err != nil {
		return nil, err
	}
	req.Header.Del("Accept")
	resp, err := c.hc.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		defer resp.Body.Close()
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		return nil, parseAPIError(r.api, resp.StatusCode, b)
	}
	return resp.Body, nil
}

// Raw는 api의 base URL 아래 path로 요청을 보낸다. path는 base 뒤 부분이다
// (예: gmail은 "users/me/messages"). body는 JSON이다(없으면 nil). 4xx·5xx는 *APIError다.
// `api` 명령과 허용 목록으로 연 삭제 명령이 쓴다.
func (c *Client) Raw(ctx context.Context, api API, method, path string, query url.Values, body []byte) (*Response, error) {
	return c.do(ctx, request{api: api, method: strings.ToUpper(method), path: path, query: query, body: body})
}

// call은 JSON을 보내고 JSON을 out에 푼다(out이 nil이면 본문을 버린다).
func (c *Client) call(ctx context.Context, api API, method, path string, q url.Values, in, out any) error {
	var body []byte
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return fmt.Errorf("요청을 직렬화할 수 없습니다: %w", err)
		}
		body = b
	}
	resp, err := c.do(ctx, request{api: api, method: method, path: path, query: q, body: body})
	if err != nil {
		return err
	}
	if out == nil || len(bytes.TrimSpace(resp.Body)) == 0 {
		return nil
	}
	if err := json.Unmarshal(resp.Body, out); err != nil {
		return fmt.Errorf("응답을 해석할 수 없습니다: %w", err)
	}
	return nil
}

// APIError는 구글 API가 돌려준 오류다.
type APIError struct {
	API        API
	StatusCode int
	// Status는 gRPC 상태 이름(PERMISSION_DENIED 등), Reason은 errors[0].reason이다.
	Status  string
	Reason  string
	Message string
	// ScopeInsufficient는 토큰에 이 호출의 동의 범위가 없다는 거절이다.
	ScopeInsufficient bool
	// Codes는 광고 API의 errorCode 값이다(USER_PERMISSION_DENIED 등).
	Codes []string
}

// Error implements error.
func (e *APIError) Error() string {
	s := fmt.Sprintf("google %s API 오류 %d", e.API, e.StatusCode)
	if e.Status != "" {
		s += " " + e.Status
	}
	if e.Message != "" {
		s += ": " + e.Message
	}
	return s
}

func parseAPIError(api API, status int, body []byte) *APIError {
	e := &APIError{API: api, StatusCode: status}
	var env struct {
		Error struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
			Status  string `json:"status"`
			Errors  []struct {
				Reason string `json:"reason"`
			} `json:"errors"`
			Details []struct {
				Reason string `json:"reason"`
				// 광고 API의 GoogleAdsFailure.
				Errors []struct {
					ErrorCode map[string]any `json:"errorCode"`
					Message   string         `json:"message"`
				} `json:"errors"`
			} `json:"details"`
		} `json:"error"`
	}
	if json.Unmarshal(body, &env) == nil && env.Error.Message != "" {
		e.Message = env.Error.Message
		e.Status = env.Error.Status
		if len(env.Error.Errors) > 0 {
			e.Reason = env.Error.Errors[0].Reason
		}
		for _, d := range env.Error.Details {
			for i, f := range d.Errors {
				for _, v := range f.ErrorCode {
					if code, ok := v.(string); ok {
						e.Codes = append(e.Codes, code)
					}
				}
				// 광고의 최상위 메시지는 일반적이라 첫 상세 메시지를 붙인다.
				if i == 0 && f.Message != "" && f.Message != env.Error.Message {
					e.Message += " — " + f.Message
				}
			}
		}
		if status == http.StatusForbidden {
			e.ScopeInsufficient = strings.Contains(strings.ToLower(e.Message), "insufficient authentication scopes")
			for _, d := range env.Error.Details {
				if d.Reason == "ACCESS_TOKEN_SCOPE_INSUFFICIENT" {
					e.ScopeInsufficient = true
				}
			}
		}
	} else if t := strings.TrimSpace(string(body)); t != "" {
		if len(t) > 300 {
			t = t[:300] + "…"
		}
		e.Message = t
	}
	return e
}

// Kind는 오류의 갈래다.
type Kind int

// 오류 갈래.
const (
	KindOther Kind = iota
	KindAuth
	KindForbidden
	KindNotFound
	KindInvalidArgument
	KindQuota
	KindConflict
)

// KindOf는 err를 갈래로 나눈다. APIError와 TokenError(invalid_grant 등)를 안다.
func KindOf(err error) Kind {
	var te *TokenError
	if errors.As(err, &te) {
		return KindAuth
	}
	var e *APIError
	if !errors.As(err, &e) {
		return KindOther
	}
	switch {
	case AdsHasCode(e, "RESOURCE_EXHAUSTED"), AdsHasCode(e, "RESOURCE_TEMPORARILY_EXHAUSTED"):
		return KindQuota
	case e.StatusCode == 401:
		return KindAuth
	case e.StatusCode == 429, e.Status == "RESOURCE_EXHAUSTED":
		return KindQuota
	case e.StatusCode == 403 && (strings.Contains(e.Reason, "ateLimitExceeded") || e.Reason == "quotaExceeded" || e.Reason == "dailyLimitExceeded"):
		return KindQuota
	case e.StatusCode == 403:
		return KindForbidden
	case e.StatusCode == 404:
		return KindNotFound
	case e.StatusCode == 400, e.StatusCode == 422:
		return KindInvalidArgument
	case e.StatusCode == 409, e.StatusCode == 412:
		return KindConflict
	}
	return KindOther
}

// MissingService는 err가 동의 범위 부족이면 다시 로그인할 서비스를 돌려준다.
func MissingService(err error) (Service, bool) {
	var e *APIError
	if !errors.As(err, &e) || !e.ScopeInsufficient {
		return "", false
	}
	if e.API == DriveUpload {
		return SvcDrive, true
	}
	return Service(e.API), true
}

// WorkspaceOnly는 err가 "이 계정 종류에서는 이 API를 못 쓴다"일 가능성이 있는 오류인지 알려 준다.
// 챗·킵 API는 워크스페이스(회사) 계정에서만 되는 것으로 알려져 있다(추정) — 개인 계정에서는
// 보통 403 PERMISSION_DENIED나 FAILED_PRECONDITION으로 온다.
func WorkspaceOnly(err error) bool {
	var e *APIError
	if !errors.As(err, &e) || (e.API != Chat && e.API != Keep) {
		return false
	}
	return e.StatusCode == 403 || e.Status == "PERMISSION_DENIED" || e.Status == "FAILED_PRECONDITION"
}

// Page는 목록 응답의 다음 쪽 토큰이다.
type Page struct {
	NextPageToken string `json:"nextPageToken,omitempty"`
}

func qs(pairs ...string) url.Values {
	q := url.Values{}
	for i := 0; i+1 < len(pairs); i += 2 {
		if pairs[i+1] != "" {
			q.Set(pairs[i], pairs[i+1])
		}
	}
	return q
}

func itoa(n int) string {
	if n <= 0 {
		return ""
	}
	return fmt.Sprint(n)
}

func esc(s string) string { return url.PathEscape(s) }
