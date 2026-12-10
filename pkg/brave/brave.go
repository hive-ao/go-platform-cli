// @author Seok Kyun. Choi.
// @since 2026-12-10

// Package brave는 Brave Search API(https://api.search.brave.com/res/v1)의 읽기 전용
// 클라이언트다. 웹·뉴스·이미지·동영상 검색, 자동완성, 맞춤법, 요약(Summarizer),
// 지역(POI·설명) 조회를 덮는다. 이 API에는 쓰기가 없고 클라이언트에 Delete* 도 없다(Raw도 DELETE를 거부한다).
//
// 토큰(구독 토큰)은 X-Subscription-Token 헤더로만 보내고 오류·로그에 싣지 않는다.
package brave

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// DefaultBaseURL은 Brave Search API 기본 주소다.
const DefaultBaseURL = "https://api.search.brave.com/res/v1"

// ErrTokenRequired는 토큰 없이 클라이언트를 만들 때의 오류다.
var ErrTokenRequired = errors.New("brave: 구독 토큰(token)이 필요합니다")

// Options는 클라이언트 설정이다.
type Options struct {
	// Token은 Brave Search API 구독 토큰이다(필수).
	Token string
	// BaseURL은 기본 DefaultBaseURL이다. 테스트에서 가짜 서버를 가리킨다.
	BaseURL string
	// Timeout은 요청 한 건의 제한이다(기본 30초). HTTPClient가 있으면 무시한다.
	Timeout time.Duration
	// HTTPClient는 기본 http.Client 대신 쓸 클라이언트다.
	HTTPClient *http.Client
}

// Client는 Brave Search API 클라이언트다.
type Client struct {
	token string
	base  string
	httpc *http.Client
}

// New는 클라이언트를 만든다. 요청은 보내지 않는다.
func New(o Options) (*Client, error) {
	if strings.TrimSpace(o.Token) == "" {
		return nil, ErrTokenRequired
	}
	base := strings.TrimRight(o.BaseURL, "/")
	if base == "" {
		base = DefaultBaseURL
	}
	hc := o.HTTPClient
	if hc == nil {
		t := o.Timeout
		if t <= 0 {
			t = 30 * time.Second
		}
		hc = &http.Client{Timeout: t}
	}
	return &Client{token: strings.TrimSpace(o.Token), base: base, httpc: hc}, nil
}

// RateLimit은 응답 헤더(X-RateLimit-*)에서 읽은 호출 한도 상태다. 헤더에는
// 쉼표로 가른 값(초당, 월간 순)이 오므로 원문 그대로 둔다.
type RateLimit struct {
	Limit     string `json:"limit,omitempty"`
	Policy    string `json:"policy,omitempty"`
	Remaining string `json:"remaining,omitempty"`
	Reset     string `json:"reset,omitempty"`
}

func rateLimitOf(h http.Header) RateLimit {
	return RateLimit{
		Limit:     h.Get("X-RateLimit-Limit"),
		Policy:    h.Get("X-RateLimit-Policy"),
		Remaining: h.Get("X-RateLimit-Remaining"),
		Reset:     h.Get("X-RateLimit-Reset"),
	}
}

// APIError는 2xx가 아닌 응답이다.
type APIError struct {
	StatusCode int
	// Code·Detail은 오류 본문(error.code·error.detail)에서 읽는다. 없으면 비어 있다.
	Code      string
	Detail    string
	RateLimit RateLimit
}

// Error는 error 인터페이스를 구현한다. 토큰은 싣지 않는다.
func (e *APIError) Error() string {
	msg := fmt.Sprintf("brave: HTTP %d", e.StatusCode)
	if e.Code != "" {
		msg += " " + e.Code
	}
	if e.Detail != "" {
		msg += ": " + e.Detail
	}
	if e.StatusCode == http.StatusTooManyRequests {
		msg += " — 요금제의 호출 한도(초당·월간)를 넘었습니다"
		if e.RateLimit.Reset != "" {
			msg += fmt.Sprintf(" (한도 초기화까지 %s초)", e.RateLimit.Reset)
		}
		msg += ". 잠시 뒤 다시 시도하거나 요금제를 확인하세요"
	}
	return msg
}

