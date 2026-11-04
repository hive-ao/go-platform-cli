// @author Seok Kyun. Choi.
// @since 2026-10-09
package zone

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/cloudflare/internal/cli/cliutil"
	"github.com/hive-ao/go-integrations-sdk/pkg/cloudflare"
)

// NewCommand returns the `zone` command with list and view subcommands.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "zone", Short: "Cloudflare 존을 조회한다"}
	cmd.AddCommand(newListCmd(), newViewCmd())
	return cmd
}

func newListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "존 목록을 조회한다 (기본 50건, 최대 500)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, client, err := cliutil.Connect(cmd.Flags())
			if err != nil {
				return err
			}
			ctx, cancel := cliutil.Timeout(cfg)
			defer cancel()

			name, _ := cmd.Flags().GetString("name")
			limit, _ := cmd.Flags().GetInt("limit")
			zones, err := client.ListZones(ctx, cloudflare.ZonesOptions{Name: name, Limit: limit})
			if err != nil {
				return err
			}
			res := cliutil.List[cloudflare.Zone]{
				Key: "zones", Items: zones,
				Head: []string{"ID", "NAME", "STATUS", "PLAN", "MODIFIED"},
				Row: func(z cloudflare.Zone) []string {
					return []string{z.ID, z.Name, z.Status, z.Plan, z.ModifiedOn}
				},
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, res, res.Meta())
		},
	}
	cmd.Flags().String("name", "", "도메인 이름으로 정확히 일치하는 존만")
	cmd.Flags().Int("limit", 50, "최대 건수 (최대 500)")
	return cmd
}

// view renders as key/value rows in human format.
type view struct{ cloudflare.Zone }

func (v view) Header() []string { return []string{"FIELD", "VALUE"} }

func (v view) Rows() [][]string {
	return [][]string{
		{"id", v.ID}, {"name", v.Name}, {"status", v.Status}, {"paused", strconv.FormatBool(v.Paused)},
		{"type", v.Type}, {"plan", v.Plan}, {"name_servers", strings.Join(v.NameServers, ", ")},
		{"modified_on", v.ModifiedOn},
	}
}

func newViewCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "view <zone>",
		Short: "존의 상태·네임서버·플랜을 조회한다 (존 ID 또는 도메인 이름)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, client, err := cliutil.Connect(cmd.Flags())
			if err != nil {
				return err
			}
			ctx, cancel := cliutil.Timeout(cfg)
			defer cancel()

			z, err := client.GetZone(ctx, args[0])
			if err != nil {
				return fmt.Errorf("zone view: %w", err)
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, view{*z}, nil)
		},
	}
}
