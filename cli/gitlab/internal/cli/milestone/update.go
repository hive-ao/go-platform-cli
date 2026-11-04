// @author Seok Kyun. Choi.
// @since 2026-07-26
package milestone

import (
	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
)

func newUpdateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update <id>",
		Short: "마일스톤을 수정한다 (--state close로 닫기, activate로 재오픈)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			project, err := cliutil.ProjectPath(cmd.Flags())
			if err != nil {
				return err
			}
			id, err := parseMilestoneID(args[0])
			if err != nil {
				return err
			}

			flags := cmd.Flags()
			in := api.UpdateMilestoneInput{
				Title:       cliutil.OptionalString(flags, "title"),
				Description: cliutil.OptionalString(flags, "description"),
				StartDate:   cliutil.OptionalString(flags, "start-date"),
				DueDate:     cliutil.OptionalString(flags, "due-date"),
				State:       cliutil.OptionalString(flags, "state"),
			}

			client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
			if err != nil {
				return err
			}

			updated, err := api.UpdateMilestone(client, project, id, in)
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newMilestoneResult(updated), nil)
		},
	}

	cmd.Flags().StringP("title", "t", "", "제목 변경")
	cmd.Flags().StringP("description", "d", "", "설명 변경")
	cmd.Flags().String("start-date", "", "시작일 변경 (YYYY-MM-DD)")
	cmd.Flags().String("due-date", "", "마감일 변경 (YYYY-MM-DD)")
	cmd.Flags().String("state", "", "close(닫기) 또는 activate(재오픈)")

	return cmd
}
