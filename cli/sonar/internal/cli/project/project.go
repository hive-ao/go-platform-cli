// @author Seok Kyun. Choi.
// @since 2026-10-10
package project

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-integrations-sdk/pkg/sonarqube"
	"github.com/hive-ao/go-platform-cli/cli/sonar/internal/cli/cliutil"
)

// NewCommand returns the `project` command with its list subcommand.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "project", Short: "SonarQube 프로젝트를 조회한다"}
	cmd.AddCommand(newListCmd())
	return cmd
}

// listResult is the human/JSON/YAML view of `project list`.
type listResult struct {
	Projects []sonarqube.Project `json:"projects" yaml:"projects"`
}

// Header implements output.Tabler.
func (r listResult) Header() []string { return []string{"KEY", "NAME"} }

// Rows implements output.Tabler.
func (r listResult) Rows() [][]string {
	rows := make([][]string, 0, len(r.Projects))
	for _, p := range r.Projects {
		rows = append(rows, []string{p.Key, p.Name})
	}
	return rows
}

func newListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "프로젝트를 이름·키로 검색한다 (Cloud는 organization 범위)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			query, _ := cmd.Flags().GetString("query")
			limit, _ := cmd.Flags().GetInt("limit")
			return cliutil.Run(cmd, func(ctx context.Context, c *sonarqube.Client) (any, *cliutil.Meta, error) {
				projects, err := c.ListProjects(ctx, sonarqube.ProjectsOptions{Query: query, Limit: limit})
				if err != nil {
					return nil, nil, err
				}
				if projects == nil {
					projects = []sonarqube.Project{}
				}
				return listResult{Projects: projects}, &cliutil.Meta{Total: len(projects)}, nil
			})
		},
	}
	cmd.Flags().String("query", "", "이름 또는 키에 포함된 문자열")
	cmd.Flags().Int("limit", 50, "최대 개수 (기본 50, 최대 500)")
	return cmd
}
