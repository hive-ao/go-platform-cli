// @author Seok Kyun. Choi.
// @since 2026-08-23
package message

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/slack"
	"github.com/hive-ao/go-platform-cli/cli/slack/internal/cli/cliutil"
)

// scanPageSize is the conversations.history page size while filtering.
const scanPageSize = 100

func newListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list <channel>",
		Short: "채널 최근 메시지를 조회한다 (채널은 ID 또는 이름)",
		Long: "채널 최근 메시지를 최신순으로 조회한다.\n" +
			"--oldest/--latest/--query/--threads-only는 받아 온 창(최대 --scan-limit개) 안에서 거르며,\n" +
			"--limit은 거른 뒤 개수다. 시간은 Slack ts, 2h/3d 같은 상대 시간, RFC3339를 받는다.",
		Args: cobra.ExactArgs(1),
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
			oldestArg, _ := f.GetString("oldest")
			latestArg, _ := f.GetString("latest")
			query, _ := f.GetString("query")
			threadsOnly, _ := f.GetBool("threads-only")
			scanLimit, _ := f.GetInt("scan-limit")
			maxChars, _ := f.GetInt("max-chars")
			userNames, _ := f.GetBool("user-names")

			now := time.Now()
			oldest, err := cliutil.ParseTimeSpec(oldestArg, now)
			if err != nil {
				return fmt.Errorf("--oldest: %w", err)
			}
			latest, err := cliutil.ParseTimeSpec(latestArg, now)
			if err != nil {
				return fmt.Errorf("--latest: %w", err)
			}

			filtered := query != "" || threadsOnly
			pageSize := limit
			if filtered || pageSize <= 0 || pageSize > scanPageSize {
				pageSize = scanPageSize
			}

			var picked []api.Message
			needle := strings.ToLower(query)
			scanned, cursor := 0, ""
			for scanned < scanLimit && (limit <= 0 || len(picked) < limit) {
				page, next, err := client.ListMessagesPage(chID, api.ListMessagesOptions{
					Limit: pageSize, Oldest: oldest, Latest: latest, Cursor: cursor,
				})
				if err != nil {
					return cliutil.HintNotInChannel(err)
				}
				for _, m := range page {
					scanned++
					if threadsOnly && m.ReplyCount == 0 {
						continue
					}
					if needle != "" && !strings.Contains(strings.ToLower(m.Text), needle) {
						continue
					}
					picked = append(picked, m)
					if limit > 0 && len(picked) >= limit {
						break
					}
				}
				if next == "" {
					break
				}
				cursor = next
			}

			opts := cliutil.MessageViewOptions{MaxChars: maxChars}
			if userNames {
				opts.Names = cliutil.NewNameCache(client)
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, cliutil.NewMessageListResultWith(picked, opts), nil)
		},
	}

	cmd.Flags().Int("limit", 20, "최대 조회 개수 (필터를 거친 뒤 개수, 0이면 제한 없음)")
	cmd.Flags().String("oldest", "", "이 시각 이후만 (Slack ts, 2h/3d, RFC3339)")
	cmd.Flags().String("latest", "", "이 시각 이전만 (Slack ts, 2h/3d, RFC3339)")
	cmd.Flags().String("query", "", "본문에 포함된 문자열만 (대소문자 무시)")
	cmd.Flags().Bool("threads-only", false, "답글이 달린 메시지(스레드)만")
	cmd.Flags().Int("scan-limit", 1000, "필터를 위해 훑는 최대 메시지 수")
	cmd.Flags().Int("max-chars", 0, "본문을 이 글자 수로 자른다 (0이면 자르지 않음)")
	cmd.Flags().Bool("user-names", true, "작성자·멘션을 이름으로 풀어 표시한다")

	return cmd
}
