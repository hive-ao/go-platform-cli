// @author Seok Kyun. Choi.
// @since 2026-10-09
package channel

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-integrations-sdk/pkg/youtube"
	"github.com/hive-ao/go-platform-cli/cli/youtube/internal/cli/cliutil"
)

// NewCommand returns the `channel` command with its view subcommand.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "channel",
		Short: "채널을 조회한다",
	}
	cmd.AddCommand(newViewCmd())
	return cmd
}

func newViewCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "view [channelId]",
		Short: "채널의 구독자·조회수·영상 수·업로드 재생목록을 조회한다 (ID가 없으면 내 채널)",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			mine, _ := cmd.Flags().GetBool("mine")
			if mine && len(args) == 1 {
				return cliutil.Args("--mine과 채널 ID는 함께 쓸 수 없습니다")
			}
			id := ""
			if len(args) == 1 {
				id = args[0]
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *youtube.Client) (any, *cliutil.Meta, error) {
				ch, err := c.GetChannel(ctx, id)
				if err != nil {
					return nil, nil, err
				}
				subs := fmt.Sprint(ch.SubscriberCount)
				if ch.HiddenSubscribers {
					subs = "(비공개)"
				}
				return cliutil.View(ch,
					"ID", ch.ID, "TITLE", ch.Title, "CUSTOM_URL", ch.CustomURL, "PUBLISHED", ch.PublishedAt,
					"SUBSCRIBERS", subs, "VIEWS", fmt.Sprint(ch.ViewCount), "VIDEOS", fmt.Sprint(ch.VideoCount),
					"UPLOADS_PLAYLIST", ch.UploadsPlaylistID, "DESCRIPTION", cliutil.Cell(ch.Description, 200)), nil, nil
			})
		},
	}
	cmd.Flags().Bool("mine", false, "내 채널 (ID를 생략한 것과 같다)")
	return cmd
}
