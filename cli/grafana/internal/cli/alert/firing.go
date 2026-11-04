// @author Seok Kyun. Choi.
// @since 2026-08-23
package alert

import (
	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/grafana"
	"github.com/hive-ao/go-platform-cli/cli/grafana/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/grafana/internal/config"
)

// firingItem is the human/JSON/YAML view of a single firing alert.
type firingItem struct {
	Labels      map[string]string `json:"labels" yaml:"labels"`
	Annotations map[string]string `json:"annotations,omitempty" yaml:"annotations,omitempty"`
	State       string            `json:"state" yaml:"state"`
	StartsAt    string            `json:"starts_at" yaml:"starts_at"`
}

// firingResult is the human/JSON/YAML view of `alert firing`. It implements
// output.Tabler for human-mode table rendering.
type firingResult []firingItem

func newFiringResult(alerts []api.FiringAlert) firingResult {
	items := make(firingResult, len(alerts))
	for i, a := range alerts {
		items[i] = firingItem{Labels: a.Labels, Annotations: a.Annotations, State: a.Status.State, StartsAt: a.StartsAt}
	}
	return items
}

// Header implements output.Tabler.
func (l firingResult) Header() []string {
	return []string{"ALERTNAME", "STATE", "STARTS_AT"}
}

// Rows implements output.Tabler.
func (l firingResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, a := range l {
		rows[i] = []string{a.Labels["alertname"], a.State, a.StartsAt}
	}
	return rows
}

func newFiringCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "firing",
		Short: "현재 발화 중인 알림 목록을 조회한다",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.LoadRequired(cmd.Flags())
			if err != nil {
				return err
			}

			client := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)

			alerts, err := client.ListFiringAlerts()
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newFiringResult(alerts), nil)
		},
	}
}