// Response는 원본 응답이다.
type Response struct {
	Status    int
	Body      []byte
	RateLimit RateLimit
}

// Raw는 요청을 그대로 보낸다. path는 base 뒤 경로(예: "web/search")다. DELETE는
// 어떤 경우에도 보내지 않는다. POST 등을 열지는 호출 쪽(CLI의 허용 목록)이 정한다.
func (c *Client) Raw(ctx context.Context, method, path string, query url.Values, body []byte) (*Response, error) {
	if method == "" {
		method = http.MethodGet
	}
	method = strings.ToUpper(method)
	if method == http.MethodDelete {
		return nil, errors.New("brave: DELETE는 보내지 않습니다")
	}
	u := c.base + "/" + strings.TrimLeft(path, "/")
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	var rd io.Reader
	if len(body) > 0 {
		rd = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, u, rd)
	if err != nil {
		return nil, err
	}
	if rd != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Subscription-Token", c.token)
	resp, err := c.httpc.Do(req)
	if err != nil {
		return nil, redact(err, c.token)
	}
	defer resp.Body.Close()
	rb, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return nil, fmt.Errorf("brave: 응답을 읽을 수 없습니다: %w", err)
	}
	out := &Response{Status: resp.StatusCode, Body: rb, RateLimit: rateLimitOf(resp.Header)}
	if resp.StatusCode/100 != 2 {
		ae := &APIError{StatusCode: resp.StatusCode, RateLimit: out.RateLimit}
		var eb struct {
			Error struct {
				Code   string `json:"code"`
				Detail string `json:"detail"`
			} `json:"error"`
		}
		if json.Unmarshal(rb, &eb) == nil {
			ae.Code, ae.Detail = eb.Error.Code, eb.Error.Detail
		}
		return out, ae
	}
	return out, nil
}

// redact는 전송 오류 문구에 토큰이 섞여 들어가지 않게 한다.
func redact(err error, token string) error {
	if token != "" && strings.Contains(err.Error(), token) {
		return errors.New("brave: 요청을 보낼 수 없습니다")
	}
	return err
}

func (c *Client) get(ctx context.Context, path string, q url.Values, out any) (RateLimit, error) {
	resp, err := c.Raw(ctx, http.MethodGet, path, q, nil)
	if err != nil {
		if resp != nil {
			return resp.RateLimit, err
		}
		return RateLimit{}, err
	}
	if err := json.Unmarshal(resp.Body, out); err != nil {
		return resp.RateLimit, fmt.Errorf("brave: 응답을 해석할 수 없습니다: %w", err)
	}
	return resp.RateLimit, nil
}

// SearchOptions는 검색 계열 공통 질의 매개변수다. 영(0)·빈 값은 보내지 않는다.
// 엔드포인트가 지원하지 않는 값은 서버가 무시하거나 422로 거절한다.
type SearchOptions struct {
	Country    string // 2자 국가 코드(KR·US …) 또는 ALL
	SearchLang string // 검색 언어(ko·en …)
	UILang     string // UI 언어(ko-KR …)
	Count      int    // 결과 수. 한도는 엔드포인트별(웹 20·뉴스 50·이미지 200·동영상 50)
	Offset     int    // 페이지 번호(0부터, 웹·뉴스·동영상 최대 9)
	SafeSearch string // off|moderate|strict (이미지는 off|strict)
	Freshness  string // pd|pw|pm|py 또는 YYYY-MM-DDtoYYYY-MM-DD
	// Spellcheck·ExtraSnippets·TextDecorations·Summary는 nil이면 보내지 않는다.
	Spellcheck      *bool
	ExtraSnippets   *bool
	TextDecorations *bool
	Summary         *bool  // 웹 검색: 요약 키를 받는다(요금제가 허용할 때)
	ResultFilter    string // 웹: web,news,videos … 쉼표로 가른다
	Goggles         string
	Units           string // metric|imperial
	// Extra는 위에 없는 매개변수를 그대로 더한다.
	Extra url.Values
}

