// @author Seok Kyun. Choi.
// @since 2026-07-04
package channel

import (
	"strconv"
	"time"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/config"
	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
)

// listItem is the human/JSON/YAML view of one channel in `messenger
// channel list`.
type listItem struct {
	ID               string `json:"id" yaml:"id"`
	Title            string `json:"title,omitempty" yaml:"title,omitempty"`
	Type             string `json:"type" yaml:"type"`
	ParticipantCount int    `json:"participantCount" yaml:"participantCount"`
	Peer             string `json:"peer,omitempty" yaml:"peer,omitempty"`
}

// listResult implements output.Tabler for human-mode table rendering.
type listResult []listItem

// Header implements output.Tabler.
func (l listResult) Header() []string {
	return []string{"ID", "TITLE", "TYPE", "PARTICIPANTS", "PEER"}
}

// Rows implements output.Tabler.
func (l listResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{r.ID, r.Title, r.Type, strconv.Itoa(r.ParticipantCount), r.Peer}
	}
	return rows
}

func newListCmd() *cobra.Command {
	var withNames bool

	cmd := &cobra.Command{
		Use:   "list",
		Short: "내가 속한 메신저 채널 목록을 조회한다",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}

			client := dooray.New(cfg.Dooray.Host, cfg.Dooray.Token)
			channels, err := client.ListMessengerChannels()
			if err != nil {
				return err
			}

			result := make(listResult, len(channels))
			for i, c := range channels {
				result[i] = listItem{ID: c.ID, Title: c.Title, Type: c.Type, ParticipantCount: len(c.Participants)}
			}

			if withNames {
				me, err := client.GetMe()
				if err != nil {
					return err
				}
				cache := map[string]string{}
				for i, c := range channels {
					if c.Type != "direct" {
						continue
					}
					result[i].Peer = directPeerName(client, cache, me.ID, c.Participants)
				}
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, result, nil)
		},
	}

	cmd.Flags().BoolVar(&withNames, "with-names", false, "direct 채널에 상대 이름을 붙인다 (채널 수만큼 조회가 늘어난다)")

	return cmd
}

// directPeerName returns the name of the participant other than selfID,
// resolving through cache. It returns "" when the lookup fails.
func directPeerName(client *dooray.Client, cache map[string]string, selfID string, participants []string) string {
	for _, p := range participants {
		if p == selfID {
			continue
		}
		if name, ok := cache[p]; ok {
			return name
		}
		time.Sleep(150 * time.Millisecond) // Dooray API 429 방지
		m, err := client.GetMember(p)
		if err != nil {
			return ""
		}
		cache[p] = m.Name
		return m.Name
	}
	return ""
}
