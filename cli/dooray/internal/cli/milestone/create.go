// @author Seok Kyun. Choi.
// @since 2026-07-26
package milestone

import (
	"fmt"
	"github.com/spf13/cobra"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/cliutil"
	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
)

type mutationResult struct {
	ID string `json:"id" yaml:"id"`
}

func (value mutationResult) String() string { return value.ID }

func newCreateCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "create", Short: "프로젝트 단계를 생성한다", Args: cobra.NoArgs}
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		cfg, client, projectID, err := clientFor(cmd)
		if err != nil {
			return err
		}
		name, _ := cmd.Flags().GetString("name")
		if name == "" {
			return fmt.Errorf("--name 플래그는 필수입니다")
		}
		startedAt, _ := cmd.Flags().GetString("started-at")
		endedAt, _ := cmd.Flags().GetString("ended-at")
		id, err := client.CreateMilestone(projectID, dooray.CreateMilestoneInput{Name: name, StartedAt: startedAt, EndedAt: endedAt})
		if err != nil {
			return err
		}
		return cliutil.WriteResult(cmd.OutOrStdout(), cfg, mutationResult{ID: id}, nil)
	}
	cmd.Flags().String("name", "", "단계 이름 (필수)")
	cmd.Flags().String("started-at", "", "시작일 (ISO 8601)")
	cmd.Flags().String("ended-at", "", "종료일 (ISO 8601)")
	return cmd
}
