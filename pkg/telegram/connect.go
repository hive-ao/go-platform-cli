// @author Seok Kyun. Choi.
// @since 2026-12-10
package telegram

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/gotd/td/bin"
	"github.com/gotd/td/session"
	"github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/auth"
	"github.com/gotd/td/tg"
	"github.com/gotd/td/tgerr"
)

// AccountConfig는 계정 API 연결 설정이다. 셋 다 비밀이다 — APIHash·Session은 로그에 남기지 않는다.
type AccountConfig struct {
	APIID   int
	APIHash string
	// Session은 auth login이 만든 세션 문자열이다. 로그인 전에는 비어 있다.
	Session string
	// SendInterval은 보내기 사이의 최소 간격이다(0이면 DefaultSendInterval).
	SendInterval time.Duration
	// MaxFloodWait는 FLOOD_WAIT를 기다려 줄 최대 시간이다(0이면 DefaultMaxFloodWait).
	MaxFloodWait time.Duration
}

func (c AccountConfig) check() error {
	if c.APIID == 0 || c.APIHash == "" {
		return errors.New("api id·api hash가 설정되어 있지 않습니다 — my.telegram.org에서 받은 값을 default.api_id·default.api_hash에 넣으세요")
	}
	return nil
}

// EncodeSession은 gotd 세션 바이트를 설정에 넣을 문자열로 바꾼다.
func EncodeSession(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

// DecodeSession은 세션 문자열을 gotd 세션 바이트로 되돌린다.
func DecodeSession(s string) ([]byte, error) {
	b, err := base64.RawURLEncoding.DecodeString(strings.TrimSpace(s))
	if err != nil {
		return nil, errors.New("세션 문자열이 올바르지 않습니다 — 'telegram-cli auth login'으로 다시 만드세요")
	}
	return b, nil
}

// floodRetry는 FLOOD_WAIT를 max 안이면 기다렸다 다시 보내고, 넘으면 *FloodWaitError로 돌려주는 미들웨어다.
func floodRetry(max time.Duration, sleep sleeper) telegram.Middleware {
	return telegram.MiddlewareFunc(func(next tg.Invoker) telegram.InvokeFunc {
		return func(ctx context.Context, input bin.Encoder, output bin.Decoder) error {
			for attempt := 0; ; attempt++ {
				err := next.Invoke(ctx, input, output)
				d, ok := tgerr.AsFloodWait(err)
				if !ok {
					return err
				}
				if d > max || attempt >= maxFloodRetries {
					return &FloodWaitError{Wait: d}
				}
				if err := sleep(ctx, d+time.Second); err != nil {
					return err
				}
			}
		}
	})
}

func newClient(cfg AccountConfig, st *session.StorageMemory) *telegram.Client {
	max := cfg.MaxFloodWait
	if max <= 0 {
		max = DefaultMaxFloodWait
	}
	return telegram.NewClient(cfg.APIID, cfg.APIHash, telegram.Options{
		SessionStorage: st,
		NoUpdates:      true,
		Middlewares:    []telegram.Middleware{floodRetry(max, realSleep)},
	})
}

func loadStorage(ctx context.Context, cfg AccountConfig) (*session.StorageMemory, error) {
	st := &session.StorageMemory{}
	if cfg.Session != "" {
		b, err := DecodeSession(cfg.Session)
		if err != nil {
			return nil, err
		}
		if err := st.StoreSession(ctx, b); err != nil {
			return nil, err
		}
	}
	return st, nil
}

func (c AccountConfig) interval() time.Duration {
	if c.SendInterval > 0 {
		return c.SendInterval
	}
	return DefaultSendInterval
}

// RunAccount는 세션으로 연결해 로그인 상태를 확인한 뒤 f를 부른다. 세션이 없거나 만료됐으면
// ErrNotLoggedIn이다.
func RunAccount(ctx context.Context, cfg AccountConfig, f func(ctx context.Context, a *Account) error) error {
	if err := cfg.check(); err != nil {
		return err
	}
	if cfg.Session == "" {
		return ErrNotLoggedIn
	}
	st, err := loadStorage(ctx, cfg)
	if err != nil {
		return err
	}
	client := newClient(cfg, st)
	return client.Run(ctx, func(ctx context.Context) error {
		status, err := client.Auth().Status(ctx)
		if err != nil {
			return err
		}
		if !status.Authorized {
			return ErrNotLoggedIn
		}
		return f(ctx, newAccount(client.API(), cfg.interval()))
	})
}

// Authenticator는 대화형 로그인 입력(전화번호·코드·2단계 비밀번호)을 받는 쪽이다.
type Authenticator interface {
	Phone(ctx context.Context) (string, error)
	Code(ctx context.Context) (string, error)
	Password(ctx context.Context) (string, error)
}

type flowAuth struct{ a Authenticator }

func (f flowAuth) Phone(ctx context.Context) (string, error)    { return f.a.Phone(ctx) }
func (f flowAuth) Password(ctx context.Context) (string, error) { return f.a.Password(ctx) }
func (f flowAuth) Code(ctx context.Context, _ *tg.AuthSentCode) (string, error) {
	return f.a.Code(ctx)
}
func (f flowAuth) AcceptTermsOfService(context.Context, tg.HelpTermsOfService) error { return nil }
func (f flowAuth) SignUp(context.Context) (auth.UserInfo, error) {
	return auth.UserInfo{}, errors.New("이 전화번호는 텔레그램 계정이 없습니다 — 가입은 텔레그램 앱에서 하세요")
}

// Login은 전화번호·코드·(있으면) 2단계 비밀번호로 로그인하고 세션 문자열과 계정 정보를 돌려준다.
// 이미 로그인된 세션이면 입력을 받지 않고 그대로 돌려준다.
func Login(ctx context.Context, cfg AccountConfig, a Authenticator) (session string, me Self, err error) {
	if err := cfg.check(); err != nil {
		return "", Self{}, err
	}
	st, err := loadStorage(ctx, cfg)
	if err != nil {
		return "", Self{}, err
	}
	client := newClient(cfg, st)
	err = client.Run(ctx, func(ctx context.Context) error {
		if err := auth.NewFlow(flowAuth{a}, auth.SendCodeOptions{}).Run(ctx, client.Auth()); err != nil {
			return fmt.Errorf("로그인하지 못했습니다: %w", err)
		}
		me, err = newAccount(client.API(), 0).Me(ctx)
		return err
	})
	if err != nil {
		return "", Self{}, err
	}
	b, err := st.LoadSession(ctx)
	if err != nil {
		return "", Self{}, fmt.Errorf("세션을 꺼낼 수 없습니다: %w", err)
	}
	return EncodeSession(b), me, nil
}

// Status는 세션이 로그인 상태인지 확인한다. 세션이 없으면 (false, nil)이다.
func Status(ctx context.Context, cfg AccountConfig) (bool, Self, error) {
	if err := cfg.check(); err != nil {
		return false, Self{}, err
	}
	if cfg.Session == "" {
		return false, Self{}, nil
	}
	var me Self
	err := RunAccount(ctx, cfg, func(ctx context.Context, a *Account) (e error) {
		me, e = a.Me(ctx)
		return e
	})
	if errors.Is(err, ErrNotLoggedIn) {
		return false, Self{}, nil
	}
	return err == nil, me, err
}

// LogOut은 서버 쪽 세션을 폐기한다 — 되돌릴 수 없다(같은 세션 문자열은 다시 쓸 수 없다).
// 호출자가 허용 목록으로 막는다. 이 패키지의 다른 메서드와 달리 삭제 성격이라 Account의 메서드가 아니다.
func LogOut(ctx context.Context, cfg AccountConfig) error {
	if err := cfg.check(); err != nil {
		return err
	}
	if cfg.Session == "" {
		return ErrNotLoggedIn
	}
	st, err := loadStorage(ctx, cfg)
	if err != nil {
		return err
	}
	client := newClient(cfg, st)
	return client.Run(ctx, func(ctx context.Context) error {
		_, err := client.API().AuthLogOut(ctx)
		return err
	})
}
