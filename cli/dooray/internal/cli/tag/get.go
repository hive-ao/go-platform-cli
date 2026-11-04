// @author Seok Kyun. Choi.
// @since 2026-07-04
package tag

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/config"
	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
)

// getResult is the human/JSON/YAML view of a single tag's detail.
type getResult listItem

// String renders getResult for human-mode output.
func (r getResult) String() string {
	s := fmt.Sprintf("ID:    %s\nName:  %s\nColor: %s", r.ID, r.Name, r.Color)
	if r.GroupID != "" {
		s += fmt.Sprintf("\nGroup: %s (%s)", r.GroupName, r.GroupID)
	}
	return s
}

func newGetCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <tag-id>",
		Short: "태그 상세 정보를 조회한다",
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
			tagID := args[0]

			client := dooray.New(cfg.Dooray.Host, cfg.Dooray.Token)
			info, err := cliutil.ResolveProject(cmd.Flags(), cfg, client, project)
			if err != nil {
				return err
			}

			t, err := client.GetTag(info.ID, tagID)
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, getResult(newItem(*t)), nil)
		},
	}

	return cmd
}
