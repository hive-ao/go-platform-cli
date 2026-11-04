// @author Seok Kyun. Choi.
// @since 2026-07-03
package project

import (
	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/config"
	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
)

// listItem is the human/JSON/YAML view of one project in `project list`.
type listItem struct {
	Code        string `json:"code" yaml:"code"`
	ID          string `json:"id" yaml:"id"`
	Description string `json:"description,omitempty" yaml:"description,omitempty"`
	Scope       string `json:"scope" yaml:"scope"`
	State       string `json:"state,omitempty" yaml:"state,omitempty"`
}

// listResult implements output.Tabler for human-mode table rendering.
type listResult []listItem

// Header implements output.Tabler.
func (l listResult) Header() []string {
	return []string{"CODE", "ID", "SCOPE", "STATE"}
}

// Rows implements output.Tabler.
func (l listResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{r.Code, r.ID, r.Scope, r.State}
	}
	return rows
}

func newListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "접근 가능한 프로젝트 목록을 조회한다",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}

			page, _ := cmd.Flags().GetInt("page")
			size, _ := cmd.Flags().GetInt("size")
			typ, _ := cmd.Flags().GetString("type")
			scope, _ := cmd.Flags().GetString("scope")
			state, _ := cmd.Flags().GetString("state")

			client := dooray.New(cfg.Dooray.Host, cfg.Dooray.Token)
			items, total, err := client.ListProjects(dooray.ListProjectsOptions{
				Type:  typ,
				Scope: scope,
				State: state,
				Page:  page,
				Size:  size,
			})
			if err != nil {
				return err
			}

			result := make(listResult, len(items))
			for i, it := range items {
				result[i] = listItem{Code: it.Code, ID: it.ID, Description: it.Description, Scope: it.Scope, State: it.State}
			}

			meta := &cliutil.Meta{Total: total, Page: page, PerPage: size}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, result, meta)
		},
	}

	cmd.Flags().Int("page", 0, "페이지 번호 (0-base)")
	cmd.Flags().Int("size", 20, "페이지 크기 (최대 100)")
	cmd.Flags().String("type", "", "private | public")
	cmd.Flags().String("scope", "", "private | public")
	cmd.Flags().String("state", "", "active | archived")

	return cmd
}
