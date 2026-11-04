// @author Seok Kyun. Choi.
// @since 2026-07-03
package cache

import (
	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cache"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/config"
)

// clearResult is the human/JSON/YAML view of a cache clear.
type clearResult struct {
	Cleared bool   `json:"cleared" yaml:"cleared"`
	Path    string `json:"path" yaml:"path"`
}

// String renders clearResult for human-mode output.
func (r clearResult) String() string {
	return "캐시를 초기화했습니다: " + r.Path
}

func newClearCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "clear",
		Short: "캐시 파일을 초기화한다",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}

			path, err := cliutil.CachePath(cfg)
			if err != nil {
				return err
			}

			if err := cache.New().Save(path); err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, clearResult{Cleared: true, Path: path}, nil)
		},
	}

	return cmd
}
