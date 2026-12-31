// @author Seok Kyun. Choi.
// @since 2026-12-23

package oauthlogin

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

// CloudURL은 구글 로그인·갱신을 중계하는 클라우드의 주소다. 시험만 바꾼다 —
// 환경 변수나 설정으로는 바꾸지 않는다(토큰이 다른 곳으로 갈 수 있다).
var CloudURL = "https://hive.autocastify.com"

// 클라우드 오류 코드. 서버가 준 코드 말고 이 패키지가 더하는 것은 CodeUnreachable뿐이다.
const (
	CodeInvalidGrant  = "invalid_grant"
	CodeNotConfigured = "not_configured"
	CodeRateLimited   = "rate_limited"
	CodeUnreachable   = "unreachable"
)

// CloudError는 클라우드가 거절했거나 닿지 못한 오류다. 요청·응답 본문은 싣지 않는다.
type CloudError struct {
	Status int
	Code   string
	Err    error
}

func (e *CloudError) Error() string {
	switch {
	case e.LoginAgain():
		return "구글 로그인이 만료됐거나 취소됐습니다. auth login으로 다시 로그인하세요 (" + e.Code + ")"
	case e.Code == CodeNotConfigured:
		return "하이브 클라우드의 구글 로그인이 아직 열리지 않았습니다"
	case e.Code == "service_disabled" || e.Code == "unknown_service" || e.Code == "bad_level":
		return "고른 서비스나 권한 크기를 지금은 로그인할 수 없습니다 (" + e.Code + ") — auth builtin의 readyServices를 확인하세요"
	case e.Code == CodeRateLimited:
		return "하이브 클라우드 요청이 너무 잦습니다. 1분 뒤 다시 해 보세요"
	case e.Code == CodeUnreachable:
		return fmt.Sprintf("하이브 클라우드에 닿지 않습니다. 잠시 뒤 다시 해 보세요: %v", e.Err)
	case e.Temporary():
		return fmt.Sprintf("구글 로그인 중계가 잠시 안 됩니다. 저장한 토큰은 그대로이니 나중에 다시 해 보세요 (HTTP %d %s)", e.Status, e.Code)
	}
	return fmt.Sprintf("하이브 클라우드가 요청을 거절했습니다 (HTTP %d %s)", e.Status, e.Code)
}

// Unwrap returns the transport error, if any.
func (e *CloudError) Unwrap() error { return e.Err }

// LoginAgain은 저장한 갱신 토큰으로는 더 안 되는 경우다.
func (e *CloudError) LoginAgain() bool {
	return e.Code == CodeInvalidGrant || e.Code == "bad_refresh_token"
}

// Temporary는 나중에 다시 해 볼 오류다. 토큰은 살아 있을 수 있다.
func (e *CloudError) Temporary() bool {
	if e.Code == CodeNotConfigured {
		return false
	}
	return e.Code == CodeUnreachable || e.Code == CodeRateLimited || e.Status == http.StatusTooManyRequests || e.Status >= 500
}

// Class는 CLI의 --agent error.code와 종료 코드다.
func (e *CloudError) Class() (code string, exit int) {
	switch {
	case e.LoginAgain(), e.Code == CodeNotConfigured:
		return "auth", 2
	case e.Code == CodeRateLimited:
		return "quota", 5
	case e.Temporary():
		return "network", 6
	case e.Status == http.StatusBadRequest:
		return "invalid_argument", 3
	}
	return "error", 1
}

// Cloud는 /auth/google/* 끝점을 부른다. 제로 값이면 CloudURL과 30초다.
type Cloud struct {
	BaseURL string
	Timeout time.Duration
}

// CloudStatus는 로그인할 수 있는지와 켜진 서비스(이름 → 권한 크기)다.
type CloudStatus struct {
	Ready    bool                `json:"ready"`
	Services map[string][]string `json:"services"`
}