func (o SearchOptions) values(q string) url.Values {
	v := url.Values{}
	v.Set("q", q)
	set := func(k, s string) {
		if s != "" {
			v.Set(k, s)
		}
	}
	set("country", o.Country)
	set("search_lang", o.SearchLang)
	set("ui_lang", o.UILang)
	if o.Count > 0 {
		v.Set("count", strconv.Itoa(o.Count))
	}
	if o.Offset > 0 {
		v.Set("offset", strconv.Itoa(o.Offset))
	}
	set("safesearch", o.SafeSearch)
	set("freshness", o.Freshness)
	set("result_filter", o.ResultFilter)
	set("goggles", o.Goggles)
	set("units", o.Units)
	b := func(k string, p *bool) {
		if p != nil {
			if *p {
				v.Set(k, "1")
			} else {
				v.Set(k, "0")
			}
		}
	}
	b("spellcheck", o.Spellcheck)
	b("extra_snippets", o.ExtraSnippets)
	b("text_decorations", o.TextDecorations)
	b("summary", o.Summary)
	for k, vs := range o.Extra {
		for _, s := range vs {
			v.Add(k, s)
		}
	}
	return v
}

// QueryInfo는 응답의 query 블록이다.
type QueryInfo struct {
	Original      string `json:"original"`
	Altered       string `json:"altered,omitempty"`
	SpellcheckOff bool   `json:"spellcheck_off,omitempty"`
	MoreResults   bool   `json:"more_results_available,omitempty"`
	Country       string `json:"country,omitempty"`
}

// Thumbnail은 결과 썸네일이다.
type Thumbnail struct {
	Src      string `json:"src"`
	Original string `json:"original,omitempty"`
}

// WebResult는 웹 검색 결과 한 건이다.
type WebResult struct {
	Title         string   `json:"title"`
	URL           string   `json:"url"`
	Description   string   `json:"description,omitempty"`
	Age           string   `json:"age,omitempty"`
	PageAge       string   `json:"page_age,omitempty"`
	Language      string   `json:"language,omitempty"`
	ExtraSnippets []string `json:"extra_snippets,omitempty"`
}

// NewsResult는 뉴스 결과 한 건이다.
type NewsResult struct {
	Title       string     `json:"title"`
	URL         string     `json:"url"`
	Description string     `json:"description,omitempty"`
	Age         string     `json:"age,omitempty"`
	PageAge     string     `json:"page_age,omitempty"`
	Source      string     `json:"source,omitempty"`
	Thumbnail   *Thumbnail `json:"thumbnail,omitempty"`
}

// VideoResult는 동영상 결과 한 건이다.
type VideoResult struct {
	Title       string     `json:"title"`
	URL         string     `json:"url"`
	Description string     `json:"description,omitempty"`
	Age         string     `json:"age,omitempty"`
	Duration    string     `json:"duration,omitempty"`
	Creator     string     `json:"creator,omitempty"`
	Publisher   string     `json:"publisher,omitempty"`
	Thumbnail   *Thumbnail `json:"thumbnail,omitempty"`
}

// ImageResult는 이미지 결과 한 건이다.
type ImageResult struct {
	Title      string     `json:"title"`
	URL        string     `json:"url"`
	Source     string     `json:"source,omitempty"`
	Thumbnail  *Thumbnail `json:"thumbnail,omitempty"`
	Properties *struct {
		URL    string `json:"url"`
		Width  int    `json:"width,omitempty"`
		Height int    `json:"height,omitempty"`
	} `json:"properties,omitempty"`
}

// SummarizerRef는 웹 검색 응답의 summarizer 블록이다. Key로 Summarizer를 부른다.
type SummarizerRef struct {
	Key string `json:"key"`
}

