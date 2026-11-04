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

// getResult is the human/JSON/YAML view of a single comment's detail.
type getResult listItem

// String renders getResult for human-mode output.
func (r getResult) String() string {
	return fmt.Sprintf("ID:      %s\nCreator: %s\nCreated: %s\n\n%s", r.ID, r.Creator, r.CreatedAt, r.Content)
}

func newGetCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <number|id> <log-id>",
		Short: "업무 댓글 상세 정보를 조회한다",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}

			project, err := cliutil.ProjectCode(cmd.Flags())
			if err != nil {
				return err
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

			c, err := client.GetPostComment(info.ID, postID, args[1])
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, getResult(newItem(*c)), nil)
		},
	}

	return cmd
}
