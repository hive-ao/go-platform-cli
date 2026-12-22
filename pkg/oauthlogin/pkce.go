// @author Seok Kyun. Choi.
// @since 2026-12-22

package oauthlogin

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// PKCEOptions는 PKCE + 루프백 로그인의 설정이다.
type PKCEOptions struct {
	// ListenAddr은 루프백 주소다(예: 127.0.0.1:17171). 앱에 등록한 되돌아올
	// 주소와 글자까지 같아야 하면 고정 포트를 준다. 포트 0이면 임의 포트다.
	ListenAddr string
	// Path는 되돌아올 경로다(예: /callback).
	Path   string
	Scopes []string
	// AuthParams는 인가 주소에 덧붙이는 인자다(예: access_type=offline,
	// prompt=consent). 흐름이 정하는 인자는 덮지 못한다.
	AuthParams url.Values
	// Open은 인가 주소를 받는다. 주소를 사람에게 보여 주고 브라우저를 여는 일이다.
	Open func(authURL string)
}

// PKCE는 인가 코드 + PKCE(S256) 흐름이다. 루프백 서버가 되돌아온 코드를 받아
// 토큰으로 교환한다. ctx가 끝나면 그만둔다.
func (c Client) PKCE(ctx context.Context, o PKCEOptions) (Token, error) {
	verifier, state := randomString(), randomString()
	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])

	ln, err := net.Listen("tcp", o.ListenAddr)
	if err != nil {
		return Token{}, fmt.Errorf("로그인 응답을 받을 %s 를 열 수 없습니다(다른 프로그램이 쓰고 있는지 확인하세요): %w", o.ListenAddr, err)
	}
	redirectURI := "http://" + ln.Addr().String() + o.Path

	type result struct {
		code string
		err  error
	}
	got := make(chan result, 1)
	srv := &http.Server{
		ReadHeaderTimeout: 10 * time.Second,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			// state가 다른 요청은 이 로그인의 응답이 아니다 — 무시하고 계속 기다린다.
			if r.URL.Path != o.Path || q.Get("state") != state {
				http.NotFound(w, r)
				return
			}
			res := result{code: q.Get("code")}
			page := "로그인이 끝났습니다. 이 창을 닫고 터미널로 돌아가세요."
			if res.code == "" {
				res.err = fmt.Errorf("로그인이 거절됐습니다: %s %s", q.Get("error"), q.Get("error_description"))
				page = "로그인에 실패했습니다. 터미널을 확인하세요."
			}
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			_, _ = io.WriteString(w, page)
			select {
			case got <- res:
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

	sep := "?"
	if strings.Contains(c.Endpoint.AuthURL, "?") {
		sep = "&"
	}
	params := url.Values{}
	for k, v := range o.AuthParams {
		params[k] = v
	}
	for k, v := range map[string]string{
		"response_type":         "code",
		"client_id":             c.ClientID,
		"redirect_uri":          redirectURI,
		"scope":                 strings.Join(o.Scopes, " "),
		"state":                 state,
		"code_challenge":        challenge,
		"code_challenge_method": "S256",
	} {
		params.Set(k, v)
	}
	o.Open(c.Endpoint.AuthURL + sep + params.Encode())

	select {
	case <-ctx.Done():
		return Token{}, fmt.Errorf("브라우저 응답을 기다리다 시간이 끝났습니다: %w", ctx.Err())
	case res := <-got:
		if res.err != nil {
			return Token{}, res.err
		}
		t, err := c.token(ctx, url.Values{
			"grant_type":    {"authorization_code"},
			"code":          {res.code},
			"redirect_uri":  {redirectURI},
			"code_verifier": {verifier},
		})
		var oe *Error
		if errors.As(err, &oe) {
			// 서버가 설명에 코드·verifier를 되돌려 적어도 내보내지 않는다.
			oe.Description = strings.NewReplacer(res.code, "***", verifier, "***").Replace(oe.Description)
			if c.ClientSecret != "" {
				oe.Description = strings.ReplaceAll(oe.Description, c.ClientSecret, "***")
			}
		}
		return t, err
	}
}

// randomString은 verifier·state로 쓰는 43자 URL 안전 난수다.
func randomString() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b) // crypto/rand.Read는 실패하지 않는다.
	return base64.RawURLEncoding.EncodeToString(b)
}
