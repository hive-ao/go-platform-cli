// @author Seok Kyun. Choi.
// @since 2026-10-09
package search

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-integrations-sdk/pkg/youtube"
	"github.com/hive-ao/go-platform-cli/cli/youtube/internal/cli/cliutil"
)

// NewCommand returns the `search` command.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "search <query>",
		Short: "YouTube를 검색한다 (쿼터 100단위/페이지)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			typ, _ := cmd.Flags().GetString("type")
			switch typ {
			case "", "video", "channel", "playlist":
			default:
				return cliutil.Args("--type은 video, channel, playlist 중 하나여야 합니다: %q", typ)
			}
			channelID, _ := cmd.Flags().GetString("channel")
			limit, _ := cmd.Flags().GetInt("limit")
			return cliutil.Run(cmd, func(ctx context.Context, c *youtube.Client) (any, *cliutil.Meta, error) {
				res, err := c.Search(ctx, youtube.SearchOptions{Query: args[0], ChannelID: channelID, Type: typ, Limit: limit})
				if err != nil {
					return nil, nil, err
				}
				rows := make([][]string, 0, len(res))
				for _, r := range res {
					rows = append(rows, []string{r.Kind, r.ID, cliutil.Cell(r.Title, 60), cliutil.Cell(r.ChannelTitle, 30), r.PublishedAt})
				}
				return cliutil.List("results", res, []string{"KIND", "ID", "TITLE", "CHANNEL", "PUBLISHED"}, rows), &cliutil.Meta{Total: len(res)}, nil
			})
		},
	}
	cmd.Flags().String("channel", "", "이 채널 ID 안에서만 검색")
	cmd.Flags().String("type", "", "video | channel | playlist (기본: 전부)")
	cmd.Flags().Int("limit", 25, "최대 결과 수 (기본 25, 최대 200)")
	return cmd
}
