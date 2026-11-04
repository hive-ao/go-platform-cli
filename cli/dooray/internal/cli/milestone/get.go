// @author Seok Kyun. Choi.
// @since 2026-07-26
package milestone

import (
	"fmt"
	"github.com/spf13/cobra"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/cliutil"
)

func newGetCmd() *cobra.Command {
	return &cobra.Command{Use: "get <milestone-id>", Short: "프로젝트 단계 상세를 조회한다", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		cfg, client, projectID, err := clientFor(cmd)
		if err != nil {
			return err
		}
		value, err := client.GetMilestone(projectID, args[0])
		if err != nil {
			return err
		}
		result := toItem(*value)
		return cliutil.WriteResult(cmd.OutOrStdout(), cfg, result, nil)
	}}
}

func (value item) String() string {
	return fmt.Sprintf("ID: %s\nName: %s\nStatus: %s\nStarted: %s\nEnded: %s", value.ID, value.Name, value.Status, value.StartedAt, value.EndedAt)
}
