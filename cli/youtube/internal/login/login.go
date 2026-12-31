// @author Seok Kyun. Choi.
// @since 2026-10-09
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
	"time"

	"golang.org/x/oauth2"

	"github.com/hive-ao/go-integrations-sdk/pkg/youtube"
	"github.com/hive-ao/go-platform-cli/pkg/oauthlogin"
)

// Store saves the token obtained by Login.
type Store interface {
	Save(ctx context.Context, tok *oauth2.Token) error
}

// Options configures Login.
type Options struct {
	// Out receives the consent URL and progress lines.
	Out io.Writer
	// OpenBrowser opens the consent URL; nil only prints it. Its failure is
	// not fatal — the user can open the printed URL by hand.
	OpenBrowser func(url string) error
	// Timeout bounds the wait for the browser redirect; zero means 5 minutes.
	Timeout time.Duration
	// ReturnTo, when set, makes Cloud finish the login in a browser on another
	// device (oauthlogin.Cloud.WebLogin): Out gets only the web_login line and
	// no browser is opened.
	ReturnTo string
}

// Login runs the OAuth loopback flow for a desktop-app client: it listens on
// a random 127.0.0.1 port, sends the user to the consent page, receives the
// code on the redirect, exchanges it and saves the token. It fails when
// Google returned no refresh token, because the CLI could not stay logged in.
func Login(ctx context.Context, clientSecretJSON []byte, store Store, opts Options) (*oauth2.Token, error) {
	cfg, err := youtube.OAuthConfig(clientSecretJSON, "")
	if err != nil {
		return nil, err
	}
	return WithConfig(ctx, cfg, store, opts)
}

// WithConfig is Login for a client that is already an oauth2.Config (its
// redirect URL is set here). The flow uses PKCE (S256). A nil store saves
// nothing.
func WithConfig(ctx context.Context, client *oauth2.Config, store Store, opts Options) (*oauth2.Token, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("로컬 수신 포트를 열 수 없습니다: %w", err)
	}
	defer ln.Close()

	cfg := *client
	cfg.RedirectURL = "http://" + ln.Addr().String()
	state, err := randomState()
	if err != nil {
		return nil, err
	}

	verifier := oauth2.GenerateVerifier()
	opts.show(cfg.AuthCodeURL(state, oauth2.AccessTypeOffline, oauth2.SetAuthURLParam("prompt", "consent"),
		oauth2.S256ChallengeOption(verifier)))

	wctx, cancel := context.WithTimeout(ctx, opts.timeout())
	defer cancel()
	code, err := waitForCode(wctx, ln, state)
	if err != nil {
		return nil, err
	}

	tok, err := cfg.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		return nil, SanitizeError(err)
	}
	if tok.RefreshToken == "" {
		return nil, errors.New("Google이 리프레시 토큰을 주지 않았습니다 — https://myaccount.google.com/permissions 에서 이 앱의 접근을 제거한 뒤 다시 로그인하세요")
	}
	if store != nil {
		if err := store.Save(ctx, tok); err != nil {
			return nil, fmt.Errorf("토큰을 저장할 수 없습니다: %w", err)
		}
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

// Cloud gets youtube:write consent through the hive cloud and returns the
// token with the scopes actually granted. The PC holds no client id or secret.
func Cloud(ctx context.Context, opts Options) (*oauth2.Token, []string, error) {
	wctx, cancel := context.WithTimeout(ctx, opts.timeout())
	defer cancel()
	services := map[string]string{"youtube": "write"}
	var t oauthlogin.CloudToken
	var err error
	if opts.ReturnTo != "" {
		t, err = oauthlogin.Cloud{}.WebLogin(wctx, services, opts.ReturnTo, opts.Out)
	} else {
		t, err = oauthlogin.Cloud{}.Login(wctx, services, opts.show)
	}
	if err != nil {
		return nil, nil, err
	}
	return &oauth2.Token{AccessToken: t.AccessToken, RefreshToken: t.RefreshToken, TokenType: "Bearer", Expiry: t.ExpiresAt}, t.Scopes, nil
}

// SanitizeError replaces a token endpoint error, whose text carries the raw
// response body, with one holding only status, code and description.
func SanitizeError(err error) error {
	var re *oauth2.RetrieveError
	if !errors.As(err, &re) {
		return err
	}
	status := http.StatusUnauthorized
	msg := re.ErrorDescription
	if msg == "" && re.Response != nil {
		msg = "토큰 엔드포인트 응답 " + re.Response.Status
	}
	return &youtube.APIError{StatusCode: status, Reason: re.ErrorCode, Message: msg}
}

type callbackResult struct {
	code string
	err  error
}

// waitForCode serves the loopback redirect on ln until it receives the
// authorization code, the user denies, the state does not match or ctx ends.
func waitForCode(ctx context.Context, ln net.Listener, state string) (string, error) {
	ch := make(chan callbackResult, 1)
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("code") == "" && q.Get("error") == "" {
			http.NotFound(w, r) // favicon etc.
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
