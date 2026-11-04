// @author Seok Kyun. Choi.
// @since 2026-10-08
package member

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/config"
	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
)

// searchItem is the human/JSON/YAML view of one member found by `member search`.
type searchItem struct {
	ID       string `json:"id" yaml:"id"`
	Name     string `json:"name" yaml:"name"`
	Email    string `json:"email,omitempty" yaml:"email,omitempty"`
	UserCode string `json:"userCode,omitempty" yaml:"userCode,omitempty"`
}

// searchResult implements output.Tabler for human-mode table rendering.
type searchResult []searchItem

// Header implements output.Tabler.
func (l searchResult) Header() []string {
	return []string{"ID", "NAME", "EMAIL", "USER_CODE"}
}

// Rows implements output.Tabler.
func (l searchResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{r.ID, r.Name, r.Email, r.UserCode}
	}
	return rows
}

// newSearchCmd returns `member search`. It uses the regular API token (no
// Admin API token) and requires at least one of --name, --email, --user-code.
func newSearchCmd() *cobra.Command {
	var name, userCode string
	var emails []string

	cmd := &cobra.Command{
		Use:   "search",
		Short: "이름·이메일·사용자 코드로 구성원을 검색한다 (일반 토큰)",
		Long: "이름·이메일·사용자 코드 중 하나 이상으로 구성원을 검색해 organizationMemberId를 찾는다.\n" +
			"동명이인이면 여러 명이 나온다. 이름 일치 방식은 서버가 정한다.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if name == "" && userCode == "" && len(emails) == 0 {
				return fmt.Errorf("--name, --email, --user-code 중 하나 이상이 필요하다")
			}
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}

			client := dooray.New(cfg.Dooray.Host, cfg.Dooray.Token)
			members, err := client.SearchMembers(dooray.SearchMembersOptions{
				Name:                   name,
				ExternalEmailAddresses: emails,
				UserCode:               userCode,
			})
			if err != nil {
				return err
			}

			result := make(searchResult, len(members))
			for i, m := range members {
				result[i] = searchItem{ID: m.OrganizationMemberID, Name: m.Name, Email: m.Email, UserCode: m.UserCode}
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, result, nil)
		},
	}

	cmd.Flags().StringVar(&name, "name", "", "이름")
	cmd.Flags().StringSliceVar(&emails, "email", nil, "외부 이메일 주소 (쉼표로 여러 개)")
	cmd.Flags().StringVar(&userCode, "user-code", "", "사용자 코드")

	return cmd
}
