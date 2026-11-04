// @author Seok Kyun. Choi.
// @since 2026-10-09
package property

import (
	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/ga4/internal/cli/cliutil"
	"github.com/hive-ao/go-integrations-sdk/pkg/ga4"
)

// NewCommand returns the `property` command with its view subcommand.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "property",
		Short: "GA4 속성을 조회한다",
	}

	cmd.AddCommand(newViewCmd())

	return cmd
}

// viewResult is the human/JSON/YAML view of `property view`.
type viewResult struct {
	*ga4.Property
}

// Header implements output.Tabler.
func (r viewResult) Header() []string {
	return []string{"PROPERTY", "NAME", "TIMEZONE", "CURRENCY", "CREATED"}
}

// Rows implements output.Tabler.
func (r viewResult) Rows() [][]string {
	return [][]string{{r.Name, r.DisplayName, r.TimeZone, r.CurrencyCode, r.CreateTime}}
}

func newViewCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "view [property]",
		Short: "속성의 시간대·통화·생성일을 조회한다",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, client, err := cliutil.Connect(cmd.Context(), cmd.Flags())
			if err != nil {
				return err
			}

			override := ""
			if len(args) == 1 {
				override = args[0]
			}
			prop, err := cfg.ResolveProperty(override)
			if err != nil {
				return &cliutil.ArgError{Err: err}
			}

			ctx, cancel := cliutil.Timeout(cfg)
			defer cancel()

			p, err := client.GetProperty(ctx, prop)
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, viewResult{p}, nil)
		},
	}
}
