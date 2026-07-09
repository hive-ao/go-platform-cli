// @author Seok Kyun. Choi.
// @since 2026-07-04
package channel

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/syaku/go-dooray-cli/internal/cli/cliutil"
	"github.com/syaku/go-dooray-cli/internal/config"
	"gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/dooray"
)

// memberItem is the human/JSON/YAML view of one channel participant.
type memberItem struct {
	OrganizationMemberID string `json:"organizationMemberId" yaml:"organizationMemberId"`
}

// memberListResult implements output.Tabler for human-mode table rendering.
type memberListResult []memberItem

// Header implements output.Tabler.
func (l memberListResult) Header() []string {
	return []string{"ORGANIZATION_MEMBER_ID"}
}

// Rows implements output.Tabler.
func (l memberListResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{r.OrganizationMemberID}
	}
	return rows
}

// newMembersCmd returns `messenger channel members`. Dooray has no
// dedicated per-channel-members endpoint, so this filters the full
// `GET /messenger/v1/channels` response (which the token owner's channels
// all appear in, each carrying its own participant list) down to the
// requested channel ID.
func newMembersCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "members <channel-id>",
		Short: "메신저 채널의 참여자 목록을 조회한다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			channelID := args[0]

			client := dooray.New(cfg.Dooray.Host, cfg.Dooray.Token)
			channels, err := client.ListMessengerChannels()
			if err != nil {
				return err
			}

			for _, c := range channels {
				if c.ID != channelID {
					continue
				}
				result := make(memberListResult, len(c.Participants))
				for i, p := range c.Participants {
					result[i] = memberItem{OrganizationMemberID: p}
				}
				return cliutil.WriteResult(cmd.OutOrStdout(), cfg, result, nil)
			}

			return fmt.Errorf("channel %q not found among accessible channels", channelID)
		},
	}

	return cmd
}
