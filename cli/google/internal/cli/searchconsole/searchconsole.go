// @author Seok Kyun. Choi.
// @since 2026-12-23
package searchconsole

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/google/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/pkg/google"
)

// NewCommand는 `searchconsole` 명령이다(조회만).
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "searchconsole", Short: "구글 서치콘솔 — 사이트 목록·검색 실적"}
	cmd.AddCommand(newSites(), newQuery())
	return cmd
}

func newSites() *cobra.Command {
	return &cobra.Command{
		Use: "sites", Short: "볼 수 있는 사이트", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				l, err := c.ListSites(ctx)
				if err != nil {
					return nil, nil, err
				}
				rows := make([][]string, len(l))
				for i, s := range l {
					rows[i] = []string{s.URL, s.Permission}
				}
				return cliutil.List("sites", l, []string{"SITE", "PERMISSION"}, rows), &cliutil.Meta{Total: len(l)}, nil
			})
		},
	}
}

func newQuery() *cobra.Command {
	var q google.SearchQuery
	var dims, page string
	cmd := &cobra.Command{
		Use: "query <사이트> --from <날짜> --to <날짜>", Short: "검색 실적 (클릭·노출·CTR·순위)", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			for flag, v := range map[string]string{"from": q.StartDate, "to": q.EndDate} {
				if _, err := time.Parse("2006-01-02", v); err != nil {
					return cliutil.Args("--%s는 YYYY-MM-DD 형식이어야 합니다: %q", flag, v)
				}
			}
			if q.RowLimit < 1 || q.RowLimit > 25000 {
				return cliutil.Args("--max는 1~25000입니다")
			}
			q.Dimensions = cliutil.Split(dims)
			q.StartRow = 0
			if page != "" {
				n, err := strconv.Atoi(page)
				if err != nil || n < 0 {
					return cliutil.Args("--page-token은 앞 결과의 nextPageToken(줄 번호)입니다: %q", page)
				}
				q.StartRow = n
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				l, err := c.QuerySearchAnalytics(ctx, args[0], q)
				if err != nil {
					return nil, nil, err
				}
				// 구글은 다음 쪽 토큰이 없다 — 가득 찬 쪽이면 다음 시작 줄을 토큰으로 준다.
				next := ""
				if len(l) == q.RowLimit {
					next = strconv.Itoa(q.StartRow + len(l))
				}
				f := func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
				rows := make([][]string, len(l))
				for i, r := range l {
					rows[i] = []string{strings.Join(r.Keys, " | "), f(r.Clicks), f(r.Impressions),
						strconv.FormatFloat(r.CTR*100, 'f', 2, 64) + "%", strconv.FormatFloat(r.Position, 'f', 1, 64)}
				}
				return cliutil.ListPage("rows", l, next, []string{"KEYS", "CLICKS", "IMPRESSIONS", "CTR", "POSITION"}, rows),
					&cliutil.Meta{Total: len(l), Truncated: next != ""}, nil
			})
		},
	}
	f := cmd.Flags()
	f.StringVar(&q.StartDate, "from", "", "시작일 YYYY-MM-DD")
	f.StringVar(&q.EndDate, "to", "", "끝일 YYYY-MM-DD (포함)")
	f.StringVar(&dims, "dimensions", "query", "쉼표 목록: query, page, country, device, date, searchAppearance (빈 값이면 합계)")
	f.StringVar(&q.Type, "type", "", "검색 종류: web(기본) | image | video | news | discover | googleNews")
	f.IntVar(&q.RowLimit, "max", 25, "가져올 최대 줄 수")
	f.StringVar(&page, "page-token", "", "다음 쪽 토큰")
	return cmd
}
