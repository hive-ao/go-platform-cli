// @author Seok Kyun. Choi.
// @since 2026-07-03
package post

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/config"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/mdparse"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/registry"
	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
)

// updateResult is the human/JSON/YAML view of an updated post.
type updateResult struct {
	TaskNumber string `json:"taskNumber" yaml:"taskNumber"`
	URL        string `json:"url,omitempty" yaml:"url,omitempty"`
}

// String renders updateResult for human-mode output.
func (r updateResult) String() string {
	if r.URL != "" {
		return r.TaskNumber + "\n" + r.URL
	}
	return r.TaskNumber
}

func newUpdateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update <md-file>",
		Short: "두레이 업무를 수정한다",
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
			id, _ := cmd.Flags().GetString("id")

			regPath, err := cliutil.RegistryPath(cmd.Flags(), cfg)
			if err != nil {
				return err
			}
			reg, err := registry.Load(regPath)
			if err != nil {
				return err
			}

			if id == "" {
				entry := reg.FindTask(project, mdFile)
				if entry == nil {
					return fmt.Errorf("--id 플래그가 없고 %s 에 등록 정보가 없습니다", regPath)
				}
				id = entry.PostID
			}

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
			projectID := info.ID

			postID, taskNumber, err := dooray.ResolvePost(client, projectID, project, id)
			if err != nil {
				return err
			}

			input := dooray.UpdatePostInput{Subject: subject, Body: body}
			flags := cmd.Flags()
			if flags.Changed("assignee") || flags.Changed("cc") {
				assignees, _ := flags.GetStringSlice("assignee")
				references, _ := flags.GetStringSlice("cc")
				input.Users = &dooray.PostUsersInput{To: memberInputs(assignees), CC: memberInputs(references)}
			}
			if flags.Changed("due-date") {
				value, _ := flags.GetString("due-date")
				input.DueDate = &value
			}
			if flags.Changed("milestone-id") {
				value, _ := flags.GetString("milestone-id")
				input.MilestoneID = &value
			}
			if flags.Changed("tag") {
				value, _ := flags.GetStringSlice("tag")
				input.TagIDs = &value
			}
			if flags.Changed("priority") {
				value, _ := flags.GetString("priority")
				input.Priority = &value
			}
			if err := client.UpdatePostWithInput(projectID, postID, input); err != nil {
				return err
			}

			result := updateResult{TaskNumber: taskNumber}
			if cfg.Dooray.Web != "" {
				result.URL = cfg.Dooray.Web + "/task/" + postID
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, result, nil)
		},
	}

	cmd.Flags().String("id", "", "업무 번호 또는 post ID (생략 시 레지스트리에서 자동 조회)")
	cmd.Flags().StringSlice("assignee", nil, "담당자 organizationMemberId (지정 시 전체 교체)")
	cmd.Flags().StringSlice("cc", nil, "참조자 organizationMemberId (지정 시 전체 교체)")
	cmd.Flags().String("due-date", "", "만기일 (ISO 8601, 빈 값으로 제거)")
	cmd.Flags().String("milestone-id", "", "단계 ID (빈 값으로 제거)")
	cmd.Flags().StringSlice("tag", nil, "태그 ID (지정 시 전체 교체)")
	cmd.Flags().String("priority", "", "highest | high | normal | low | lowest | none")

	cmd.Flags().String("subject", "", subjectUsage)
	return cmd
}
