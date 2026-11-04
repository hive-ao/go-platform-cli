// @author Seok Kyun. Choi.
// @since 2026-07-04
package messenger

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/config"
	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
)

// dmResult is the human/JSON/YAML view of a sent direct message.
type dmResult struct {
	LogID string `json:"logId" yaml:"logId"`
}

// String renders dmResult for human-mode output.
func (r dmResult) String() string {
	return r.LogID
}

func newDMCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "dm",
		Short: "메신저로 1:1 다이렉트 메시지를 전송한다",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}

			to, _ := cmd.Flags().GetString("to")
			if to == "" {
				return fmt.Errorf("--to 플래그는 필수입니다 (상대방의 organizationMemberId)")
			}
			text, _ := cmd.Flags().GetString("text")
			if text == "" {
				return fmt.Errorf("--text 플래그는 필수입니다")
			}

			client := dooray.New(cfg.Dooray.Host, cfg.Dooray.Token)
			logID, err := client.SendDirectMessage(to, text)
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, dmResult{LogID: logID}, nil)
		},
	}

	cmd.Flags().String("to", "", "받는 사람의 organizationMemberId (필수)")
	cmd.Flags().String("text", "", "전송할 메시지 (필수)")

	return cmd
}
