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

// createResult is the human/JSON/YAML view of a created project.
type createResult struct {
	ID   string `json:"id" yaml:"id"`
	Code string `json:"code" yaml:"code"`
}

// String renders createResult for human-mode output.
func (r createResult) String() string {
	return r.ID
}

func newCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create",
		Short: "프로젝트를 생성한다",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}

			code, _ := cmd.Flags().GetString("code")
			if code == "" {
				return fmt.Errorf("--code 플래그는 필수입니다")
			}
			description, _ := cmd.Flags().GetString("description")
			scope, _ := cmd.Flags().GetString("scope")
			categoryID, _ := cmd.Flags().GetString("category-id")

			client := dooray.New(cfg.Dooray.Host, cfg.Dooray.Token)
			id, err := client.CreateProject(dooray.CreateProjectInput{
				Code:              code,
				Description:       description,
				Scope:             scope,
				ProjectCategoryID: categoryID,
			})
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, createResult{ID: id, Code: code}, nil)
		},
	}

	cmd.Flags().String("code", "", "프로젝트 코드 (필수)")
	cmd.Flags().String("description", "", "프로젝트 설명")
	cmd.Flags().String("scope", "", "private | public")
	cmd.Flags().String("category-id", "", "프로젝트 카테고리 ID (선택)")

	return cmd
}
