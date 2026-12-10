// @author Seok Kyun. Choi.
// @since 2026-12-10
package bot

import (
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/telegram/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/pkg/telegram"
)

func newWebhookCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "webhook", Short: "웹훅 — 등록·상태 (해제 명령은 두지 않는다)"}
	cmd.AddCommand(newWebhookSetCmd(), newWebhookInfoCmd())
	return cmd
}

func newWebhookSetCmd() *cobra.Command {
	var p telegram.SetWebhookParams
	cmd := &cobra.Command{
		Use:   "set <url>",
		Short: "웹훅 주소를 등록한다 (setWebhook) — 등록하면 getUpdates는 동작하지 않는다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			p.URL = args[0]
			cfg, b, err := cliutil.ConnectBot(cmd.Flags(), 0)
			if err != nil {
				return err
			}
			if err := b.SetWebhook(cmd.Context(), p); err != nil {
				return err
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, map[string]any{"url": p.URL, "set": true}, nil)
		},
	}
	f := cmd.Flags()
	f.StringVar(&p.SecretToken, "secret-token", "", "요청 헤더 X-Telegram-Bot-Api-Secret-Token에 실을 비밀 값")
	f.IntVar(&p.MaxConnections, "max-connections", 0, "동시 연결 수 (1~100)")
	f.StringSliceVar(&p.AllowedUpdates, "allowed", nil, "받을 업데이트 종류")
	f.BoolVar(&p.DropPending, "drop-pending", false, "대기 중인 업데이트를 버린다")
	return cmd
}

func newWebhookInfoCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "info",
		Short: "웹훅 상태 (getWebhookInfo)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, b, err := cliutil.ConnectBot(cmd.Flags(), 0)
			if err != nil {
				return err
			}
			w, err := b.GetWebhookInfo(cmd.Context())
			if err != nil {
				return err
			}
			return cliutil.WriteResultH(cmd.OutOrStdout(), cfg, w, nil, cliutil.KV(
				"url", w.URL, "pending_update_count", strconv.Itoa(w.PendingUpdateCount),
				"max_connections", strconv.Itoa(w.MaxConnections), "allowed_updates", strings.Join(w.AllowedUpdates, ","),
				"last_error_date", cliutil.Time(w.LastErrorDate), "last_error_message", w.LastErrorMessage))
		},
	}
}
