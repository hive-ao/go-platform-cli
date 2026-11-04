// @author Seok Kyun. Choi.
// @since 2026-10-20
package repo

import (
	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/github"

	"github.com/hive-ao/go-platform-cli/cli/github/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/github/internal/config"
)

// newArchiveCmd archives a repository (read-only). GitHub's API cannot
// unarchive; that must be done in the web UI (Settings > Danger Zone).
func newArchiveCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "archive <owner/repo>",
		Short: "저장소를 아카이브한다(읽기 전용, 해제는 웹에서만 가능)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cliutil.Guard(cmd, "GitHub API로는 아카이브를 풀 수 없다(웹에서만)"); err != nil {
				return err
			}
			owner, name, err := cliutil.ParseOwnerRepo(args[0])
			if err != nil {
				return err
			}

			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}

			client, err := api.NewClientWithBaseURL(cfg.Default.Token, cfg.Default.Timeout, cfg.Default.Host)
			if err != nil {
				return err
			}

			r, err := api.ArchiveRepo(cmd.Context(), client, owner, name)
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newRepoResult(r), nil)
		},
	}
}
