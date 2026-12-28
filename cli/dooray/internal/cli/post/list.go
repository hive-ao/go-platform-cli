// @author Seok Kyun. Choi.
// @since 2026-07-04
package post

import (
	"github.com/spf13/cobra"

	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/config"
)

// listItem is the human/JSON/YAML view of one post in `post list`.
type listItem struct {
	PostID     string `json:"postId" yaml:"postId"`
	URL        string `json:"url,omitempty" yaml:"url,omitempty"`
	Number     int    `json:"number" yaml:"number"`
	TaskNumber string `json:"taskNumber" yaml:"taskNumber"`
	Subject    string `json:"subject" yaml:"subject"`
	Workflow   string `json:"workflow,omitempty" yaml:"workflow,omitempty"`
	Closed     bool   `json:"closed" yaml:"closed"`
}

// listResult implements output.Tabler for human-mode table rendering.
type listResult []listItem

// Header implements output.Tabler.
func (l listResult) Header() []string {
	return []string{"TASK_NUMBER", "SUBJECT", "WORKFLOW", "CLOSED"}
}

// Rows implements output.Tabler.
func (l listResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		closed := "false"
		if r.Closed {
			closed = "true"
		}
		rows[i] = []string{r.TaskNumber, r.Subject, r.Workflow, closed}
	}
	return rows
}

func newListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "프로젝트의 업무 목록을 조회한다",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}

			project, err := cliutil.ProjectCode(cmd.Flags())
			if err != nil {
				return err
			}

			flags := cmd.Flags()
			page, _ := flags.GetInt("page")
			size, _ := flags.GetInt("size")
			tags, _ := flags.GetStringSlice("tag")
			workflowClasses, _ := flags.GetStringSlice("workflow-class")
			workflowIDs, _ := flags.GetStringSlice("workflow-id")
			subjects, _ := flags.GetStringSlice("subject")
			order, _ := flags.GetString("order")
			fromEmail, _ := flags.GetString("from-email")
			fromMembers, _ := flags.GetStringSlice("from-member")
			toMembers, _ := flags.GetStringSlice("assignee")
			ccMembers, _ := flags.GetStringSlice("cc")
			parentPostID, _ := flags.GetString("parent-id")
			milestoneIDs, _ := flags.GetStringSlice("milestone-id")
			createdAt, _ := flags.GetString("created-at")
			updatedAt, _ := flags.GetString("updated-at")
			dueAt, _ := flags.GetString("due-at")
			var toMemberSize *int
			if flags.Changed("assignee-count") {
				value, _ := flags.GetInt("assignee-count")
				toMemberSize = &value
			}

			client := dooray.New(cfg.Dooray.Host, cfg.Dooray.Token)
			info, err := cliutil.ResolveProject(cmd.Flags(), cfg, client, project)
			if err != nil {
				return err
			}

			posts, total, err := client.ListPosts(info.ID, dooray.ListPostsOptions{
				TagIDs:           tags,
				FromEmailAddress: fromEmail,
				FromMemberIDs:    fromMembers,
				ToMemberSize:     toMemberSize,
				ToMemberIDs:      toMembers,
				CCMemberIDs:      ccMembers,
				ParentPostID:     parentPostID,
				WorkflowClasses:  workflowClasses,
				WorkflowIDs:      workflowIDs,
				MilestoneIDs:     milestoneIDs,
				Subjects:         subjects,
				CreatedAt:        createdAt,
				UpdatedAt:        updatedAt,
				DueAt:            dueAt,
				Order:            order,
				Page:             page,
				Size:             size,
			})
			if err != nil {
				return err
			}

			web := ""
			if len(posts) > 0 {
				web = cliutil.WebBase(cmd.Flags(), cfg, client)
			}
			result := make(listResult, len(posts))
			for i, p := range posts {
				result[i] = listItem{PostID: p.ID, URL: cliutil.TaskURL(web, p.ID), Number: p.Number, TaskNumber: p.TaskNumber, Subject: p.Subject, Workflow: p.WorkflowName, Closed: p.Closed}
			}

			meta := &cliutil.Meta{Total: total, Page: page, PerPage: size}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, result, meta)
		},
	}

	cmd.Flags().Int("page", 0, "페이지 번호 (0-base)")
	cmd.Flags().Int("size", 20, "페이지 크기 (최대 100)")
	cmd.Flags().StringSlice("tag", nil, "태그 ID로 필터 (반복 지정 가능)")
	cmd.Flags().StringSlice("workflow-class", nil, "backlog | registered | working | closed")
	cmd.Flags().StringSlice("workflow-id", nil, "워크플로 ID로 필터 (반복 지정 가능)")
	cmd.Flags().StringSlice("subject", nil, "업무 제목으로 필터 (반복 지정 가능)")
	cmd.Flags().String("order", "", "정렬 기준: postDueAt | postUpdatedAt | createdAt (역순은 - 접두사)")
	cmd.Flags().String("from-email", "", "작성자 이메일로 필터")
	cmd.Flags().StringSlice("from-member", nil, "작성자 organizationMemberId로 필터")
	cmd.Flags().StringSlice("assignee", nil, "담당자 organizationMemberId로 필터")
	cmd.Flags().Int("assignee-count", 0, "담당자 수: 0은 담당자 없음, 1은 --assignee의 첫 멤버 단독 담당")
	cmd.Flags().StringSlice("cc", nil, "참조자 organizationMemberId로 필터")
	cmd.Flags().String("parent-id", "", "상위 업무 post ID로 하위 업무 조회")
	cmd.Flags().StringSlice("milestone-id", nil, "단계 ID로 필터")
	cmd.Flags().String("created-at", "", "생성 기간: today | thisweek | prev-Nd | next-Nd | ISO8601 범위")
	cmd.Flags().String("updated-at", "", "수정 기간")
	cmd.Flags().String("due-at", "", "만기 기간")

	return cmd
}
