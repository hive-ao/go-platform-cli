// @author Seok Kyun. Choi.
// @since 2026-12-10

// Package notion은 Notion 공개 API(https://developers.notion.com)의 클라이언트다.
//
// 인증은 내부 통합(integration) 토큰이다. 응답은 Notion 객체가 종류마다 모양이 달라
// json.RawMessage로 그대로 돌려주고, 표로 보일 요약만 Summarize가 뽑는다.
// 이 클라이언트에는 Delete* 메서드가 없다 — 페이지·블록·데이터베이스 보관(archive)은
// 되돌릴 수 있지만 삭제 성격이라 호출자가 archived 값을 직접 넣고(호출 쪽 가드), 이
// 패키지는 별도 메서드를 두지 않는다. HTTP DELETE는 Do가 거절한다.
package notion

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
	"time"
)

const (
	// DefaultBaseURL은 Notion API 주소다.
	DefaultBaseURL = "https://api.notion.com"
	// DefaultVersion은 Notion-Version 헤더 기본값이다.
	DefaultVersion = "2022-06-28"
	// DefaultTimeout은 요청 시간 상한이다.
	DefaultTimeout = 30 * time.Second
)

// ErrTokenRequired는 토큰 없이 New를 부를 때의 오류다.
var ErrTokenRequired = errors.New("notion: 토큰이 필요합니다")

// Options는 New의 입력이다.
type Options struct {
	// BaseURL은 API 주소(기본 https://api.notion.com).
	BaseURL string
	// Token은 내부 통합 토큰(Bearer). 로그에 남기지 않는다.
	Token string
	// Version은 Notion-Version 헤더(기본 2022-06-28).
	Version string
	// Timeout은 요청 시간 상한(기본 30초).
	Timeout time.Duration
	// HTTPClient는 테스트·프록시용. 비면 Timeout을 쓰는 기본 클라이언트.
	HTTPClient *http.Client
}

// Client는 Notion API 클라이언트다. 동시에 써도 안전하다.
type Client struct {
	base    *url.URL
	token   string
	version string
	http    *http.Client
}

// New는 클라이언트를 만든다. 토큰이 비면 ErrTokenRequired.
func New(o Options) (*Client, error) {
	if strings.TrimSpace(o.Token) == "" {
		return nil, ErrTokenRequired
	}
	base := o.BaseURL
	if base == "" {
		base = DefaultBaseURL
	}
	u, err := url.Parse(strings.TrimRight(base, "/"))
	if err != nil || u.Scheme == "" || u.Host == "" {
		return nil, fmt.Errorf("notion: 주소가 올바르지 않습니다: %q", base)
	}
	v := o.Version
	if v == "" {
		v = DefaultVersion
	}
	hc := o.HTTPClient
	if hc == nil {
		t := o.Timeout
		if t <= 0 {
			t = DefaultTimeout
		}
		hc = &http.Client{Timeout: t}
	}
	return &Client{base: u, token: strings.TrimSpace(o.Token), version: v, http: hc}, nil
}

// APIError는 2xx가 아닌 응답이다. Notion 오류 본문 {object:"error",code,message}를 담는다.
type APIError struct {
	StatusCode int
	// Code는 Notion 오류 코드(unauthorized·object_not_found·rate_limited …). 본문이 JSON이 아니면 비어 있다.
	Code    string
	Message string
	// RetryAfter는 429의 Retry-After 초(없으면 0).
	RetryAfter int
}

// Error는 error 인터페이스다.
func (e *APIError) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("notion API %d %s: %s", e.StatusCode, e.Code, e.Message)
	}
	return fmt.Sprintf("notion API %d: %s", e.StatusCode, e.Message)
}

// Response는 Do의 결과다.
type Response struct {
	Status int
	Body   []byte
}

// Do는 API를 부른다. path는 "v1/..." 또는 "/v1/..."이고 DELETE는 보내지 않는다.
// 2xx가 아니면 *APIError를 돌려준다.
func (c *Client) Do(ctx context.Context, method, path string, query url.Values, body []byte) (*Response, error) {
	method = strings.ToUpper(method)
	if method == "DELETE" {
		return nil, errors.New("notion: HTTP DELETE는 보내지 않습니다")
	}
	u := *c.base
	u.Path = strings.TrimRight(c.base.Path, "/") + "/" + strings.TrimLeft(path, "/")
	if len(query) > 0 {
		u.RawQuery = query.Encode()
	}
	var rd io.Reader
	if body != nil {
		rd = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, u.String(), rd)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Notion-Version", c.version)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, parseError(resp, b)
	}
	return &Response{Status: resp.StatusCode, Body: b}, nil
}