// WebResponse는 web/search 응답이다. Web·News·Videos는 해당 블록이 없으면 nil이다.
type WebResponse struct {
	Query QueryInfo `json:"query"`
	Web   *struct {
		Results []WebResult `json:"results"`
	} `json:"web,omitempty"`
	News *struct {
		Results []NewsResult `json:"results"`
	} `json:"news,omitempty"`
	Videos *struct {
		Results []VideoResult `json:"results"`
	} `json:"videos,omitempty"`
	Summarizer *SummarizerRef `json:"summarizer,omitempty"`
	RateLimit  RateLimit      `json:"-"`
}

// WebSearch는 웹 검색(web/search)이다.
func (c *Client) WebSearch(ctx context.Context, q string, o SearchOptions) (*WebResponse, error) {
	var r WebResponse
	rl, err := c.get(ctx, "web/search", o.values(q), &r)
	r.RateLimit = rl
	if err != nil {
		return nil, err
	}
	return &r, nil
}

// NewsResponse는 news/search 응답이다.
type NewsResponse struct {
	Query     QueryInfo    `json:"query"`
	Results   []NewsResult `json:"results"`
	RateLimit RateLimit    `json:"-"`
}

// NewsSearch는 뉴스 검색(news/search)이다.
func (c *Client) NewsSearch(ctx context.Context, q string, o SearchOptions) (*NewsResponse, error) {
	var r NewsResponse
	rl, err := c.get(ctx, "news/search", o.values(q), &r)
	r.RateLimit = rl
	if err != nil {
		return nil, err
	}
	return &r, nil
}

// ImageResponse는 images/search 응답이다.
type ImageResponse struct {
	Query     QueryInfo     `json:"query"`
	Results   []ImageResult `json:"results"`
	RateLimit RateLimit     `json:"-"`
}

// ImageSearch는 이미지 검색(images/search)이다.
func (c *Client) ImageSearch(ctx context.Context, q string, o SearchOptions) (*ImageResponse, error) {
	var r ImageResponse
	rl, err := c.get(ctx, "images/search", o.values(q), &r)
	r.RateLimit = rl
	if err != nil {
		return nil, err
	}
	return &r, nil
}

// VideoResponse는 videos/search 응답이다.
type VideoResponse struct {
	Query     QueryInfo     `json:"query"`
	Results   []VideoResult `json:"results"`
	RateLimit RateLimit     `json:"-"`
}

// VideoSearch는 동영상 검색(videos/search)이다.
func (c *Client) VideoSearch(ctx context.Context, q string, o SearchOptions) (*VideoResponse, error) {
	var r VideoResponse
	rl, err := c.get(ctx, "videos/search", o.values(q), &r)
	r.RateLimit = rl
	if err != nil {
		return nil, err
	}
	return &r, nil
}

// Suggestion은 자동완성 후보 한 건이다.
type Suggestion struct {
	Query       string `json:"query"`
	IsEntity    bool   `json:"is_entity,omitempty"`
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
}

// SuggestResponse는 suggest/search 응답이다.
type SuggestResponse struct {
	Query struct {
		Original string `json:"original"`
	} `json:"query"`
	Results   []Suggestion `json:"results"`
	RateLimit RateLimit    `json:"-"`
}

// SuggestOptions는 자동완성 매개변수다.
type SuggestOptions struct {
	Country string
	Lang    string
	Count   int
	Rich    bool // 엔터티 정보까지(요금제가 허용할 때)
}

// Suggest는 검색어 자동완성(suggest/search)이다.
func (c *Client) Suggest(ctx context.Context, q string, o SuggestOptions) (*SuggestResponse, error) {
	v := url.Values{"q": {q}}
	if o.Country != "" {
		v.Set("country", o.Country)
	}
	if o.Lang != "" {
		v.Set("lang", o.Lang)
	}
	if o.Count > 0 {
		v.Set("count", strconv.Itoa(o.Count))
	}
	if o.Rich {
		v.Set("rich", "true")
	}
	var r SuggestResponse
	rl, err := c.get(ctx, "suggest/search", v, &r)
	r.RateLimit = rl
	if err != nil {
		return nil, err
	}
	return &r, nil
}

