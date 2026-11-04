// @author Seok Kyun. Choi.
// @since 2026-10-09
package pages

import (
	"strings"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/cloudflare/internal/cli/cliutil"
	"github.com/hive-ao/go-integrations-sdk/pkg/cloudflare"
)

// NewCommand returns the `pages` command with list and deployments subcommands.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "pages", Short: "Cloudflare Pages 프로젝트·배포를 조회한다"}
	cmd.AddCommand(newListCmd(), newDeploymentsCmd())
	return cmd
}

func newListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "Pages 프로젝트 목록을 조회한다",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, client, err := cliutil.Connect(cmd.Flags())
			if err != nil {
				return err
			}
			ctx, cancel := cliutil.Timeout(cfg)
			defer cancel()

			ps, err := client.ListPagesProjects(ctx)
			if err != nil {
				return err
			}
			res := cliutil.List[cloudflare.PagesProject]{
				Key: "projects", Items: ps, Head: []string{"NAME", "DOMAINS", "BRANCH", "LATEST", "CREATED"},
				Row: func(p cloudflare.PagesProject) []string {
					return []string{p.Name, strings.Join(p.Domains, ","), p.ProductionBranch, p.LatestStatus, p.CreatedOn}
				},
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, res, res.Meta())
		},
	}
}

func newDeploymentsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "deployments <project>",
		Short: "Pages 프로젝트의 최근 배포 상태를 조회한다 (최신순)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, client, err := cliutil.Connect(cmd.Flags())
			if err != nil {
				return err
			}
			ctx, cancel := cliutil.Timeout(cfg)
			defer cancel()

			limit, _ := cmd.Flags().GetInt("limit")
			ds, err := client.ListPagesDeployments(ctx, args[0], limit)
			if err != nil {
				return err
			}
			res := cliutil.List[cloudflare.PagesDeployment]{
				Key: "deployments", Items: ds, Head: []string{"ID", "ENV", "STAGE", "STATUS", "BRANCH", "COMMIT", "CREATED"},
				Row: func(d cloudflare.PagesDeployment) []string {
					c := d.CommitHash
					if len(c) > 7 {
						c = c[:7]
					}
					return []string{d.ID, d.Environment, d.Stage, d.Status, d.Branch, c, d.CreatedOn}
				},
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, res, res.Meta())
		},
	}
	cmd.Flags().Int("limit", 10, "최대 건수 (최대 500)")
	return cmd
}