// CloudToken은 로그인이나 갱신이 돌려준 것이다. Scopes는 실제로 허락된 범위다.
type CloudToken struct {
	Token
	Scopes []string
}

type cloudResponse struct {
	CloudStatus
	LoginID      string      `json:"login_id"`
	Secret       string      `json:"secret"`
	GoogleURL    string      `json:"google_url"`
	LoginURL     string      `json:"login_url"`
	AccessToken  string      `json:"access_token"`
	RefreshToken string      `json:"refresh_token"`
	ExpiresIn    json.Number `json:"expires_in"`
	Scopes       []string    `json:"scopes"`
	Error        string      `json:"error"`
}

func (c Cloud) call(ctx context.Context, method, path string, in any) (*cloudResponse, error) {
	base := c.BaseURL
	if base == "" {
		base = CloudURL
	}
	var body io.Reader
	if in != nil {
		data, err := json.Marshal(in)
		if err != nil {
			return nil, fmt.Errorf("요청을 만들 수 없습니다: %w", err)
		}
		body = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(base, "/")+"/auth/google/"+path, body)
	if err != nil {
		return nil, fmt.Errorf("요청을 만들 수 없습니다: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	timeout := c.Timeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	hc := &http.Client{
		Transport: transport,
		Timeout:   timeout,
		// 본문(갱신 토큰)이 다른 주소로 가지 않게 리다이렉트를 따라가지 않는다.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	res, err := hc.Do(req)
	if err != nil {
		return nil, &CloudError{Code: CodeUnreachable, Err: err}
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return nil, &CloudError{Code: CodeUnreachable, Err: err}
	}
	var out cloudResponse
	decodeErr := json.Unmarshal(data, &out)
	if res.StatusCode/100 != 2 {
		return nil, &CloudError{Status: res.StatusCode, Code: errorCode(out.Error)}
	}
	if decodeErr != nil {
		return nil, &CloudError{Status: http.StatusBadGateway, Code: "bad_response"}
	}
	return &out, nil
}

// errorCode는 코드 꼴이 아닌 error 값(본문 일부를 되돌려 적은 것)을 버린다.
func errorCode(s string) string {
	if len(s) > 40 || strings.Trim(s, "abcdefghijklmnopqrstuvwxyz_") != "" {
		return ""
	}
	return s
}

// OpenBrowser는 기본 브라우저로 url을 연다(macOS open, Linux xdg-open, Windows rundll32).
func OpenBrowser(url string) error {
	name, args := browserCommand(runtime.GOOS, url)
	return exec.Command(name, args...).Start()
}

func browserCommand(goos, url string) (string, []string) {
	switch goos {
	case "darwin":
		return "open", []string{url}
	case "windows":
		return "rundll32", []string{"url.dll,FileProtocolHandler", url}
	}
	return "xdg-open", []string{url}
}

// Status는 로그인할 수 있는지 묻는다. 끝점이 아직 없는 서버(404)는 준비 안 됨이고,
// 닿지 않거나 서버가 아픈 것은 오류다.
func (c Cloud) Status(ctx context.Context) (CloudStatus, error) {
	res, err := c.call(ctx, http.MethodGet, "status", nil)
	var ce *CloudError
	if errors.As(err, &ce) && ce.Status == http.StatusNotFound {
		return CloudStatus{}, nil
	}
	if err != nil {
		return CloudStatus{}, err
	}
	return res.CloudStatus, nil
}

// Refresh는 갱신 토큰으로 새 접근 토큰을 받는다. 응답에 갱신 토큰이 없으면 보낸 것을 둔다.
func (c Cloud) Refresh(ctx context.Context, refreshToken string) (CloudToken, error) {
	if refreshToken == "" {
		return CloudToken{}, errors.New("갱신 토큰이 없습니다")
	}
	res, err := c.call(ctx, http.MethodPost, "refresh", map[string]string{"refresh_token": refreshToken})
	if err != nil {
		return CloudToken{}, err
	}
	if res.RefreshToken == "" {
		res.RefreshToken = refreshToken
	}
	return res.token()
}

func (r *cloudResponse) token() (CloudToken, error) {
	if r.AccessToken == "" {
		return CloudToken{}, &CloudError{Status: http.StatusBadGateway, Code: "bad_response"}
	}
	t := CloudToken{Token: Token{AccessToken: r.AccessToken, RefreshToken: r.RefreshToken}, Scopes: r.Scopes}
	if d := seconds(r.ExpiresIn); d > 0 {
		t.ExpiresAt = time.Now().Add(d).UTC().Truncate(time.Second)
	}
	return t, nil
}

// Login은 고른 서비스(이름 → 권한 크기)의 동의를 클라우드를 거쳐 받는다. 루프백으로
// ticket을 받아 take로 토큰을 한 번 가져온다. show는 동의 주소를 받는다.
// ctx가 끝나면 그만둔다.
func (c Cloud) Login(ctx context.Context, services map[string]string, show func(authURL string)) (CloudToken, error) {
	return c.login(ctx, services, "", func(start *cloudResponse, _ string) { show(start.GoogleURL) })
}

// CheckReturnTo는 WebLogin에 줄 돌아올 주소를 검사한다: https이고 호스트가 있으며
// 계정 정보와 조각이 없어야 한다.
func CheckReturnTo(returnTo string) error {
	u, err := url.Parse(returnTo)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || strings.Contains(returnTo, "#") {
		return errors.New("--return-to는 계정 정보와 조각(#)이 없는 https 주소여야 합니다")
	}
	return nil
}

// WebLogin은 다른 기기의 브라우저에서 끝내는 Login이다. 클라우드는 동의 뒤 브라우저를
// returnTo로 보내고, 그 주소를 받은 쪽이 login_id와 ticket을 이 루프백에 넘긴다.
// out에는 여는 주소와 루프백을 JSON 한 줄로 알린다(부른 프로그램이 읽는다). 브라우저는
// 열지 않는다. 클라우드가 returnTo를 받지 않으면 error가 unsupported인 줄을 쓴다.
func (c Cloud) WebLogin(ctx context.Context, services map[string]string, returnTo string, out io.Writer) (CloudToken, error) {
	if err := CheckReturnTo(returnTo); err != nil {
		return CloudToken{}, err
	}
	t, err := c.login(ctx, services, returnTo, func(start *cloudResponse, callback string) {
		writeWebLogin(out, webLogin{LoginID: start.LoginID, LoginURL: start.LoginURL, Callback: callback})
	})
	var ce *CloudError
	if errors.As(err, &ce) && ce.Status == http.StatusBadRequest && ce.Code == "bad_return_to" {
		writeWebLogin(out, webLogin{Error: "unsupported"})
	}
	return t, err
}

type webLogin struct {
	LoginID  string `json:"login_id,omitempty"`
	LoginURL string `json:"login_url,omitempty"`
	Callback string `json:"callback,omitempty"`
	Error    string `json:"error,omitempty"`
}

func writeWebLogin(out io.Writer, w webLogin) {
	enc := json.NewEncoder(out)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(map[string]webLogin{"web_login": w})
}

// login은 Login과 WebLogin의 공통 흐름이다. returnTo가 비면 루프백이 돌아올 주소다.
// started는 루프백이 콜백을 받을 수 있게 된 뒤에 한 번 불린다.
func (c Cloud) login(ctx context.Context, services map[string]string, returnTo string, started func(start *cloudResponse, callback string)) (CloudToken, error) {
	verifier := randomString()
	sum := sha256.Sum256([]byte(verifier))

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return CloudToken{}, fmt.Errorf("로컬 수신 포트를 열 수 없습니다: %w", err)
	}
	defer ln.Close()

	callback := "http://" + ln.Addr().String() + "/callback"
	web := returnTo != ""
	if !web {
		returnTo = callback
	}
	start, err := c.call(ctx, http.MethodPost, "start", map[string]any{
		"return_to":      returnTo,
		"code_challenge": base64.RawURLEncoding.EncodeToString(sum[:]),
		"services":       services,
	})
	var ce *CloudError
	if errors.As(err, &ce) && ce.Status == http.StatusNotFound {
		ce.Code = CodeNotConfigured // 끝점이 아직 없는 서버
	}
	if err != nil {
		return CloudToken{}, err
	}
	open := start.GoogleURL
	if web {
		open = start.LoginURL
	}
	if start.LoginID == "" || start.Secret == "" || !webURL(open) {
		return CloudToken{}, &CloudError{Status: http.StatusBadGateway, Code: "bad_response"}
	}

	got := make(chan url.Values, 1)
	srv := &http.Server{
		ReadHeaderTimeout: 10 * time.Second,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			// 다른 로그인의 것(예전 탭)이나 favicon은 무시한다.
			if r.URL.Path != "/callback" || q.Get("login_id") != start.LoginID || (q.Get("ticket") == "" && q.Get("error") == "") {
				http.NotFound(w, r)
				return
			}
			page := "로그인이 끝났습니다. 이 창을 닫고 터미널로 돌아가세요."
			if q.Get("ticket") == "" {
				page = "로그인에 실패했습니다. 터미널을 확인하세요."
			}
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			_, _ = io.WriteString(w, page)
			select {
			case got <- q:
			default:
			}
		}),
	}
	go func() { _ = srv.Serve(ln) }()
	defer func() {
		sctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
		defer cancel()
		_ = srv.Shutdown(sctx)
	}()

	started(start, callback)

	var q url.Values
	select {
	case <-ctx.Done():
		return CloudToken{}, fmt.Errorf("브라우저 응답을 기다리다 시간이 끝났습니다: %w", ctx.Err())
	case q = <-got:
	}
	if q.Get("ticket") == "" {
		if q.Get("error") == "denied" {
			return CloudToken{}, errors.New("동의가 거부됐습니다")
		}
		return CloudToken{}, errors.New("구글에서 토큰을 받지 못했습니다. 다시 로그인하세요")
	}
	res, err := c.call(ctx, http.MethodPost, "take", map[string]string{
		"login_id": start.LoginID, "secret": start.Secret, "ticket": q.Get("ticket"), "code_verifier": verifier,
	})
	if err != nil {
		return CloudToken{}, err
	}
	if res.RefreshToken == "" {
		return CloudToken{}, errors.New("구글이 리프레시 토큰을 주지 않았습니다 — 다시 로그인하세요")
	}
	return res.token()
}

