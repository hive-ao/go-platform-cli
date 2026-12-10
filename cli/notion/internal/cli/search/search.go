// @author Seok Kyun. Choi.
// @since 2026-12-10

// Package search는 워크스페이스 검색 명령이다.
package search

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/notion/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/pkg/notion"
)

// NewCommand는 search 명령이다.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "search [검색어]",
		Short: "통합에 공유된 페이지·데이터베이스를 제목으로 검색한다",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			o := notion.SearchOptions{}
			if len(args) == 1 {
				o.Query = args[0]
			}
			o.Object, _ = cmd.Flags().GetString("type")
			o.Sort, _ = cmd.Flags().GetString("sort")
			return cliutil.Run(cmd, func(ctx context.Context, c *notion.Client) (any, *cliutil.Meta, error) {
				return cliutil.FetchList(cmd, func(p notion.Page) (*notion.List, error) {
					o.Page = p
					return c.Search(ctx, o)
				})
			})
		},
	}
	cmd.Flags().String("type", "", "page 또는 database만 (비우면 둘 다)")
	cmd.Flags().String("sort", "", "최근 수정순: ascending|descending")
	cliutil.AddPageFlags(cmd)
	return cmd
}
