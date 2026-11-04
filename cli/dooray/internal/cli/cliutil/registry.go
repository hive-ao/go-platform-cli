// @author Seok Kyun. Choi.
// @since 2026-07-03
package cliutil

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/spf13/pflag"

	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/config"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/registry"
)

var profileNameRe = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

// profilePath returns def for the "default" profile, and def with
// "-<profile>" before its extension (cache.json → cache-work.json) for any
// other, so profiles never share a lookup cache or registration ledger.
func profilePath(def, profile string) (string, error) {
	if profile == "" || profile == config.DefaultProfile {
		return def, nil
	}
	if !profileNameRe.MatchString(profile) {
		return "", fmt.Errorf("프로필 이름 %q은(는) 파일 경로에 쓸 수 없습니다 (영문·숫자·._- 만 허용)", profile)
	}
	ext := filepath.Ext(def)
	return strings.TrimSuffix(def, ext) + "-" + profile + ext, nil
}

// RegistryPath resolves the registry file path shared by post/wiki create
// and update commands. Priority: --registry flag > config.yaml
// dooray.registry > the profile's default path (registry.json for the
// "default" profile, registry-<profile>.json otherwise). An explicit flag or
// dooray.registry is used as is, without profile separation.
func RegistryPath(flags *pflag.FlagSet, cfg *config.Config) (string, error) {
	regFlag, _ := flags.GetString("registry")
	if regFlag != "" || cfg.Dooray.Registry != "" {
		return registry.ResolvePath(regFlag, cfg.Dooray.Registry)
	}
	def, err := registry.DefaultPath()
	if err != nil {
		return "", err
	}
	return profilePath(def, cfg.Active)
}
