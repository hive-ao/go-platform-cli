// @author Seok Kyun. Choi.
// @since 2026-07-12
package issue

import (
	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/github"

	"github.com/hive-ao/go-platform-cli/cli/github/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/github/internal/config"
)

func newUpdateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update <number>",
		Short: "이슈를 수정한다",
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
			number, err := parseNumber("이슈 번호", args[0])
			if err != nil {
				return err
			}

			flags := cmd.Flags()

			var labels *[]string
			if flags.Changed("label") {
				v, _ := flags.GetStringSlice("label")
				labels = &v
			}
			var assignees *[]string
			if flags.Changed("assignee") {
				v, _ := flags.GetStringSlice("assignee")
				assignees = &v
			}

			in := api.UpdateIssueInput{
				Title:     cliutil.OptionalString(flags, "title"),
				Body:      cliutil.OptionalString(flags, "body"),
				Assignees: assignees,
				Labels:    labels,
				Milestone: cliutil.OptionalInt(flags, "milestone"),
			}

			client, err := api.NewClientWithBaseURL(cfg.Default.Token, cfg.Default.Timeout, cfg.Default.Host)
			if err != nil {
				return err
			}

			updated, err := api.UpdateIssue(cmd.Context(), client, owner, name, number, in)
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newIssueResult(updated, owner+"/"+name, cfg.Output.DateFormat), nil)
		},
	}

	cmd.Flags().StringP("title", "t", "", "제목 변경")
	cmd.Flags().StringP("body", "b", "", "본문 변경")
	cmd.Flags().StringSliceP("assignee", "a", nil, "담당자 전체 교체 (username, 쉼표 구분, 복수 가능)")
	cmd.Flags().StringSliceP("label", "l", nil, "라벨 전체 교체 (쉼표 구분)")
	cmd.Flags().Int("milestone", 0, "마일스톤 번호 변경")

	return cmd
}
