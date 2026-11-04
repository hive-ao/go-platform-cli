// @author Seok Kyun. Choi.
// @since 2026-09-08
package drive

import (
	"github.com/spf13/cobra"

	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/config"
)

// listItem is the human/JSON/YAML view of one drive in `drive list`.
type listItem struct {
	ID        string `json:"id" yaml:"id"`
	ProjectID string `json:"projectId,omitempty" yaml:"projectId,omitempty"`
	Name      string `json:"name,omitempty" yaml:"name,omitempty"`
	Type      string `json:"type" yaml:"type"`
}

// listResult implements output.Tabler for human-mode table rendering.
type listResult []listItem

// Header implements output.Tabler.
func (l listResult) Header() []string {
	return []string{"ID", "PROJECT_ID", "NAME", "TYPE"}
}

// Rows implements output.Tabler.
func (l listResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{r.ID, r.ProjectID, r.Name, r.Type}
	}
	return rows
}

func newListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "드라이브 목록을 조회한다 (--project 불필요, --type/--scope/--state로 필터)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}

			typ, _ := cmd.Flags().GetString("type")
			scope, _ := cmd.Flags().GetString("scope")
			state, _ := cmd.Flags().GetString("state")

			client := dooray.New(cfg.Dooray.Host, cfg.Dooray.Token)
			drives, total, err := client.ListDrives(dooray.ListDrivesOptions{Type: typ, Scope: scope, State: state})
			if err != nil {
				return err
			}

			result := make(listResult, len(drives))
			for i, d := range drives {
				result[i] = listItem{ID: d.ID, ProjectID: d.ProjectID, Name: d.Name, Type: d.Type}
			}

			meta := &cliutil.Meta{Total: total}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, result, meta)
		},
	}

	cmd.Flags().String("type", "", "드라이브 종류 (private | project, 기본 private)")
	cmd.Flags().String("scope", "", "type=project일 때 프로젝트 공개 범위 (private | public)")
	cmd.Flags().String("state", "", "프로젝트 상태 (active | archived | deleted)")

	return cmd
}
