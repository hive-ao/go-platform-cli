// @author Seok Kyun. Choi.
// @since 2026-07-19
package datasource

import (
	"fmt"

	"github.com/spf13/cobra"
	"gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/grafana"
)

// NewCommand returns the `datasource` command with its list/view subcommands.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "datasource",
		Short: "Grafana 데이터소스를 조회한다",
	}

	cmd.AddCommand(newListCmd(), newViewCmd())

	return cmd
}

// datasourceResult is the human/JSON/YAML view of a single datasource.
// Credentials are never included — the Grafana API itself omits them from
// the response this is built from (see pkg/grafana.Datasource).
type datasourceResult struct {
	UID       string `json:"uid" yaml:"uid"`
	Name      string `json:"name" yaml:"name"`
	Type      string `json:"type" yaml:"type"`
	URL       string `json:"url" yaml:"url"`
	IsDefault bool   `json:"is_default" yaml:"is_default"`
	ReadOnly  bool   `json:"read_only" yaml:"read_only"`
}

// String renders datasourceResult for human-mode output (used via fmt's %v).
func (r datasourceResult) String() string {
	return fmt.Sprintf(
		"UID:       %s\nName:      %s\nType:      %s\nURL:       %s\nDefault:   %t\nRead Only: %t",
		r.UID, r.Name, r.Type, r.URL, r.IsDefault, r.ReadOnly,
	)
}

func newDatasourceResult(d *grafana.Datasource) datasourceResult {
	return datasourceResult{
		UID:       d.UID,
		Name:      d.Name,
		Type:      d.Type,
		URL:       d.URL,
		IsDefault: d.IsDefault,
		ReadOnly:  d.ReadOnly,
	}
}

// datasourceListResult is the human/JSON/YAML view of a datasource list; it
// implements output.Tabler for human-mode table rendering.
type datasourceListResult []datasourceResult

func newDatasourceListResult(datasources []grafana.Datasource) datasourceListResult {
	results := make(datasourceListResult, len(datasources))
	for i, d := range datasources {
		results[i] = newDatasourceResult(&d)
	}
	return results
}

// Header implements output.Tabler.
func (l datasourceListResult) Header() []string {
	return []string{"UID", "NAME", "TYPE", "DEFAULT"}
}

// Rows implements output.Tabler.
func (l datasourceListResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		def := ""
		if r.IsDefault {
			def = "✓"
		}
		rows[i] = []string{r.UID, r.Name, r.Type, def}
	}
	return rows
}
