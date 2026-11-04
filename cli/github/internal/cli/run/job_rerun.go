// @author Seok Kyun. Choi.
// @since 2026-07-22
package run

import (
	"fmt"

	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/github"

	"github.com/hive-ao/go-platform-cli/cli/github/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/github/internal/config"
)

func newJobRerunCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "rerun <job-id>",
		Short: "job을 재시도한다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			owner, name, err := cliutil.RepoRef(cmd.Flags())
			if err != nil {
				return err
			}
			jobID, err := parseID("job ID", args[0])
			if err != nil {
				return err
			}

			client, err := api.NewClientWithBaseURL(cfg.Default.Token, cfg.Default.Timeout, cfg.Default.Host)
			if err != nil {
				return err
			}

			if err := api.RerunWorkflowJob(cmd.Context(), client, owner, name, jobID); err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, fmt.Sprintf("job %d를 재시도했습니다.", jobID), nil)
		},
	}
}
