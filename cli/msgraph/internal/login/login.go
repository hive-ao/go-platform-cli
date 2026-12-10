// @author Seok Kyun. Choi.
// @since 2026-12-10

// Package login runs the OAuth authorization-code flow with PKCE for a public
// client: it listens on a loopback port, sends the user to the Microsoft
// consent page and receives the code on http://localhost:<port>.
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

	"github.com/hive-ao/go-platform-cli/pkg/msgraph"
)

// Options configures Login.
type Options struct {
	// Out receives the consent URL and progress lines.
	Out io.Writer
	// OpenBrowser opens the URL; nil only prints it. Its failure is not fatal.
	OpenBrowser func(url string) error
	// Timeout bounds the wait for the redirect; zero means 5 minutes.
	Timeout time.Duration
}

// Login returns the tokens of a completed consent. It fails when Azure AD
// gave no refresh token (the CLI could not stay logged in).
func Login(ctx context.Context, cfg msgraph.OAuthConfig, opts Options) (*msgraph.Token, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("로컬 수신 포트를 열 수 없습니다: %w", err)
	}
	defer ln.Close()
	// Azure registers "http://localhost" for desktop apps and accepts any port.
	redirect := fmt.Sprintf("http://localhost:%d", ln.Addr().(*net.TCPAddr).Port)

	verifier, challenge, err := msgraph.NewPKCE()
	if err != nil {
		return nil, err
	}
	state, err := randomState()
	if err != nil {
		return nil, err
	}
	u := cfg.AuthURL(redirect, state, challenge)
	if opts.Out != nil {
		fmt.Fprintf(opts.Out, "브라우저에서 아래 주소를 열어 로그인·동의하세요:\n%s\n", u)
	}
	if opts.OpenBrowser != nil {
		if err := opts.OpenBrowser(u); err != nil && opts.Out != nil {
			fmt.Fprintf(opts.Out, "브라우저를 자동으로 열지 못했습니다(%v) — 위 주소를 직접 여세요.\n", err)
		}
	}
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = 5 * time.Minute
	}
	wctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	code, err := waitForCode(wctx, ln, state, cfg)
	if err != nil {
		return nil, err
	}
	tok, err := cfg.Exchange(ctx, code, redirect, verifier)
	if err != nil {
		return nil, err
	}
	if tok.RefreshToken == "" {
		return nil, errors.New("Microsoft가 리프레시 토큰을 주지 않았습니다 — 앱 등록의 권한에 offline_access가 있는지, 공용 클라이언트(모바일 및 데스크톱) 플랫폼인지 확인하세요")
	}
	return tok, nil
}

type result struct {
	code string
	err  error
}

func waitForCode(ctx context.Context, ln net.Listener, state string, cfg msgraph.OAuthConfig) (string, error) {
	ch := make(chan result, 1)
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("code") == "" && q.Get("error") == "" {
			http.NotFound(w, r)
			return
		}
		var res result
		switch {
		case q.Get("state") != state:
			res.err = errors.New("로그인 응답의 state가 일치하지 않습니다")
		case q.Get("error") != "":
			if ce := cfg.ConsentFromRedirect(q.Get("error"), q.Get("error_description")); ce != nil {
				res.err = ce
			} else {
				res.err = fmt.Errorf("로그인이 거부됐습니다: %s %s", q.Get("error"), q.Get("error_description"))
			}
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

// OpenBrowser opens url in the default browser.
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
