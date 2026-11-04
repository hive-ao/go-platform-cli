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

// createResult is the human/JSON/YAML view of a created tag.
type createResult struct {
	ID   string `json:"id" yaml:"id"`
	Name string `json:"name" yaml:"name"`
}

// String renders createResult for human-mode output.
func (r createResult) String() string {
	return r.ID
}

func newCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create",
		Short: "프로젝트 태그를 생성한다",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}

			project, err := cliutil.ProjectCode(cmd.Flags())
			if err != nil {
				return err
			}

			name, _ := cmd.Flags().GetString("name")
			if name == "" {
				return fmt.Errorf("--name 플래그는 필수입니다 (\"group:tag\" 형식이면 그룹 태그)")
			}
			color, _ := cmd.Flags().GetString("color")

			client := dooray.New(cfg.Dooray.Host, cfg.Dooray.Token)
			info, err := cliutil.ResolveProject(cmd.Flags(), cfg, client, project)
			if err != nil {
				return err
			}

			id, err := client.CreateTag(info.ID, name, color)
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, createResult{ID: id, Name: name}, nil)
		},
	}

	cmd.Flags().String("name", "", "태그 이름 (필수, \"group:tag\" 형식이면 그룹 태그)")
	cmd.Flags().String("color", "", "태그 색상 (hex, 예: ffffff)")

	return cmd
}
