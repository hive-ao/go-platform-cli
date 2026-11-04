// @author Seok Kyun. Choi.
// @since 2026-08-23
package alert

import (
	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/grafana"
	"github.com/hive-ao/go-platform-cli/cli/grafana/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/grafana/internal/config"
)

// newContactPointCmd returns the `contact-point` command with its list
// subcommand.
func newContactPointCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "contact-point",
		Short: "알림 컨택트 포인트를 조회한다",
	}

	cmd.AddCommand(newContactPointListCmd())

	return cmd
}

// contactPointItem is the human/JSON/YAML view of a single contact point.
// Settings comes from the SDK already masked (url/token/password-like keys
// redacted) — see pkg/grafana's ContactPoint.
type contactPointItem struct {
	UID      string         `json:"uid" yaml:"uid"`
	Name     string         `json:"name" yaml:"name"`
	Type     string         `json:"type" yaml:"type"`
	Settings map[string]any `json:"settings,omitempty" yaml:"settings,omitempty"`
}

// contactPointListResult is the human/JSON/YAML view of `alert
// contact-point list`. It implements output.Tabler for human-mode table
// rendering (Settings is only shown via --json/--yaml — its shape varies
// by Type).
type contactPointListResult []contactPointItem

func newContactPointListResult(points []api.ContactPoint) contactPointListResult {
	items := make(contactPointListResult, len(points))
	for i, p := range points {
		items[i] = contactPointItem{UID: p.UID, Name: p.Name, Type: p.Type, Settings: p.Settings}
	}
	return items
}

// Header implements output.Tabler.
func (l contactPointListResult) Header() []string {
	return []string{"UID", "NAME", "TYPE"}
}

// Rows implements output.Tabler.
func (l contactPointListResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, p := range l {
		rows[i] = []string{p.UID, p.Name, p.Type}
	}
	return rows
}

func newContactPointListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "컨택트 포인트 목록을 조회한다 (민감한 설정값은 마스킹됨)",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.LoadRequired(cmd.Flags())
			if err != nil {
				return err
			}

			client := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)

			points, err := client.ListContactPoints()
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newContactPointListResult(points), nil)
		},
	}
}
