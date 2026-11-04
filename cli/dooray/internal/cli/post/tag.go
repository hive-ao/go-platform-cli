// @author Seok Kyun. Choi.
// @since 2026-07-04
package post

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/config"
	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
)

// newTagCmd returns the `post tag` command, nested under `post` since it
// only ever acts on a specific post's tag assignments.
func newTagCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "tag",
		Short: "업무 태그를 관리한다",
	}

	cmd.AddCommand(newTagSetCmd())

	return cmd
}

// tagSetResult is the human/JSON/YAML view of a `post tag set`.
type tagSetResult struct {
	TaskNumber string   `json:"taskNumber" yaml:"taskNumber"`
	TagIDs     []string `json:"tagIds" yaml:"tagIds"`
}

// String renders tagSetResult for human-mode output.
func (r tagSetResult) String() string {
	return r.TaskNumber + ": " + strings.Join(r.TagIDs, ", ")
}

func newTagSetCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "set <number|id>",
		Short: "업무에 태그를 지정한다 (기존 태그는 모두 교체됨)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}

			project, err := cliutil.ProjectCode(cmd.Flags())
			if err != nil {
				return err
			}
			id := args[0]

			tagIDs, _ := cmd.Flags().GetStringSlice("tag")
			if len(tagIDs) == 0 {
				return fmt.Errorf("--tag 플래그를 최소 하나 지정해야 합니다")
			}

			client := dooray.New(cfg.Dooray.Host, cfg.Dooray.Token)
			info, err := cliutil.ResolveProject(cmd.Flags(), cfg, client, project)
			if err != nil {
				return err
			}

			postID, taskNumber, err := dooray.ResolvePost(client, info.ID, project, id)
			if err != nil {
				return err
			}

			if err := client.UpdatePostTags(info.ID, postID, tagIDs); err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, tagSetResult{TaskNumber: taskNumber, TagIDs: tagIDs}, nil)
		},
	}

	cmd.Flags().StringSlice("tag", nil, "태그 ID (필수, 반복 지정 가능) — Dooray API는 태그를 부분 추가/제거할 수 없어 지정한 목록으로 기존 태그를 전부 교체함")

	return cmd
}
