// @author Seok Kyun. Choi.
// @since 2026-07-04
package channel

import (
	"strconv"

	"github.com/spf13/cobra"

	"github.com/syaku/go-dooray-cli/internal/cli/cliutil"
	"github.com/syaku/go-dooray-cli/internal/config"
	"gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/dooray"
)

// listItem is the human/JSON/YAML view of one channel in `messenger
// channel list`.
type listItem struct {
	ID               string `json:"id" yaml:"id"`
	Title            string `json:"title,omitempty" yaml:"title,omitempty"`
	Type             string `json:"type" yaml:"type"`
	ParticipantCount int    `json:"participantCount" yaml:"participantCount"`
}

// listResult implements output.Tabler for human-mode table rendering.
type listResult []listItem

// Header implements output.Tabler.
func (l listResult) Header() []string {
	return []string{"ID", "TITLE", "TYPE", "PARTICIPANTS"}
}

// Rows implements output.Tabler.
func (l listResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{r.ID, r.Title, r.Type, strconv.Itoa(r.ParticipantCount)}
	}
	return rows
}

func newListCmd() *cobra.Command {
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

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, result, nil)
		},
	}

	return cmd
}
