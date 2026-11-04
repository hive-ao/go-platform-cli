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

// newGroupCmd returns the `tag group` command, nested under `tag` since it
// is tightly coupled to tags and this is where an agent would naturally
// look for it (`tag --help`).
func newGroupCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "group",
		Short: "태그 그룹을 관리한다",
	}

	cmd.AddCommand(newGroupUpdateCmd())

	return cmd
}

// groupUpdateResult is the human/JSON/YAML view of a tag-group update.
type groupUpdateResult struct {
	GroupID string `json:"groupId" yaml:"groupId"`
}

// String renders groupUpdateResult for human-mode output.
func (r groupUpdateResult) String() string {
	return r.GroupID
}

func newGroupUpdateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update <group-id>",
		Short: "태그 그룹의 mandatory/selectOne 속성을 수정한다",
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
			groupID := args[0]

			flags := cmd.Flags()
			var mandatory, selectOne *bool
			if flags.Changed("mandatory") {
				v, _ := flags.GetBool("mandatory")
				mandatory = &v
			}
			if flags.Changed("select-one") {
				v, _ := flags.GetBool("select-one")
				selectOne = &v
			}
			if mandatory == nil && selectOne == nil {
				return fmt.Errorf("--mandatory 또는 --select-one 중 최소 하나는 지정해야 합니다")
			}

			client := dooray.New(cfg.Dooray.Host, cfg.Dooray.Token)
			info, err := cliutil.ResolveProject(cmd.Flags(), cfg, client, project)
			if err != nil {
				return err
			}

			if err := client.UpdateTagGroup(info.ID, groupID, mandatory, selectOne); err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, groupUpdateResult{GroupID: groupID}, nil)
		},
	}

	cmd.Flags().Bool("mandatory", false, "태그 그룹을 필수 태그로 지정")
	cmd.Flags().Bool("select-one", false, "태그 그룹에서 하나만 선택 가능하도록 지정")

	return cmd
}
