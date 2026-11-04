// @author Seok Kyun. Choi.
// @since 2026-10-24
package variable

import (
	"fmt"

	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/github"

	"github.com/hive-ao/go-platform-cli/cli/github/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/github/internal/config"
)

var errValueRequired = fmt.Errorf("--value는 필수입니다")

func newDeleteCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete <name>",
		Short: "저장소 변수를 삭제한다 (지운 값을 결과로 돌려준다)",
		Long: `저장소 변수를 삭제한다. 확인 프롬프트가 있다(--yes·--agent면 생략).
삭제 전에 값을 읽어 결과에 돌려주므로 'variable set <name> --value <값>'으로 되살릴 수 있다.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cliutil.Guard(cmd, "변수와 그 값이 사라진다"); err != nil {
				return err
			}
			varName, err := validateName(args[0])
			if err != nil {
				return err
			}
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			owner, name, err := cliutil.RepoRef(cmd.Flags())
			if err != nil {
				return err
			}

			yes, _ := cmd.Flags().GetBool("yes")
			if !yes && !cfg.Agent.Enabled {
				ok, err := cliutil.Confirm(cmd.InOrStdin(), cmd.OutOrStdout(), fmt.Sprintf("%s/%s의 변수 %s를 삭제하시겠습니까?", owner, name, varName))
				if err != nil {
					return err
				}
				if !ok {
					return nil
				}
			}

			client, err := api.NewClientWithBaseURL(cfg.Default.Token, cfg.Default.Timeout, cfg.Default.Host)
			if err != nil {
				return err
			}

			v, _, err := client.Actions.GetRepoVariable(cmd.Context(), owner, name, varName)
			if err != nil {
				return err
			}
			if _, err := client.Actions.DeleteRepoVariable(cmd.Context(), owner, name, varName); err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, variableDeleteResult{Name: varName, Value: v.Value, Deleted: true}, nil)
		},
	}

	cmd.Flags().Bool("yes", false, "확인 프롬프트 건너뜀")

	return cmd
}
