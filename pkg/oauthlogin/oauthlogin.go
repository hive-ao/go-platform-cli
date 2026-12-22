// @author Seok Kyun. Choi.
// @since 2026-12-22

// Package oauthlogin은 CLI의 OAuth 로그인 공용 코드다: 기기 코드 흐름, PKCE +
// 루프백 흐름, 갱신, 0600 토큰 파일과 파일 잠금.
//
// 공용 클라이언트를 전제로 하며 비밀은 필수가 아니다. 토큰·인가 코드·verifier는
// 오류 글에 싣지 않으며, HTTP는 http.DefaultTransport와 무관한 자기 전송 계층을
// 쓴다(디버그용으로 기본 전송을 바꾼 CLI에서도 토큰이 찍히지 않는다).
package oauthlogin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Endpoint는 OAuth 서버의 주소다. 쓰지 않는 흐름의 주소는 비워 둔다.
type Endpoint struct {
	DeviceCodeURL string
	AuthURL       string
	TokenURL      string
}

// Token은 발급받은 토큰 쌍이다. ExpiresAt이 0이면 만료하지 않는다.
type Token struct {
	AccessToken  string
	RefreshToken string
	ExpiresAt    time.Time
}

// Expired는 now + skew 시점에 접근 토큰이 만료돼 있는지 돌려준다.
func (t Token) Expired(now time.Time, skew time.Duration) bool {
	return !t.ExpiresAt.IsZero() && !now.Add(skew).Before(t.ExpiresAt)
}

// Error는 OAuth 서버가 거절한 응답이다. 응답 본문은 싣지 않는다.
type Error struct {
	Status      int
	Code        string
	Description string
}

func (e *Error) Error() string {
	msg := fmt.Sprintf("OAuth 요청이 거절됐습니다 (HTTP %d", e.Status)
	if e.Code != "" {
		msg += ", " + e.Code
	}
	msg += ")"
	if e.Description != "" {
		msg += ": " + e.Description
	}
	return msg
}

// Client는 한 OAuth 클라이언트(client_id)로 서버와 말한다.
type Client struct {
	ClientID string
	// ClientSecret은 비밀을 요구하는 서버에만 준다. 비면 보내지 않는다.
	ClientSecret string
	Endpoint     Endpoint
	// Timeout은 요청 하나의 상한이다(0이면 30초).
	Timeout time.Duration
	// Sleep은 기기 코드 폴링 사이의 대기다(nil이면 실제 대기). 시험이 바꾼다.
	Sleep func(ctx context.Context, d time.Duration) error
}

// transport는 이 패키지 전용이다.
var transport http.RoundTripper = &http.Transport{
	Proxy:               http.ProxyFromEnvironment,
	DialContext:         (&net.Dialer{Timeout: 30 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
	ForceAttemptHTTP2:   true,
	TLSHandshakeTimeout: 10 * time.Second,
	IdleConnTimeout:     90 * time.Second,
}

// response는 토큰·기기 코드 엔드포인트의 응답 칸이다. expires_in·interval은 숫자나
// 문자열로 온다.
type response struct {
	AccessToken      string      `json:"access_token"`
	RefreshToken     string      `json:"refresh_token"`
	ExpiresIn        json.Number `json:"expires_in"`
	DeviceCode       string      `json:"device_code"`
	UserCode         string      `json:"user_code"`
	VerificationURI  string      `json:"verification_uri"`
	Interval         json.Number `json:"interval"`
	Error            string      `json:"error"`
	ErrorDescription string      `json:"error_description"`
}

func seconds(n json.Number) time.Duration {
	v, err := strconv.ParseInt(n.String(), 10, 64)
	if err != nil || v < 0 {
		return 0
	}
	return time.Duration(v) * time.Second
}

// post는 form을 보내고 응답을 해석한다. error 칸이 있거나 2xx가 아니면 *Error다
// (GitHub은 200에 error를 싣는다).
func (c Client) post(ctx context.Context, endpoint string, form url.Values) (*response, error) {
	if endpoint == "" {
		return nil, errors.New("OAuth 엔드포인트가 비어 있습니다")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, fmt.Errorf("OAuth 요청을 만들 수 없습니다: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	timeout := c.Timeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	hc := &http.Client{
		Transport: transport,
		Timeout:   timeout,
		// 리다이렉트를 따라가면 요청 본문(코드·갱신 토큰)이 다른 주소로 갈 수 있다.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	res, err := hc.Do(req)
	if err != nil {
		return nil, fmt.Errorf("OAuth 서버에 연결할 수 없습니다: %w", err)
	}
	defer res.Body.Close()

	body, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("OAuth 응답을 읽을 수 없습니다: %w", err)
	}
	var out response
	decodeErr := json.Unmarshal(body, &out)
	if out.Error != "" || res.StatusCode/100 != 2 {
		return nil, &Error{Status: res.StatusCode, Code: out.Error, Description: out.ErrorDescription}
	}
	if decodeErr != nil {
		// 해석 오류는 본문 일부를 담을 수 있어 붙이지 않는다.
		return nil, errors.New("OAuth 응답을 해석할 수 없습니다")
	}
	return &out, nil
}

// token은 토큰 엔드포인트에 form을 보낸다.
func (c Client) token(ctx context.Context, form url.Values) (Token, error) {
	form.Set("client_id", c.ClientID)
	if c.ClientSecret != "" {
		form.Set("client_secret", c.ClientSecret)
	}
	res, err := c.post(ctx, c.Endpoint.TokenURL, form)
	if err != nil {
		return Token{}, err
	}
	if res.AccessToken == "" {
		return Token{}, errors.New("OAuth 응답에 접근 토큰이 없습니다")
	}
	t := Token{AccessToken: res.AccessToken, RefreshToken: res.RefreshToken}
	if d := seconds(res.ExpiresIn); d > 0 {
		t.ExpiresAt = time.Now().Add(d).UTC().Truncate(time.Second)
	}
	return t, nil
}

// Refresh는 갱신 토큰으로 새 쌍을 받는다. 서버가 갱신 토큰을 새로 주지 않으면
// 보낸 것을 그대로 돌려준다.
func (c Client) Refresh(ctx context.Context, refreshToken string) (Token, error) {
	if refreshToken == "" {
		return Token{}, errors.New("갱신 토큰이 없습니다")
	}
	t, err := c.token(ctx, url.Values{"grant_type": {"refresh_token"}, "refresh_token": {refreshToken}})
	if err != nil {
		return Token{}, err
	}
	if t.RefreshToken == "" {
		t.RefreshToken = refreshToken
	}
	return t, nil
}
