// @author Seok Kyun. Choi.
// @since 2026-07-03
package project

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/config"
	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
)

// getResult is the human/JSON/YAML view of a single project's detail.
type getResult struct {
	ID          string `json:"id" yaml:"id"`
	Code        string `json:"code" yaml:"code"`
	Description string `json:"description,omitempty" yaml:"description,omitempty"`
	Scope       string `json:"scope" yaml:"scope"`
}

// String renders getResult for human-mode output.
func (r getResult) String() string {
	return fmt.Sprintf("Code:        %s\nID:          %s\nScope:       %s\nDescription: %s", r.Code, r.ID, r.Scope, r.Description)
}

func newGetCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <code|id>",
		Short: "프로젝트 상세 정보를 조회한다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}

			code := args[0]
			client := dooray.New(cfg.Dooray.Host, cfg.Dooray.Token)
			info, err := cliutil.ResolveProject(cmd.Flags(), cfg, client, code)
			if err != nil {
				return err
			}

			detail, err := client.GetProject(info.ID)
			if err != nil {
				return err
			}

			result := getResult{ID: detail.ID, Code: detail.Code, Description: detail.Description, Scope: detail.Scope}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, result, nil)
		},
	}

	return cmd
}