// SpellcheckResponse는 spellcheck/search 응답이다.
type SpellcheckResponse struct {
	Query struct {
		Original string `json:"original"`
	} `json:"query"`
	Results []struct {
		Query string `json:"query"`
	} `json:"results"`
	RateLimit RateLimit `json:"-"`
}

// Spellcheck는 맞춤법 교정(spellcheck/search)이다.
func (c *Client) Spellcheck(ctx context.Context, q, country, lang string) (*SpellcheckResponse, error) {
	v := url.Values{"q": {q}}
	if country != "" {
		v.Set("country", country)
	}
	if lang != "" {
		v.Set("lang", lang)
	}
	var r SpellcheckResponse
	rl, err := c.get(ctx, "spellcheck/search", v, &r)
	r.RateLimit = rl
	if err != nil {
		return nil, err
	}
	return &r, nil
}

// SummaryResponse는 summarizer/search 응답이다. 본문 구조가 요금제·질의에 따라 달라
// 요약 본문은 원문 JSON으로 둔다.
type SummaryResponse struct {
	Type        string          `json:"type"`
	Status      string          `json:"status,omitempty"`
	Title       string          `json:"title,omitempty"`
	Summary     json.RawMessage `json:"summary,omitempty"`
	Enrichments json.RawMessage `json:"enrichments,omitempty"`
	Followups   json.RawMessage `json:"followups,omitempty"`
	EntityInfo  json.RawMessage `json:"entities_infos,omitempty"`
	RateLimit   RateLimit       `json:"-"`
}

// Summarizer는 웹 검색 응답의 summarizer.key로 요약(summarizer/search)을 읽는다.
// 요약은 웹 검색을 summary=1로 부른 뒤에만 키가 나오고, 요금제가 허용해야 한다.
func (c *Client) Summarizer(ctx context.Context, key string, entityInfo bool) (*SummaryResponse, error) {
	if strings.TrimSpace(key) == "" {
		return nil, errors.New("brave: 요약 키(key)가 필요합니다")
	}
	v := url.Values{"key": {key}}
	if entityInfo {
		v.Set("entity_info", "1")
	}
	var r SummaryResponse
	rl, err := c.get(ctx, "summarizer/search", v, &r)
	r.RateLimit = rl
	if err != nil {
		return nil, err
	}
	return &r, nil
}

// LocalPOIs는 지역 장소 상세(local/pois)를 원문 JSON으로 돌려준다. ids는 웹 검색의
// locations 결과에서 얻은 id(최대 20개)다.
func (c *Client) LocalPOIs(ctx context.Context, ids []string) (json.RawMessage, RateLimit, error) {
	return c.localByIDs(ctx, "local/pois", ids)
}

// LocalDescriptions는 장소 설명(local/descriptions)을 원문 JSON으로 돌려준다.
func (c *Client) LocalDescriptions(ctx context.Context, ids []string) (json.RawMessage, RateLimit, error) {
	return c.localByIDs(ctx, "local/descriptions", ids)
}

func (c *Client) localByIDs(ctx context.Context, path string, ids []string) (json.RawMessage, RateLimit, error) {
	if len(ids) == 0 {
		return nil, RateLimit{}, errors.New("brave: 장소 id가 필요합니다")
	}
	v := url.Values{}
	for _, id := range ids {
		v.Add("ids", id)
	}
	resp, err := c.Raw(ctx, http.MethodGet, path, v, nil)
	if err != nil {
		if resp != nil {
			return nil, resp.RateLimit, err
		}
		return nil, RateLimit{}, err
	}
	return json.RawMessage(resp.Body), resp.RateLimit, nil
}
