// @author Seok Kyun. Choi.
// @since 2026-10-17
package config

import (
	"os"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/github/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/github/internal/config"
)

// NewCommand returns the `config` command with its `profile` subcommands.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "설정(연결 프로필)을 조회한다",
	}

	profile := &cobra.Command{
		Use:   "profile",
		Short: "연결 프로필을 조회한다",
	}
	profile.AddCommand(newProfileListCmd())
	cmd.AddCommand(profile)

	return cmd
}

// profileRow is one `config profile list` entry. The token is never
// included; Host is omitted for github.com profiles.
type profileRow struct {
	Name    string `json:"name" yaml:"name"`
	Host    string `json:"host,omitempty" yaml:"host,omitempty"`
	Default bool   `json:"default" yaml:"default"`
}

type profileTable []profileRow

func (t profileTable) Header() []string { return []string{"NAME", "HOST", "DEFAULT"} }

func (t profileTable) Rows() [][]string {
	rows := make([][]string, 0, len(t))
	for _, r := range t {
		host := r.Host
		if host == "" {
			host = "github.com"
		}
		mark := ""
		if r.Default {
			mark = "*"
		}
		rows = append(rows, []string{r.Name, host, mark})
	}
	return rows
}

func newProfileListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "설정 파일의 프로필 이름·호스트·기본 여부를 출력한다 (토큰은 출력하지 않는다)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			names, byName, active, err := config.Profiles(cmd.Flags())
			if err != nil {
				return err
			}

			rows := make(profileTable, 0, len(names))
			for _, n := range names {
				rows = append(rows, profileRow{Name: n, Host: byName[n].Host, Default: n == active})
			}

			// Output settings only; an unknown --profile must not fail a listing.
			out := &config.Config{}
			out.Output.Format = "human"
			if j, _ := cmd.Flags().GetBool("json"); j {
				out.Output.Format = "json"
			}
			if y, _ := cmd.Flags().GetBool("yaml"); y {
				out.Output.Format = "yaml"
			}
			if a, _ := cmd.Flags().GetBool("agent"); a || cliutil.ResolveAgentMode(os.Args[1:]) {
				out.Agent.Enabled = true
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), out, rows, nil)
		},
	}
}
