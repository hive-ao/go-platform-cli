// @author Seok Kyun. Choi.
// @since 2026-12-10
package bot

import (
	"strconv"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/telegram/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/pkg/telegram"
)

type updatesTable []telegram.Update

func (t updatesTable) Header() []string {
	return []string{"UPDATE_ID", "KIND", "CHAT", "FROM", "DATE", "TEXT"}
}

func (t updatesTable) Rows() [][]string {
	rows := make([][]string, 0, len(t))
	for _, u := range t {
		kind, m := "other", (*telegram.Message)(nil)
		switch {
		case u.Message != nil:
			kind, m = "message", u.Message
		case u.EditedMessage != nil:
			kind, m = "edited_message", u.EditedMessage
		case u.ChannelPost != nil:
			kind, m = "channel_post", u.ChannelPost
		}
		row := []string{strconv.FormatInt(u.UpdateID, 10), kind, "", "", "", ""}
		if m != nil {
			from := ""
			if m.From != nil {
				from = fromName(m.From)
			}
			row[2], row[3], row[4] = chatLabel(m.Chat), from, cliutil.Time(m.Date)
			row[5] = cliutil.Clip(firstNonEmpty(m.Text, m.Caption), 60)
		}
		rows = append(rows, row)
	}
	return rows
}

func newUpdatesCmd() *cobra.Command {
	var p telegram.GetUpdatesParams
	cmd := &cobra.Command{
		Use:   "updates",
		Short: "받은 업데이트를 가져온다 (getUpdates, 롱폴링)",
		Long: `봇이 받은 메시지·콜백 등 업데이트를 가져온다. --offset에 마지막 update_id + 1을 주면 그 앞의 것을
서버가 지운다(확인 처리) — 그래서 같은 업데이트를 다시 보려면 --offset을 주지 않는다.
--timeout 초만큼 새 업데이트를 기다린다(롱폴링). 에이전트 모드 meta.total은 가져온 개수다.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, b, err := cliutil.ConnectBot(cmd.Flags(), p.TimeoutSec)
			if err != nil {
				return err
			}
			ups, err := b.GetUpdates(cmd.Context(), p)
			if err != nil {
				return err
			}
			if ups == nil {
				ups = []telegram.Update{}
			}
			return cliutil.WriteResultH(cmd.OutOrStdout(), cfg, ups, &cliutil.Meta{Total: len(ups)}, updatesTable(ups))
		},
	}
	f := cmd.Flags()
	f.Int64Var(&p.Offset, "offset", 0, "이 update_id부터 받는다 (이전 것은 확인 처리되어 지워진다)")
	f.IntVar(&p.Limit, "limit", 100, "최대 개수 (1~100)")
	f.IntVar(&p.TimeoutSec, "timeout", 0, "새 업데이트를 기다릴 초 (롱폴링)")
	f.StringSliceVar(&p.AllowedUpdates, "allowed", nil, "받을 업데이트 종류 (message,callback_query …)")
	return cmd
}
