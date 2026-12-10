// @author Seok Kyun. Choi.
// @since 2026-12-10

// Package user는 워크스페이스 사용자 조회 명령이다.
package user

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/notion/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/pkg/notion"
)

// NewCommand는 user 명령이다.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "user", Short: "워크스페이스 사용자(사람·봇)를 조회한다"}
	list := &cobra.Command{
		Use:   "list",
		Short: "사용자 목록",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *notion.Client) (any, *cliutil.Meta, error) {
				return cliutil.FetchList(cmd, func(p notion.Page) (*notion.List, error) {
					return c.ListUsers(ctx, p)
				})
			})
		},
	}
	cliutil.AddPageFlags(list)
	get := &cobra.Command{
		Use:   "get <사용자ID>",
		Short: "사용자 한 명",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *notion.Client) (any, *cliutil.Meta, error) {
				raw, err := c.GetUser(ctx, args[0])
				return raw, nil, err
			})
		},
	}
	me := &cobra.Command{
		Use:   "me",
		Short: "이 토큰의 봇 사용자와 워크스페이스",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *notion.Client) (any, *cliutil.Meta, error) {
				raw, err := c.Me(ctx)
				return raw, nil, err
			})
		},
	}
	cmd.AddCommand(list, get, me)
	return cmd
}
