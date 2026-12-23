// @author Seok Kyun. Choi.
// @since 2026-12-23
package ads

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/google/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/pkg/google"
)

// NewCommand는 `ads` 명령이다. 조회만 있다 — 고치는 명령은 만들지 않는다(돈이 나간다).
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "ads", Short: "구글 광고 조회 — 계정·캠페인·실적 (고치는 명령은 없다)"}
	cmd.AddCommand(newAccounts(), newCampaigns(), newReport(), newQuery())
	return cmd
}

// customerID는 "123-456-7890"·"customers/1234567890" 꼴을 숫자만 남긴다.
func customerID(v string) (string, error) {
	id := strings.ReplaceAll(strings.TrimPrefix(strings.TrimSpace(v), "customers/"), "-", "")
	if id == "" || strings.Trim(id, "0123456789") != "" {
		return "", cliutil.Args("광고 계정 ID는 숫자여야 합니다 (예: 123-456-7890): %q", v)
	}
	return id, nil
}

// flags는 계정 하나를 보는 명령의 공통 플래그다.
type flags struct{ login, page string }

func (f *flags) bind(cmd *cobra.Command) {
	cmd.Flags().StringVar(&f.login, "login-customer-id", "", "관리자 계정을 거쳐 볼 때 그 관리자 계정 ID")
	cmd.Flags().StringVar(&f.page, "page-token", "", "다음 쪽 토큰")
}

func (f *flags) ids(customer string) (id, login string, err error) {
	if id, err = customerID(customer); err != nil {
		return "", "", err
	}
	if f.login != "" {
		login, err = customerID(f.login)
	}
	return id, login, err
}

func newAccounts() *cobra.Command {
	var under, page string
	cmd := &cobra.Command{
		Use: "accounts", Short: "볼 수 있는 광고 계정 (--under로 관리자 계정 아래 전부)", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			manager := ""
			if under != "" {
				var err error
				if manager, err = customerID(under); err != nil {
					return err
				}
			} else if page != "" {
				return cliutil.Args("--page-token은 --under와 함께 씁니다")
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				if manager == "" {
					ids, err := c.ListAdsAccounts(ctx)
					if err != nil {
						return nil, nil, err
					}
					items := make([]map[string]string, len(ids))
					rows := make([][]string, len(ids))
					for i, id := range ids {
						items[i], rows[i] = map[string]string{"id": id}, []string{id}
					}
					return cliutil.List("accounts", items, []string{"ID"}, rows), &cliutil.Meta{Total: len(ids)}, nil
				}
				l, next, err := c.ListAdsClients(ctx, manager, page)
				if err != nil {
					return nil, nil, err
				}
				rows := make([][]string, len(l))
				for i, a := range l {
					rows[i] = []string{a.ID, cliutil.Cell(a.Name, 40), strconv.FormatBool(a.Manager), strconv.Itoa(a.Level), a.Currency, a.Status}
				}
				return cliutil.ListPage("accounts", l, next, []string{"ID", "NAME", "MANAGER", "LEVEL", "CURRENCY", "STATUS"}, rows),
					&cliutil.Meta{Total: len(l), Truncated: next != ""}, nil
			})
		},
	}
	cmd.Flags().StringVar(&under, "under", "", "이 관리자 계정과 그 아래 모든 계정을 이름·통화와 함께 본다")
	cmd.Flags().StringVar(&page, "page-token", "", "다음 쪽 토큰 (--under)")
	return cmd
}

func newCampaigns() *cobra.Command {
	var f flags
	cmd := &cobra.Command{
		Use: "campaigns <계정ID>", Short: "캠페인 목록 (상태·종류·예산)", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, login, err := f.ids(args[0])
			if err != nil {
				return err
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				l, next, err := c.ListAdsCampaigns(ctx, id, login, f.page)
				if err != nil {
					return nil, nil, err
				}
				rows := make([][]string, len(l))
				for i, v := range l {
					rows[i] = []string{v.ID, cliutil.Cell(v.Name, 40), v.Status, v.Channel, v.Budget.String(), v.Currency}
				}
				return cliutil.ListPage("campaigns", l, next, []string{"ID", "NAME", "STATUS", "CHANNEL", "BUDGET", "CURRENCY"}, rows),
					&cliutil.Meta{Total: len(l), Truncated: next != ""}, nil
			})
		},
	}
	f.bind(cmd)
	return cmd
}

