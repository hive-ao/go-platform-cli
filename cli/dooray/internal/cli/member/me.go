// @author Seok Kyun. Choi.
// @since 2026-07-04
package member

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/config"
	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
)

// meResult is the human/JSON/YAML view of `member me`.
type meResult struct {
	ID       string `json:"id" yaml:"id"`
	Name     string `json:"name" yaml:"name"`
	UserCode string `json:"userCode,omitempty" yaml:"userCode,omitempty"`
	Email    string `json:"email,omitempty" yaml:"email,omitempty"`
	Nickname string `json:"nickname,omitempty" yaml:"nickname,omitempty"`
}

// String renders meResult for human-mode output.
func (r meResult) String() string {
	return fmt.Sprintf("ID:       %s\nName:     %s\nUserCode: %s\nEmail:    %s", r.ID, r.Name, r.UserCode, r.Email)
}

func newMeCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "me",
		Short: "내 회원 정보를 조회한다",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}

			client := dooray.New(cfg.Dooray.Host, cfg.Dooray.Token)
			me, err := client.GetMe()
			if err != nil {
				return err
			}

			result := meResult{ID: me.ID, Name: me.Name, UserCode: me.UserCode, Email: me.ExternalEmailAddress, Nickname: me.Nickname}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, result, nil)
		},
	}

	return cmd
}
