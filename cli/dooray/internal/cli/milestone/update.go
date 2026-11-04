// @author Seok Kyun. Choi.
// @since 2026-07-26
package milestone

import (
	"fmt"
	"github.com/spf13/cobra"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/cliutil"
	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
)

func newUpdateCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "update <milestone-id>", Short: "프로젝트 단계를 수정한다", Args: cobra.ExactArgs(1)}
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		cfg, client, projectID, err := clientFor(cmd)
		if err != nil {
			return err
		}
		name, _ := cmd.Flags().GetString("name")
		if name == "" {
			return fmt.Errorf("--name 플래그는 필수입니다")
		}
		status, _ := cmd.Flags().GetString("status")
		startedAt, _ := cmd.Flags().GetString("started-at")
		endedAt, _ := cmd.Flags().GetString("ended-at")
		if err := client.UpdateMilestone(projectID, args[0], dooray.UpdateMilestoneInput{Name: name, Status: status, StartedAt: startedAt, EndedAt: endedAt}); err != nil {
			return err
		}
		return cliutil.WriteResult(cmd.OutOrStdout(), cfg, mutationResult{ID: args[0]}, nil)
	}
	cmd.Flags().String("name", "", "단계 이름 (필수)")
	cmd.Flags().String("status", "", "open | closed")
	cmd.Flags().String("started-at", "", "시작일 (ISO 8601)")
	cmd.Flags().String("ended-at", "", "종료일 (ISO 8601)")
	return cmd
}
