// @author Seok Kyun. Choi.
// @since 2026-07-04
package cliutil

import (
	"fmt"

	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/config"
)

// defaultAdminHost is Dooray's private-cloud Admin API host, used when
// dooray.adminHost is not set in config.
const defaultAdminHost = "https://admin-api.dooray.com"

// RequireAdminClient builds a Dooray Admin API client from config, or
// returns a clear error before any network call if dooray.adminToken is
// not configured. member list/get and organization list need this —
// Dooray's regular API has no free-listing endpoint for either, only the
// separately-authenticated Admin API does.
func RequireAdminClient(cfg *config.Config) (*dooray.AdminClient, error) {
	if cfg.Dooray.AdminToken == "" {
		return nil, fmt.Errorf("Admin API 토큰이 설정되어 있지 않습니다 — config.yaml의 dooray.adminToken을 설정하세요 (Dooray에 이메일로 발급 요청 필요, Basic 요금제 이상)")
	}
	host := cfg.Dooray.AdminHost
	if host == "" {
		host = defaultAdminHost
	}
	return dooray.NewAdmin(host, cfg.Dooray.AdminToken), nil
}