func webURL(s string) bool {
	return strings.HasPrefix(s, "https://") || strings.HasPrefix(s, "http://")
}

// 준비 안 된 까닭.
const (
	NotReadyPreparing   = "preparing"   // 아직 열리지 않았다
	NotReadyUnreachable = "unreachable" // 하이브 클라우드에 닿지 않는다
)

// Readiness는 `auth builtin`의 답이다. 서비스는 이 CLI가 쓰는 것 중 켜진 것이다.
type Readiness struct {
	Ready    bool
	Services []string
	Reason   string
}

// Readiness는 짧은 시간 제한으로 status를 물어 supported 중 켜진 서비스를 답한다.
func (c Cloud) Readiness(ctx context.Context, supported ...string) Readiness {
	if c.Timeout <= 0 {
		c.Timeout = 3 * time.Second
	}
	st, err := c.Status(ctx)
	if err != nil {
		return Readiness{Services: []string{}, Reason: NotReadyUnreachable}
	}
	on := []string{}
	for _, s := range supported {
		if _, ok := st.Services[s]; ok && st.Ready {
			on = append(on, s)
		}
	}
	if len(on) == 0 {
		return Readiness{Services: on, Reason: NotReadyPreparing}
	}
	return Readiness{Ready: true, Services: on}
}
