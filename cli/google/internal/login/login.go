// @author Seok Kyun. Choi.
// @since 2026-12-10
package login

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"os/exec"
	"runtime"
	"time"

	"github.com/hive-ao/go-platform-cli/pkg/google"
	"github.com/hive-ao/go-platform-cli/pkg/oauthlogin"
)

// Options는 Login의 설정이다.
type Options struct {
	// Out은 동의 주소와 진행 줄을 받는다.
	Out io.Writer
	// OpenBrowser가 nil이면 주소만 출력한다. 실패해도 치명적이지 않다 — 주소를 직접 열면 된다.
	OpenBrowser func(url string) error
	// Timeout은 브라우저 응답을 기다리는 시간이다. 0이면 5분.
	Timeout time.Duration
	// HTTP는 토큰 교환에 쓰는 클라이언트다(테스트용). nil이면 기본.
	HTTP *http.Client
	// ReturnTo가 있으면 Cloud는 다른 기기의 브라우저에서 끝내는 로그인을 하고
	// (oauthlogin.Cloud.WebLogin) Out에 알리는 줄만 쓴다. 브라우저는 열지 않는다.
	ReturnTo string
}

// Login은 설치형 앱의 루프백 + PKCE 흐름을 돌린다: 127.0.0.1의 임의 포트를 열고,
// 동의 화면으로 보내고, 리다이렉트로 받은 code를 토큰으로 바꾼다.
// 구글이 리프레시 토큰을 주지 않으면 실패한다(로그인을 유지할 수 없다).
func Login(ctx context.Context, cfg google.OAuthConfig, opts Options) (*google.Token, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("로컬 수신 포트를 열 수 없습니다: %w", err)
	}
	defer ln.Close()
	redirect := "http://" + ln.Addr().String()

	state, err := randomState()
	if err != nil {
		return nil, err
	}
	verifier, challenge, err := google.NewPKCE()
	if err != nil {
		return nil, err
	}
	opts.show(cfg.AuthCodeURL(redirect, state, challenge))
	wctx, cancel := context.WithTimeout(ctx, opts.timeout())
	defer cancel()
	code, err := waitForCode(wctx, ln, state)
	if err != nil {
		return nil, err
	}
	tok, err := cfg.Exchange(ctx, opts.HTTP, redirect, code, verifier)
	if err != nil {
		return nil, err
	}
	if tok.RefreshToken == "" {
		return nil, errors.New("구글이 리프레시 토큰을 주지 않았습니다 — https://myaccount.google.com/permissions 에서 이 앱의 접근을 제거한 뒤 다시 로그인하세요")
	}
	return tok, nil
}

func (o Options) show(url string) {
	if o.Out != nil {
		fmt.Fprintf(o.Out, "브라우저에서 아래 주소를 열어 동의하세요:\n%s\n", url)
	}
	if o.OpenBrowser != nil {
		if err := o.OpenBrowser(url); err != nil && o.Out != nil {
			fmt.Fprintf(o.Out, "브라우저를 자동으로 열지 못했습니다(%v) — 위 주소를 직접 여세요.\n", err)
		}
	}
}

func (o Options) timeout() time.Duration {
	if o.Timeout <= 0 {
		return 5 * time.Minute
	}
	return o.Timeout
}

// Cloud는 하이브 클라우드를 거쳐 고른 서비스의 동의를 받는다. PC에는 클라이언트 id도
// 비밀도 없고 구글의 토큰 주소를 직접 부르지 않는다.
func Cloud(ctx context.Context, services map[google.Service]google.Level, opts Options) (*google.Token, error) {
	req := map[string]string{}
	for s, l := range services {
		req[string(s)] = string(l)
	}
	wctx, cancel := context.WithTimeout(ctx, opts.timeout())
	defer cancel()
	var t oauthlogin.CloudToken
	var err error
	if opts.ReturnTo != "" {
		t, err = oauthlogin.Cloud{}.WebLogin(wctx, req, opts.ReturnTo, opts.Out)
	} else {
		t, err = oauthlogin.Cloud{}.Login(wctx, req, opts.show)
	}
	if err != nil {
		return nil, err
	}
	return &google.Token{AccessToken: t.AccessToken, RefreshToken: t.RefreshToken, TokenType: "Bearer", Expiry: t.ExpiresAt, Scopes: t.Scopes}, nil
}

type callbackResult struct {
	code string
	err  error
}

// waitForCode는 리다이렉트를 받아 code를 돌려준다. 거부·state 불일치·시간 초과는 오류다.
func waitForCode(ctx context.Context, ln net.Listener, state string) (string, error) {
	ch := make(chan callbackResult, 1)
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("code") == "" && q.Get("error") == "" {
			http.NotFound(w, r)
			return
		}
		var res callbackResult
		switch {
		case q.Get("state") != state:
			res.err = errors.New("로그인 응답의 state가 일치하지 않습니다")
		case q.Get("error") != "":
			res.err = fmt.Errorf("동의가 거부됐습니다: %s", q.Get("error"))
		default:
			res.code = q.Get("code")
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if res.err != nil {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintf(w, "<p>로그인 실패: %s</p>", html.EscapeString(res.err.Error()))
		} else {
			fmt.Fprint(w, "<p>로그인 완료. 이 창을 닫고 터미널로 돌아가세요.</p>")
		}
		select {
		case ch <- res:
		default:
		}
	})
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	go func() { _ = srv.Serve(ln) }()
	defer func() {
		sctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = srv.Shutdown(sctx)
	}()

	select {
	case res := <-ch:
		return res.code, res.err
	case <-ctx.Done():
		return "", fmt.Errorf("로그인 응답을 기다리다 시간이 초과됐습니다: %w", ctx.Err())
	}
}

func randomState() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("state를 만들 수 없습니다: %w", err)
	}
	return hex.EncodeToString(b), nil
}

// OpenBrowser는 기본 브라우저로 url을 연다(macOS open, Linux xdg-open, Windows rundll32).
func OpenBrowser(url string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "linux":
		cmd = exec.Command("xdg-open", url)
	default:
		return fmt.Errorf("지원하지 않는 OS입니다: %s", runtime.GOOS)
	}
	return cmd.Start()
}
