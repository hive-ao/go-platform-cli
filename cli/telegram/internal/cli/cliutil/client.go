// @author Seok Kyun. Choi.
// @since 2026-12-10
package cliutil

import (
	"context"
	"errors"
	"time"

	"github.com/spf13/pflag"

	"github.com/hive-ao/go-platform-cli/cli/telegram/internal/config"
	"github.com/hive-ao/go-platform-cli/pkg/telegram"
)

// ConnectBot은 설정을 읽고 봇 API 클라이언트를 만든다. 모든 `bot`·`api` 명령이 이 쌍을 쓴다.
// pollSec는 getUpdates 롱폴링 시간(초)이다 — HTTP 제한 시간에 더한다.
func ConnectBot(flags *pflag.FlagSet, pollSec int) (*config.Config, *telegram.Bot, error) {
	cfg, err := config.Load(flags)
	if err != nil {
		return nil, nil, err
	}
	if cfg.Default.BotToken == "" {
		return nil, nil, errors.New("봇 토큰이 설정되어 있지 않습니다 — --bot-token, TELEGRAM_CLI_BOT_TOKEN 또는 'telegram-cli config init --bot-token'을 쓰세요")
	}
	var opts []telegram.BotOption
	if cfg.Default.BaseURL != "" {
		opts = append(opts, telegram.WithBaseURL(cfg.Default.BaseURL))
	}
	return cfg, telegram.NewBot(cfg.Default.BotToken, cfg.Default.Timeout+pollSec, opts...), nil
}

// AccountConfig는 설정에서 계정 API 연결 설정을 만든다. api id·api hash가 없으면 오류다.
func AccountConfig(cfg *config.Config) (telegram.AccountConfig, error) {
	if cfg.Default.APIID == 0 || cfg.Default.APIHash == "" {
		return telegram.AccountConfig{}, errors.New("api id·api hash가 설정되어 있지 않습니다 — my.telegram.org에서 받아 'telegram-cli config init --api-id --api-hash'로 넣으세요")
	}
	return telegram.AccountConfig{APIID: cfg.Default.APIID, APIHash: cfg.Default.APIHash, Session: cfg.Default.Session}, nil
}

// RunAccount는 설정을 읽고 계정 세션에 연결해 f를 부른다. 연결·요청 전체에 설정의 timeout(초)에
// FLOOD_WAIT 대기 여유(DefaultMaxFloodWait의 두 배)를 더한 제한을 건다.
func RunAccount(ctx context.Context, flags *pflag.FlagSet, f func(ctx context.Context, cfg *config.Config, a *telegram.Account) error) error {
	cfg, err := config.Load(flags)
	if err != nil {
		return err
	}
	ac, err := AccountConfig(cfg)
	if err != nil {
		return err
	}
	if t := cfg.Default.Timeout; t > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Duration(t)*time.Second+2*telegram.DefaultMaxFloodWait)
		defer cancel()
	}
	return telegram.RunAccount(ctx, ac, func(ctx context.Context, a *telegram.Account) error {
		return f(ctx, cfg, a)
	})
}