func newReport() *cobra.Command {
	var f flags
	var q google.AdsReportQuery
	cmd := &cobra.Command{
		Use: "report <계정ID> --from <날짜> --to <날짜>", Short: "기간별 실적 (노출·클릭·비용·전환)", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, login, err := f.ids(args[0])
			if err != nil {
				return err
			}
			for _, d := range [][2]string{{"from", q.From}, {"to", q.To}} {
				if _, err := time.Parse("2006-01-02", d[1]); err != nil {
					return cliutil.Args("--%s는 YYYY-MM-DD 형식이어야 합니다: %q", d[0], d[1])
				}
			}
			switch q.By {
			case google.AdsByCampaign, google.AdsByDate, google.AdsByAccount:
			default:
				return cliutil.Args("--by는 campaign, date, account 중 하나입니다: %q", q.By)
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				l, next, err := c.ReportAds(ctx, id, login, q, f.page)
				if err != nil {
					return nil, nil, err
				}
				rows := make([][]string, len(l))
				for i, m := range l {
					key := m.Date
					if key == "" {
						key = strings.TrimSpace(m.ID + " " + cliutil.Cell(m.Name, 40))
					}
					rows[i] = []string{key, strconv.FormatInt(m.Impressions, 10), strconv.FormatInt(m.Clicks, 10),
						m.Cost.String(), m.Currency, strconv.FormatFloat(m.Conversions, 'f', -1, 64)}
				}
				return cliutil.ListPage("rows", l, next, []string{strings.ToUpper(q.By), "IMPRESSIONS", "CLICKS", "COST", "CURRENCY", "CONVERSIONS"}, rows),
					&cliutil.Meta{Total: len(l), Truncated: next != ""}, nil
			})
		},
	}
	f.bind(cmd)
	cmd.Flags().StringVar(&q.From, "from", "", "시작일 YYYY-MM-DD")
	cmd.Flags().StringVar(&q.To, "to", "", "끝일 YYYY-MM-DD (포함)")
	cmd.Flags().StringVar(&q.By, "by", google.AdsByCampaign, "묶음 기준: campaign | date | account")
	return cmd
}

func newQuery() *cobra.Command {
	var f flags
	cmd := &cobra.Command{
		Use: "query <계정ID> <GAQL>", Short: "광고 조회문(GAQL) 실행 (…Micros 칸은 통화 금액 칸을 함께 준다)", Args: cobra.ExactArgs(2),
		Example: `  google-cli ads query 123-456-7890 "SELECT campaign.name, metrics.cost_micros, customer.currency_code FROM campaign WHERE segments.date DURING LAST_7_DAYS"`,
		RunE: func(cmd *cobra.Command, args []string) error {
			id, login, err := f.ids(args[0])
			if err != nil {
				return err
			}
			if strings.TrimSpace(args[1]) == "" {
				return cliutil.Args("조회문이 비었습니다")
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				res, err := c.SearchAds(ctx, id, login, args[1], f.page)
				if err != nil {
					return nil, nil, err
				}
				head := columns(res.Fields)
				rows := make([][]string, len(res.Rows))
				for i, r := range res.Rows {
					rows[i] = make([]string, len(head))
					for j, h := range head {
						rows[i][j] = cliutil.Cell(cell(r, h), 60)
					}
				}
				return cliutil.ListPage("rows", res.Rows, res.NextPageToken, head, rows),
					&cliutil.Meta{Total: len(res.Rows), Truncated: res.NextPageToken != ""}, nil
			})
		},
	}
	f.bind(cmd)
	return cmd
}

// columns는 사람용 표의 칸이다 — …Micros 칸 뒤에 통화 금액 칸을 더한다.
func columns(fields []string) []string {
	var out []string
	for _, f := range fields {
		out = append(out, f)
		if name, ok := strings.CutSuffix(f, "Micros"); ok {
			out = append(out, name)
		}
	}
	return out
}

func cell(row map[string]any, path string) string {
	var v any = row
	for _, k := range strings.Split(path, ".") {
		m, ok := v.(map[string]any)
		if !ok {
			return ""
		}
		v = m[k]
	}
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	}
	b, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	return string(b)
}
