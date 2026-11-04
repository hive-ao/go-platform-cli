// @author Seok Kyun. Choi.
// @since 2026-10-17
package config

import (
	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/aws/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/aws/internal/config"
)

// NewCommand returns the `config` command with its init and profile subcommands.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "config", Short: "aws-ro-cli 설정(프로필)을 관리한다"}
	cmd.AddCommand(newInitCmd())

	profile := &cobra.Command{Use: "profile", Short: "설정 파일의 프로필을 조회한다"}
	profile.AddCommand(newProfileListCmd())
	cmd.AddCommand(profile)
	return cmd
}

// profileRow is one `config profile list` entry. Keys are never included.
type profileRow struct {
	Name    string `json:"name" yaml:"name"`
	Region  string `json:"region" yaml:"region"`
	Default bool   `json:"default" yaml:"default"`
}

type profileTable []profileRow

// Header implements output.Tabler.
func (t profileTable) Header() []string { return []string{"NAME", "REGION", "DEFAULT"} }

// Rows implements output.Tabler.
func (t profileTable) Rows() [][]string {
	rows := make([][]string, 0, len(t))
	for _, r := range t {
		mark := ""
		if r.Default {
			mark = "*"
		}
		rows = append(rows, []string{r.Name, r.Region, mark})
	}
	return rows
}

func newProfileListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "프로필 이름·리전·기본 여부를 출력한다 (키는 출력하지 않는다)",
		Long: `설정 파일의 프로필을 이름순으로 출력한다. DEFAULT는 default.profile(없으면 "default")로
정해진 기본 프로필이다. --profile·AWS_RO_CLI_PROFILE은 이 표시에 영향을 주지 않는다.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			path, err := config.ResolvePath(cmd.Flags())
			if err != nil {
				return err
			}
			cfg, err := config.Load(path)
			if err != nil {
				return err
			}
			def := cfg.DefaultName()
			rows := make(profileTable, 0, len(cfg.Profiles))
			for _, n := range cfg.Names() {
				region := ""
				if p := cfg.Profiles[n]; p != nil {
					region = p.Region
				}
				rows = append(rows, profileRow{Name: n, Region: region, Default: n == def})
			}
			return cliutil.WriteResult(cmd, rows, &cliutil.Meta{Total: len(rows)})
		},
	}
}
