// @author Seok Kyun. Choi.
// @since 2026-07-26
package milestone

import (
	"github.com/spf13/cobra"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/cliutil"
	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
)

func newListCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "list", Short: "프로젝트 단계 목록을 조회한다", Args: cobra.NoArgs}
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		cfg, client, projectID, err := clientFor(cmd)
		if err != nil {
			return err
		}
		status, _ := cmd.Flags().GetString("status")
		page, _ := cmd.Flags().GetInt("page")
		size, _ := cmd.Flags().GetInt("size")
		result, total, err := client.ListMilestones(projectID, dooray.ListMilestonesOptions{Status: status, Page: page, Size: size})
		if err != nil {
			return err
		}
		output := make(items, len(result))
		for i, value := range result {
			output[i] = toItem(value)
		}
		return cliutil.WriteResult(cmd.OutOrStdout(), cfg, output, &cliutil.Meta{Total: total, Page: page, PerPage: size})
	}
	cmd.Flags().String("status", "", "open | closed")
	cmd.Flags().Int("page", 0, "페이지 번호 (0-base)")
	cmd.Flags().Int("size", 20, "페이지 크기 (최대 100)")
	return cmd
}
