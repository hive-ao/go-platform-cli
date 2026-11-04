// @author Seok Kyun. Choi.
// @since 2026-07-12
package issue

import (
	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/github"

	"github.com/hive-ao/go-platform-cli/cli/github/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/github/internal/config"
)

func newCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create",
		Short: "이슈를 생성한다",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			owner, name, err := cliutil.RepoRef(cmd.Flags())
			if err != nil {
				return err
			}

			flags := cmd.Flags()
			title, _ := flags.GetString("title")
			body, _ := flags.GetString("body")
			assignees, _ := flags.GetStringSlice("assignee")
			labels, _ := flags.GetStringSlice("label")
			milestone, _ := flags.GetInt("milestone")

			client, err := api.NewClientWithBaseURL(cfg.Default.Token, cfg.Default.Timeout, cfg.Default.Host)
			if err != nil {
				return err
			}

			created, err := api.CreateIssue(cmd.Context(), client, api.CreateIssueInput{
				Owner:     owner,
				Repo:      name,
				Title:     title,
				Body:      body,
				Assignees: assignees,
				Labels:    labels,
				Milestone: milestone,
			})
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newIssueResult(created, owner+"/"+name, cfg.Output.DateFormat), nil)
		},
	}

	cmd.Flags().StringP("title", "t", "", "이슈 제목 (필수)")
	cmd.Flags().StringP("body", "b", "", "이슈 본문")
	cmd.Flags().StringSliceP("assignee", "a", nil, "담당자 username (쉼표 구분, 복수 가능)")
	cmd.Flags().StringSliceP("label", "l", nil, "라벨 (쉼표 구분)")
	cmd.Flags().Int("milestone", 0, "마일스톤 번호")

	_ = cmd.MarkFlagRequired("title")

	return cmd
}