func parseError(resp *http.Response, b []byte) *APIError {
	e := &APIError{StatusCode: resp.StatusCode}
	var env struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	}
	if json.Unmarshal(b, &env) == nil && (env.Code != "" || env.Message != "") {
		e.Code, e.Message = env.Code, env.Message
	} else {
		e.Message = strings.TrimSpace(string(b))
		if len(e.Message) > 300 {
			e.Message = e.Message[:300]
		}
	}
	if e.Message == "" {
		e.Message = http.StatusText(resp.StatusCode)
	}
	if ra := resp.Header.Get("Retry-After"); ra != "" {
		fmt.Sscanf(ra, "%d", &e.RetryAfter)
	}
	return e
}

// call은 JSON 본문을 보내고 응답 본문(JSON)을 그대로 돌려준다.
func (c *Client) call(ctx context.Context, method, path string, query url.Values, body any) (json.RawMessage, error) {
	var b []byte
	if body != nil {
		var err error
		if b, err = json.Marshal(body); err != nil {
			return nil, fmt.Errorf("notion: 요청 본문을 만들 수 없습니다: %w", err)
		}
	}
	resp, err := c.Do(ctx, method, path, query, b)
	if err != nil {
		return nil, err
	}
	return json.RawMessage(resp.Body), nil
}

// List는 목록 응답이다. Results의 각 항목은 객체 그대로다.
type List struct {
	Object     string            `json:"object"`
	Results    []json.RawMessage `json:"results"`
	NextCursor string            `json:"next_cursor,omitempty"`
	HasMore    bool              `json:"has_more"`
}

// Page는 목록 요청의 쪽 매김 값이다.
type Page struct {
	// Cursor는 앞 응답의 next_cursor(처음이면 비움).
	Cursor string
	// Size는 한 번에 받을 개수(0이면 서버 기본 100, 최대 100).
	Size int
}

func (p Page) query() url.Values {
	q := url.Values{}
	if p.Cursor != "" {
		q.Set("start_cursor", p.Cursor)
	}
	if p.Size > 0 {
		q.Set("page_size", fmt.Sprint(p.Size))
	}
	return q
}

func (p Page) apply(body map[string]any) {
	if p.Cursor != "" {
		body["start_cursor"] = p.Cursor
	}
	if p.Size > 0 {
		body["page_size"] = p.Size
	}
}

func decodeList(raw json.RawMessage, err error) (*List, error) {
	if err != nil {
		return nil, err
	}
	var l List
	if err := json.Unmarshal(raw, &l); err != nil {
		return nil, fmt.Errorf("notion: 목록 응답을 해석할 수 없습니다: %w", err)
	}
	if l.Results == nil {
		l.Results = []json.RawMessage{}
	}
	return &l, nil
}

// Collect는 fetch를 next_cursor가 끝날 때까지(또는 limit개를 채울 때까지) 되풀이해
// 결과를 모은다. limit<=0이면 끝까지다. 돌려주는 List의 HasMore는 limit에서 잘렸는지다.
func Collect(limit int, fetch func(Page) (*List, error)) (*List, error) {
	out := &List{Object: "list", Results: []json.RawMessage{}}
	cur := ""
	for {
		size := 100
		if limit > 0 && limit-len(out.Results) < size {
			size = limit - len(out.Results)
		}
		l, err := fetch(Page{Cursor: cur, Size: size})
		if err != nil {
			return nil, err
		}
		out.Results = append(out.Results, l.Results...)
		if limit > 0 && len(out.Results) >= limit {
			trimmed := len(out.Results) > limit
			out.Results = out.Results[:limit]
			out.HasMore = l.HasMore || trimmed
			if !trimmed {
				out.NextCursor = l.NextCursor
			}
			return out, nil
		}
		if !l.HasMore || l.NextCursor == "" {
			return out, nil
		}
		cur = l.NextCursor
	}
}
