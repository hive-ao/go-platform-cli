// @author Seok Kyun. Choi.
// @since 2026-07-04
package post

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/config"
)

// getResult is the human/JSON/YAML view of a single post's detail.
type getResult struct {
	PostID           string            `json:"postId" yaml:"postId"`
	URL              string            `json:"url,omitempty" yaml:"url,omitempty"`
	TaskNumber       string            `json:"taskNumber" yaml:"taskNumber"`
	Subject          string            `json:"subject" yaml:"subject"`
	Workflow         string            `json:"workflow,omitempty" yaml:"workflow,omitempty"`
	Closed           bool              `json:"closed" yaml:"closed"`
	DueDate          string            `json:"dueDate,omitempty" yaml:"dueDate,omitempty"`
	TagIDs           []string          `json:"tagIds,omitempty" yaml:"tagIds,omitempty"`
	Body             string            `json:"body,omitempty" yaml:"body,omitempty"`
	Priority         string            `json:"priority,omitempty" yaml:"priority,omitempty"`
	MilestoneID      string            `json:"milestoneId,omitempty" yaml:"milestoneId,omitempty"`
	Milestone        string            `json:"milestone,omitempty" yaml:"milestone,omitempty"`
	ParentPostID     string            `json:"parentPostId,omitempty" yaml:"parentPostId,omitempty"`
	ParentTaskNumber int               `json:"parentTaskNumber,omitempty" yaml:"parentTaskNumber,omitempty"`
	ParentSubject    string            `json:"parentSubject,omitempty" yaml:"parentSubject,omitempty"`
	Users            []dooray.TaskUser `json:"users,omitempty" yaml:"users,omitempty"`
}

// String renders getResult for human-mode output.
func (r getResult) String() string {
	s := fmt.Sprintf("Task:     %s\nSubject:  %s\nWorkflow: %s\nClosed:   %t", r.TaskNumber, r.Subject, r.Workflow, r.Closed)
	if r.DueDate != "" {
		s += "\nDue:      " + r.DueDate
	}
	if len(r.TagIDs) > 0 {
		s += "\nTags:     " + strings.Join(r.TagIDs, ", ")
	}
	if r.Body != "" {
		s += "\n\n" + r.Body
	}
	return s
}

func newGetCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <number|id>",
		Short: "업무 상세 정보를 조회한다",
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
			id := args[0]

			client := dooray.New(cfg.Dooray.Host, cfg.Dooray.Token)
			info, err := cliutil.ResolveProject(cmd.Flags(), cfg, client, project)
			if err != nil {
				return err
			}

			postID, _, err := dooray.ResolvePost(client, info.ID, project, id)
			if err != nil {
				return err
			}

			detail, err := client.GetPost(info.ID, postID)
			if err != nil {
				return err
			}

			result := getResult{
				PostID:     postID,
				URL:        cliutil.TaskURL(cliutil.WebBase(cmd.Flags(), cfg, client), postID),
				TaskNumber: detail.TaskNumber,
				Subject:    detail.Subject,
				Workflow:   detail.WorkflowName,
				Closed:     detail.Closed,
				DueDate:    detail.DueDate,
				TagIDs:     detail.TagIDs,
				Body:       detail.Body,
				Priority:   detail.Priority, MilestoneID: detail.MilestoneID, Milestone: detail.MilestoneName,
				ParentPostID: detail.ParentPostID, ParentTaskNumber: detail.ParentNumber,
				ParentSubject: detail.ParentSubject, Users: detail.Users,
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, result, nil)
		},
	}

	return cmd
}
