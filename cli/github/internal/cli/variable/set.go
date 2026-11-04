// @author Seok Kyun. Choi.
// @since 2026-10-24
package variable

import (
	"github.com/google/go-github/v69/github"
	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/github"

	"github.com/hive-ao/go-platform-cli/cli/github/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/github/internal/config"
)

func newSetCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "set <name> --value <value>",
		Short: "저장소 변수를 설정한다 (없으면 생성, 있으면 수정)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			varName, err := validateName(args[0])
			if err != nil {
				return err
			}
			if !cmd.Flags().Changed("value") {
				return errValueRequired
			}
			value, _ := cmd.Flags().GetString("value")

			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			owner, name, err := cliutil.RepoRef(cmd.Flags())
			if err != nil {
				return err
			}
			client, err := api.NewClientWithBaseURL(cfg.Default.Token, cfg.Default.Timeout, cfg.Default.Host)
			if err != nil {
				return err
			}

			v := &github.ActionsVariable{Name: varName, Value: value}
			created := false
			_, err = client.Actions.UpdateRepoVariable(cmd.Context(), owner, name, v)
			if err != nil && isNotFound(err) {
				_, err = client.Actions.CreateRepoVariable(cmd.Context(), owner, name, v)
				created = true
			}
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, variableSetResult{Name: varName, Value: value, Created: created}, nil)
		},
	}

	cmd.Flags().String("value", "", "변수 값 (필수, 빈 문자열 허용)")

	return cmd
}
