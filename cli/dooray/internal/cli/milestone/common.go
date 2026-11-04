// @author Seok Kyun. Choi.
// @since 2026-07-26
package milestone

import (
	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/config"
	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
)

type item struct {
	ID        string `json:"id" yaml:"id"`
	Name      string `json:"name" yaml:"name"`
	Status    string `json:"status" yaml:"status"`
	StartedAt string `json:"startedAt,omitempty" yaml:"startedAt,omitempty"`
	EndedAt   string `json:"endedAt,omitempty" yaml:"endedAt,omitempty"`
}

type items []item

func (items) Header() []string { return []string{"ID", "NAME", "STATUS", "STARTED_AT", "ENDED_AT"} }
func (list items) Rows() [][]string {
	rows := make([][]string, len(list))
	for i, value := range list {
		rows[i] = []string{value.ID, value.Name, value.Status, value.StartedAt, value.EndedAt}
	}
	return rows
}

func toItem(value dooray.Milestone) item {
	return item{ID: value.ID, Name: value.Name, Status: value.Status, StartedAt: value.StartedAt, EndedAt: value.EndedAt}
}

func clientFor(cmd *cobra.Command) (*config.Config, *dooray.Client, string, error) {
	cfg, err := config.Load(cmd.Flags())
	if err != nil {
		return nil, nil, "", err
	}
	project, err := cliutil.ProjectCode(cmd.Flags())
	if err != nil {
		return nil, nil, "", err
	}
	client := dooray.New(cfg.Dooray.Host, cfg.Dooray.Token)
	info, err := cliutil.ResolveProject(cmd.Flags(), cfg, client, project)
	if err != nil {
		return nil, nil, "", err
	}
	return cfg, client, info.ID, nil
}
