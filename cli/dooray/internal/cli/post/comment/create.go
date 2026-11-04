// @author Seok Kyun. Choi.
// @since 2026-07-04
package comment

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/config"
	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
)

// createResult is the human/JSON/YAML view of a created comment.
type createResult struct {
	ID string `json:"id" yaml:"id"`
}

// String renders createResult for human-mode output.
func (r createResult) String() string {
	return r.ID
}

func newCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create <number|id>",
		Short: "업무에 댓글을 등록한다",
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

			body, _ := cmd.Flags().GetString("body")
			if body == "" {
				return fmt.Errorf("--body 플래그는 필수입니다")
			}

			client := dooray.New(cfg.Dooray.Host, cfg.Dooray.Token)
			info, err := cliutil.ResolveProject(cmd.Flags(), cfg, client, project)
			if err != nil {
				return err
			}

			postID, _, err := dooray.ResolvePost(client, info.ID, project, args[0])
			if err != nil {
				return err
			}

			id, err := client.CreatePostComment(info.ID, postID, body)
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, createResult{ID: id}, nil)
		},
	}

	cmd.Flags().String("body", "", "댓글 내용 (필수, markdown)")

	return cmd
}
