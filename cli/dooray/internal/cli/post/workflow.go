// @author Seok Kyun. Choi.
// @since 2026-07-04
package post

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/config"
	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
)

// workflowResult is the human/JSON/YAML view of a `post workflow`.
type workflowResult struct {
	TaskNumber string `json:"taskNumber" yaml:"taskNumber"`
	WorkflowID string `json:"workflowId" yaml:"workflowId"`
}

// String renders workflowResult for human-mode output.
func (r workflowResult) String() string {
	return r.TaskNumber + " -> " + r.WorkflowID
}

func newWorkflowCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "workflow <number|id>",
		Short: "업무의 워크플로(상태)를 변경한다",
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

			workflowID, _ := cmd.Flags().GetString("workflow-id")
			if workflowID == "" {
				return fmt.Errorf("--workflow-id 플래그는 필수입니다")
			}

			client := dooray.New(cfg.Dooray.Host, cfg.Dooray.Token)
			info, err := cliutil.ResolveProject(cmd.Flags(), cfg, client, project)
			if err != nil {
				return err
			}

			postID, taskNumber, err := dooray.ResolvePost(client, info.ID, project, id)
			if err != nil {
				return err
			}

			if err := client.SetPostWorkflow(info.ID, postID, workflowID); err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, workflowResult{TaskNumber: taskNumber, WorkflowID: workflowID}, nil)
		},
	}

	cmd.Flags().String("workflow-id", "", "변경할 워크플로 ID (필수, 프로젝트마다 다름)")

	return cmd
}
