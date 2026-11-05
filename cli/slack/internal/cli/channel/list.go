// @author Seok Kyun. Choi.
// @since 2026-08-23
package channel

import (
	"strings"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/slack/internal/cli/cliutil"
)

func newListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "채널 목록을 조회한다",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, client, err := cliutil.Connect(cmd.Flags())
			if err != nil {
				return err
			}

			types, _ := cmd.Flags().GetStringSlice("types")

			channels, err := client.ListChannels(types)
			if err != nil {
				return err
			}

			query, _ := cmd.Flags().GetString("query")
			limit, _ := cmd.Flags().GetInt("limit")
			if query != "" {
				needle := strings.ToLower(strings.TrimPrefix(query, "#"))
				kept := channels[:0]
				for _, c := range channels {
					if strings.Contains(strings.ToLower(c.Name), needle) {
						kept = append(kept, c)
					}
				}
				channels = kept
			}
			if limit > 0 && len(channels) > limit {
				channels = channels[:limit]
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newChannelListResult(channels), nil)
		},
	}

	cmd.Flags().StringSlice("types", nil, "채널 타입, 쉼표 구분 (기본값: public_channel,private_channel)")

	cmd.Flags().String("query", "", "채널 이름에 포함된 문자열만 (대소문자 무시)")
	cmd.Flags().Int("limit", 0, "최대 표시 개수 (0이면 제한 없음)")

	return cmd
}
