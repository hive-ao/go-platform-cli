// @author Seok Kyun. Choi.
// @since 2026-07-03
package cliutil

import (
	"github.com/spf13/pflag"

	"github.com/hive-ao/go-dooray-cli/internal/config"
	"github.com/hive-ao/go-dooray-cli/internal/registry"
)

// RegistryPath resolves the registry file path shared by post/wiki create
// and update commands. Priority: --registry flag > config.yaml
// dooray.registry > registry.DefaultPath().
func RegistryPath(flags *pflag.FlagSet, cfg *config.Config) (string, error) {
	regFlag, _ := flags.GetString("registry")
	return registry.ResolvePath(regFlag, cfg.Dooray.Registry)
}
