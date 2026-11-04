// @author Seok Kyun. Choi.
// @since 2026-08-23
package cliutil

import (
	"fmt"

	"github.com/spf13/pflag"

	api "github.com/hive-ao/go-integrations-sdk/pkg/kafka"
	"github.com/hive-ao/go-platform-cli/cli/kafka/internal/config"
)

// Connect loads the config from flags and builds the SDK client in one
// step — every command in this CLI needs exactly this pair. Callers must
// client.Close() when done.
func Connect(flags *pflag.FlagSet) (*config.Config, *api.Client, error) {
	cfg, err := config.Load(flags)
	if err != nil {
		return nil, nil, err
	}

	if len(cfg.Default.BootstrapServers) == 0 {
		return nil, nil, fmt.Errorf("bootstrap 서버 주소가 설정되어 있지 않습니다 — --bootstrap-servers 또는 'kafka-cli config init'을 실행하세요")
	}

	client, err := api.NewClient(api.Config{
		BootstrapServers: cfg.Default.BootstrapServers,
		ClientID:         cfg.Default.ClientID,
		TimeoutSeconds:   cfg.Default.Timeout,
	})
	if err != nil {
		return nil, nil, err
	}

	return cfg, client, nil
}
