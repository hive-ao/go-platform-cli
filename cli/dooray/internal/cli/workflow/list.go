// @author Seok Kyun. Choi.
// @since 2026-07-16
package workflow

import (
	"strconv"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/config"
	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
)

// listItem is the human/JSON/YAML view of one workflow in `workflow list`.
type listItem struct {
	ID    string `json:"id" yaml:"id"`
	Name  string `json:"name" yaml:"name"`
	Class string `json:"class" yaml:"class"`
	Order int    `json:"order" yaml:"order"`
}

// listResult implements output.Tabler for human-mode table rendering. The
// ID column is surfaced deliberately: it is the only discovery path for the
// workflow ID that `post workflow --workflow-id` needs.
type listResult []listItem

// Header implements output.Tabler.
func (l listResult) Header() []string {
	return []string{"ID", "NAME", "CLASS", "ORDER"}
}

// Rows implements output.Tabler.
func (l listResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{r.ID, r.Name, r.Class, strconv.Itoa(r.Order)}
	}
	return rows
}

func newListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "프로젝트 워크플로 목록을 조회한다",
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

			client := dooray.New(cfg.Dooray.Host, cfg.Dooray.Token)
			info, err := cliutil.ResolveProject(cmd.Flags(), cfg, client, project)
			if err != nil {
				return err
			}

			workflows, err := client.ListWorkflows(info.ID)
			if err != nil {
				return err
			}

			result := make(listResult, len(workflows))
			for i, w := range workflows {
				result[i] = listItem{ID: w.ID, Name: w.Name, Class: w.Class, Order: w.Order}
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, result, nil)
		},
	}

	return cmd
}
