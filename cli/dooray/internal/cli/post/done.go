// @author Seok Kyun. Choi.
// @since 2026-07-04
package post

import (
	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/config"
	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
)

// doneResult is the human/JSON/YAML view of a `post done`.
type doneResult struct {
	TaskNumber string `json:"taskNumber" yaml:"taskNumber"`
	Closed     bool   `json:"closed" yaml:"closed"`
}

// String renders doneResult for human-mode output.
func (r doneResult) String() string {
	return r.TaskNumber
}

func newDoneCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "done <number|id>",
		Short: "업무를 완료 처리한다",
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

			postID, taskNumber, err := dooray.ResolvePost(client, info.ID, project, id)
			if err != nil {
				return err
			}

			if err := client.SetPostDone(info.ID, postID); err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, doneResult{TaskNumber: taskNumber, Closed: true}, nil)
		},
	}

	return cmd
}
