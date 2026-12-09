// @author Seok Kyun. Choi.
// @since 2026-07-03
package post

import (
	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/config"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/mdparse"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/registry"
	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
)

// createResult is the human/JSON/YAML view of a created post.
type createResult struct {
	PostID string `json:"postId" yaml:"postId"`
	URL    string `json:"url,omitempty" yaml:"url,omitempty"`
}

// String renders createResult for human-mode output.
func (r createResult) String() string {
	if r.URL != "" {
		return r.PostID + "\n" + r.URL
	}
	return r.PostID
}

func newCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create <md-file>",
		Short: "두레이 업무를 등록한다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}

			project, err := cliutil.ProjectCode(cmd.Flags())
			if err != nil {
				return err
			}

			mdFile := args[0]
			subjectFlag, _ := cmd.Flags().GetString("subject")
			subject, body, err := mdparse.ParseWithSubject(mdFile, subjectFlag)
			if err != nil {
				return err
			}

			client := dooray.New(cfg.Dooray.Host, cfg.Dooray.Token)
			info, err := cliutil.ResolveProject(cmd.Flags(), cfg, client, project)
			if err != nil {
				return err
			}

			assignees, _ := cmd.Flags().GetStringSlice("assignee")
			references, _ := cmd.Flags().GetStringSlice("cc")
			dueDate, _ := cmd.Flags().GetString("due-date")
			milestoneID, _ := cmd.Flags().GetString("milestone-id")
			tagIDs, _ := cmd.Flags().GetStringSlice("tag")
			priority, _ := cmd.Flags().GetString("priority")
			postID, err := client.CreatePostWithInput(info.ID, dooray.CreatePostInput{
				Subject: subject, Body: body,
				Users: dooray.PostUsersInput{
					To: memberInputs(assignees),
					CC: memberInputs(references),
				},
				DueDate: dueDate, MilestoneID: milestoneID, TagIDs: tagIDs, Priority: priority,
			})
			if err != nil {
				return err
			}

			regPath, err := cliutil.RegistryPath(cmd.Flags(), cfg)
			if err != nil {
				return err
			}
			reg, err := registry.Load(regPath)
			if err != nil {
				return err
			}
			reg.SetTask(project, mdFile, postID)
			if err := reg.Save(regPath); err != nil {
				return err
			}

			result := createResult{PostID: postID}
			if cfg.Dooray.Web != "" {
				result.URL = cfg.Dooray.Web + "/task/" + postID
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, result, nil)
		},
	}

	cmd.Flags().StringSlice("assignee", nil, "담당자 organizationMemberId (반복 지정 가능)")
	cmd.Flags().StringSlice("cc", nil, "참조자 organizationMemberId (반복 지정 가능)")
	cmd.Flags().String("due-date", "", "만기일 (ISO 8601)")
	cmd.Flags().String("milestone-id", "", "단계 ID")
	cmd.Flags().StringSlice("tag", nil, "태그 ID (반복 지정 가능)")
	cmd.Flags().String("priority", "none", "highest | high | normal | low | lowest | none")

	cmd.Flags().String("subject", "", subjectUsage)
	return cmd
}
