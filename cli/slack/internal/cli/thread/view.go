// @author Seok Kyun. Choi.
// @since 2026-08-23
package thread

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/slack"
	"github.com/hive-ao/go-platform-cli/cli/slack/internal/cli/cliutil"
)

func newViewCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "view <channel> <thread-ts>",
		Short: "스레드의 부모 메시지와 최근 답글을 조회한다 (채널은 ID 또는 이름)",
		Long: "스레드의 부모 메시지(첫 원소)와 최근 --limit개 답글을 조회한다.\n" +
			"더 이전 답글은 --latest(이 ts보다 이전)로 거슬러 읽는다.",
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, client, err := cliutil.Connect(cmd.Flags())
			if err != nil {
				return err
			}

			chID, err := cliutil.ResolveChannel(client, args[0])
			if err != nil {
				return err
			}

			f := cmd.Flags()
			limit, _ := f.GetInt("limit")
			latestArg, _ := f.GetString("latest")
			maxChars, _ := f.GetInt("max-chars")
			userNames, _ := f.GetBool("user-names")

			latest, err := cliutil.ParseTimeSpec(latestArg, time.Now())
			if err != nil {
				return fmt.Errorf("--latest: %w", err)
			}

			parent, replies, total, err := client.ListThreadRepliesLatest(chID, args[1], api.ListThreadRepliesOptions{Limit: limit, Latest: latest})
			if err != nil {
				return cliutil.HintNotInChannel(err)
			}
			// meta.total/meta.truncated tell an agent the thread had more
			// replies than it got; humans get the same hint on stderr.
			meta := &cliutil.Meta{Total: total, Truncated: len(replies) < total}
			if meta.Truncated && latest == "" && !cfg.Agent.Enabled {
				fmt.Fprintf(cmd.ErrOrStderr(), "답글 %d개 중 최근 %d개만 표시했습니다 (--limit 0은 전부, --latest로 이전 답글)\n", total, len(replies))
			}

			opts := cliutil.MessageViewOptions{MaxChars: maxChars}
			if userNames {
				opts.Names = cliutil.NewNameCache(client)
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, cliutil.NewMessageListResultWith(append([]api.Message{parent}, replies...), opts), meta)
		},
	}

	cmd.Flags().Int("limit", 20, "최근 답글 개수 (0이면 전부)")
	cmd.Flags().String("latest", "", "이 시각 이전 답글만 (Slack ts, 2h/3d, RFC3339)")
	cmd.Flags().Int("max-chars", 0, "본문을 이 글자 수로 자른다 (0이면 자르지 않음)")
	cmd.Flags().Bool("user-names", true, "작성자·멘션을 이름으로 풀어 표시한다")

	return cmd
}
