// @author Seok Kyun. Choi.
// @since 2026-10-09
package account

import (
	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/ga4/internal/cli/cliutil"
	"github.com/hive-ao/go-integrations-sdk/pkg/ga4"
)

// NewCommand returns the `account` command with its summaries subcommand.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "account",
		Short: "GA4 계정을 조회한다",
	}

	cmd.AddCommand(newSummariesCmd())

	return cmd
}

// summariesResult is the human/JSON/YAML view of `account summaries`.
// It implements output.Tabler with one row per property.
type summariesResult struct {
	Accounts []ga4.AccountSummary `json:"accounts" yaml:"accounts"`
}

// Header implements output.Tabler.
func (r summariesResult) Header() []string {
	return []string{"ACCOUNT", "ACCOUNT_NAME", "PROPERTY", "PROPERTY_NAME"}
}

// Rows implements output.Tabler.
func (r summariesResult) Rows() [][]string {
	var rows [][]string
	for _, a := range r.Accounts {
		if len(a.Properties) == 0 {
			rows = append(rows, []string{a.Account, a.DisplayName, "", ""})
		}
		for _, p := range a.Properties {
			rows = append(rows, []string{a.Account, a.DisplayName, p.Property, p.DisplayName})
		}
	}
	return rows
}

func newSummariesCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "summaries",
		Short: "접근 가능한 계정과 속성 ID·이름을 조회한다",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, client, err := cliutil.Connect(cmd.Context(), cmd.Flags())
			if err != nil {
				return err
			}
			ctx, cancel := cliutil.Timeout(cfg)
			defer cancel()

			accounts, err := client.AccountSummaries(ctx)
			if err != nil {
				return err
			}
			if accounts == nil {
				accounts = []ga4.AccountSummary{}
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, summariesResult{Accounts: accounts},
				&cliutil.Meta{Total: len(accounts)})
		},
	}
}
