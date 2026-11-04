// @author Seok Kyun. Choi.
// @since 2026-10-09
package config

import (
	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/ga4/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/ga4/internal/config"
)

// NewCommand returns the `config` command with its init and profile
// subcommands.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "ga4-cli 설정을 관리한다",
	}

	cmd.AddCommand(newInitCmd())

	profile := &cobra.Command{
		Use:   "profile",
		Short: "연결 프로필을 조회한다",
	}
	profile.AddCommand(newProfileListCmd())
	cmd.AddCommand(profile)

	return cmd
}

// profileRow is one `config profile list` entry. The credentials file path
// and property are not included — only the name and whether it is the one
// selected.
type profileRow struct {
	Name    string `json:"name" yaml:"name"`
	Default bool   `json:"default" yaml:"default"`
}

type profileTable []profileRow

func (t profileTable) Header() []string { return []string{"NAME", "DEFAULT"} }

func (t profileTable) Rows() [][]string {
	rows := make([][]string, 0, len(t))
	for _, r := range t {
		mark := ""
		if r.Default {
			mark = "*"
		}
		rows = append(rows, []string{r.Name, mark})
	}
	return rows
}

func newProfileListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "설정 파일의 프로필 이름·기본 여부를 출력한다 (키 경로·속성은 출력하지 않는다)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			names, _, active, err := config.Profiles(cmd.Flags())
			if err != nil {
				return err
			}

			rows := make(profileTable, 0, len(names))
			for _, n := range names {
				rows = append(rows, profileRow{Name: n, Default: n == active})
			}

			// Output settings only; an unknown --profile must not fail a listing.
			out, err := config.LoadSettings(cmd.Flags())
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), out, rows, nil)
		},
	}
}
