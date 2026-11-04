// @author Seok Kyun. Choi.
// @since 2026-07-04
package organization

import (
	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/config"
)

// listItem is the human/JSON/YAML view of one organization in
// `organization list`.
type listItem struct {
	ID          string `json:"id" yaml:"id"`
	Name        string `json:"name" yaml:"name"`
	Code        string `json:"code" yaml:"code"`
	Description string `json:"description,omitempty" yaml:"description,omitempty"`
}

// listResult implements output.Tabler for human-mode table rendering.
type listResult []listItem

// Header implements output.Tabler.
func (l listResult) Header() []string {
	return []string{"ID", "NAME", "CODE"}
}

// Rows implements output.Tabler.
func (l listResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{r.ID, r.Name, r.Code}
	}
	return rows
}

func newListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "테넌트의 하위 조직 목록을 조회한다 (Admin API 토큰 필요)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}

			admin, err := cliutil.RequireAdminClient(cfg)
			if err != nil {
				return err
			}

			orgs, err := admin.ListOrganizations()
			if err != nil {
				return err
			}

			result := make(listResult, len(orgs))
			for i, o := range orgs {
				result[i] = listItem{ID: o.ID, Name: o.Name, Code: o.Code, Description: o.Description}
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, result, nil)
		},
	}

	return cmd
}
