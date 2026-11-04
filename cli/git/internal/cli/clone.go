// @author Seok Kyun. Choi.
// @since 2026-07-13
package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/git/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/git/internal/config"
	"github.com/hive-ao/go-platform-cli/cli/git/internal/runner"
)

func newCloneCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "clone",
		Short: "설정 파일에 정의된 프로젝트를 일괄 clone",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := runner.EnsureGitAvailable(); err != nil {
				return err
			}

			path, _ := cmd.Flags().GetString("config")
			if path == "" {
				var err error
				path, err = config.DefaultPath()
				if err != nil {
					return err
				}
			}

			groups, err := config.Load(path)
			if err != nil {
				return err
			}

			groupName, _ := cmd.Flags().GetString("group")
			if groupName != "" {
				groups, err = config.Filter(groups, groupName)
				if err != nil {
					return err
				}
			}

			agent, _ := cmd.Flags().GetBool("agent")
			if agent {
				results := runner.CloneAgent(groups)
				return cliutil.WriteAgentSuccess(os.Stdout, results, &cliutil.Meta{Total: len(results)})
			}

			if !runner.Clone(groups) {
				return fmt.Errorf("일부 프로젝트 clone에 실패했습니다")
			}
			return nil
		},
	}
}
