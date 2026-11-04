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

// sendResult is the human/JSON/YAML view of a sent message.
type sendResult struct {
	LogID string `json:"logId" yaml:"logId"`
}

// String renders sendResult for human-mode output.
func (r sendResult) String() string {
	return r.LogID
}

func newSendCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "send",
		Short: "메신저 채널에 메시지를 전송한다",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}

			channelID, _ := cmd.Flags().GetString("channel")
			if channelID == "" {
				return fmt.Errorf("--channel 플래그는 필수입니다")
			}
			text, _ := cmd.Flags().GetString("text")
			if text == "" {
				return fmt.Errorf("--text 플래그는 필수입니다")
			}

			client := dooray.New(cfg.Dooray.Host, cfg.Dooray.Token)
			logID, err := client.SendChannelMessage(channelID, text)
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, sendResult{LogID: logID}, nil)
		},
	}

	cmd.Flags().String("channel", "", "대상 채널 ID (필수)")
	cmd.Flags().String("text", "", "전송할 메시지 (필수)")

	return cmd
}
