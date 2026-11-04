// @author Seok Kyun. Choi.
// @since 2026-10-09
package comment

import (
	"context"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-integrations-sdk/pkg/youtube"
	"github.com/hive-ao/go-platform-cli/cli/youtube/internal/cli/cliutil"
)

// NewCommand returns the `comment` command with list and reply (삭제는 제공하지 않는다).
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "comment",
		Short: "댓글을 조회하고 답글을 단다 (삭제는 제공하지 않는다)",
	}
	cmd.AddCommand(newListCmd(), newReplyCmd())
	return cmd
}

func newListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list <videoId>",
		Short: "영상의 최상위 댓글을 최신순으로 나열한다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			limit, _ := cmd.Flags().GetInt("limit")
			return cliutil.Run(cmd, func(ctx context.Context, c *youtube.Client) (any, *cliutil.Meta, error) {
				cs, err := c.ListComments(ctx, args[0], limit)
				if err != nil {
					return nil, nil, err
				}
				rows := make([][]string, 0, len(cs))
				for _, cm := range cs {
					rows = append(rows, []string{cm.ID, cliutil.Cell(cm.Author, 20), cliutil.Cell(cm.Text, 60), fmt.Sprint(cm.LikeCount), fmt.Sprint(cm.ReplyCount), cm.PublishedAt})
				}
				return cliutil.List("comments", cs, []string{"ID", "AUTHOR", "TEXT", "LIKES", "REPLIES", "PUBLISHED"}, rows), &cliutil.Meta{Total: len(cs)}, nil
			})
		},
	}
	cmd.Flags().Int("limit", 25, "최대 댓글 수 (기본 25, 최대 200)")
	return cmd
}

func newReplyCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "reply <commentId>",
		Short: "최상위 댓글에 답글을 단다 (밖으로 나가는 쓰기, 쿼터 50단위)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			text, _ := cmd.Flags().GetString("text")
			if strings.TrimSpace(text) == "" {
				return cliutil.Args("--text가 필요합니다")
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *youtube.Client) (any, *cliutil.Meta, error) {
				r, err := c.ReplyToComment(ctx, args[0], text)
				if err != nil {
					return nil, nil, err
				}
				return cliutil.View(r, "ID", r.ID, "PARENT", r.ParentID, "TEXT", r.Text, "PUBLISHED", r.PublishedAt), nil, nil
			})
		},
	}
	cmd.Flags().String("text", "", "답글 내용 (필수)")
	return cmd
}
