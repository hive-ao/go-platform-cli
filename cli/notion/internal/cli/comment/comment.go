// @author Seok Kyun. Choi.
// @since 2026-12-10

// Package comment는 댓글 명령이다.
package comment

import (
	"context"
	"encoding/json"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/notion/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/pkg/notion"
)

// NewCommand는 comment 명령이다.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "comment", Short: "댓글을 읽고 단다"}
	cmd.AddCommand(newListCmd(), newCreateCmd())
	return cmd
}

func newListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list <페이지ID|블록ID>",
		Short: "페이지·블록의 열린 댓글을 읽는다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *notion.Client) (any, *cliutil.Meta, error) {
				return cliutil.FetchList(cmd, func(p notion.Page) (*notion.List, error) {
					return c.ListComments(ctx, args[0], p)
				})
			})
		},
	}
	cliutil.AddPageFlags(cmd)
	return cmd
}

func newCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create <글>",
		Short: "페이지(--page) 또는 기존 토론(--discussion)에 댓글을 단다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			page, _ := cmd.Flags().GetString("page")
			disc, _ := cmd.Flags().GetString("discussion")
			return cliutil.Run(cmd, func(ctx context.Context, c *notion.Client) (any, *cliutil.Meta, error) {
				raw, err := c.CreateComment(ctx, page, disc, []json.RawMessage{cliutil.TextRich(args[0])})
				return raw, nil, err
			})
		},
	}
	cmd.Flags().String("page", "", "댓글을 달 페이지 ID")
	cmd.Flags().String("discussion", "", "이어 달 토론 ID")
	return cmd
}
