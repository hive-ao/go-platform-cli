// @author Seok Kyun. Choi.
// @since 2026-07-04
package post

import (
	"github.com/spf13/cobra"

	"github.com/syaku/go-dooray-cli/internal/cli/cliutil"
	"github.com/syaku/go-dooray-cli/internal/config"
	"gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/dooray"
)

// listItem is the human/JSON/YAML view of one post in `post list`.
type listItem struct {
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

			client := dooray.New(cfg.Dooray.Host, cfg.Dooray.Token)
			info, err := cliutil.ResolveProject(cmd.Flags(), cfg, client, project)
			if err != nil {
				return err
			}

			posts, total, err := client.ListPosts(info.ID, dooray.ListPostsOptions{
				TagIDs:          tags,
				WorkflowClasses: workflowClasses,
				WorkflowIDs:     workflowIDs,
				Subjects:        subjects,
				Order:           order,
				Page:            page,
				Size:            size,
			})
			if err != nil {
				return err
			}

			result := make(listResult, len(posts))
			for i, p := range posts {
				result[i] = listItem{Number: p.Number, TaskNumber: p.TaskNumber, Subject: p.Subject, Workflow: p.WorkflowName, Closed: p.Closed}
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

	return cmd
}
