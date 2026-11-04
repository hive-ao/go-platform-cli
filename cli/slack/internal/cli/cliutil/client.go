// @author Seok Kyun. Choi.
// @since 2026-08-23
package cliutil

import (
	"fmt"

	"github.com/spf13/pflag"

	api "github.com/hive-ao/go-integrations-sdk/pkg/slack"
	"github.com/hive-ao/go-platform-cli/cli/slack/internal/config"
)

// Connect loads the config from flags and builds the SDK client in one
// step — every command in this CLI needs exactly this pair.
func Connect(flags *pflag.FlagSet) (*config.Config, *api.Client, error) {
	cfg, err := config.Load(flags)
	if err != nil {
		return nil, nil, err
	}

	if cfg.Default.BotToken == "" {
		return nil, nil, fmt.Errorf("봇 토큰이 설정되어 있지 않습니다 — --bot-token 또는 'slack-cli config init'을 실행하세요")
	}

	return cfg, api.NewClient(cfg.Default.BotToken, cfg.Default.Timeout), nil
}
