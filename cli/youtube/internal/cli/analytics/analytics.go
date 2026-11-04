// @author Seok Kyun. Choi.
// @since 2026-10-09
package analytics

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-integrations-sdk/pkg/youtube"
	"github.com/hive-ao/go-platform-cli/cli/youtube/internal/cli/cliutil"
)

// NewCommand returns the `analytics` command with its report subcommand.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "analytics",
		Short: "YouTube Analytics 통계를 조회한다",
	}
	cmd.AddCommand(newReportCmd())
	return cmd
}

func newReportCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "report",
		Short: "Analytics reports.query를 실행한다 (지표·차원은 API 이름 그대로)",
		Long: `내 채널의 통계를 YouTube Analytics API reports.query로 조회한다. 지표·차원·필터·정렬 이름은
API 그대로다.

  지표:  views, estimatedMinutesWatched, averageViewDuration, subscribersGained, subscribersLost, likes, comments, shares
  차원:  day, month, video, country, deviceType, insightTrafficSourceType
  정렬:  쉼표 구분, 내림차순은 - 접두사 (예: -views)
  필터:  예: country==KR;deviceType==MOBILE

기간 기본값은 오늘까지 28일이며 형식은 YYYY-MM-DD다.`,
		Example: `  youtube-cli analytics report --metrics views,estimatedMinutesWatched --dimensions day
  youtube-cli analytics report --metrics views --dimensions country --sort -views --limit 10
  youtube-cli analytics report --metrics views,likes --video <videoId> --start 2026-10-01 --end 2026-10-08`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			metrics, _ := cmd.Flags().GetString("metrics")
			dims, _ := cmd.Flags().GetString("dimensions")
			start, _ := cmd.Flags().GetString("start")
			end, _ := cmd.Flags().GetString("end")
			videoID, _ := cmd.Flags().GetString("video")
			filters, _ := cmd.Flags().GetString("filters")
			sort, _ := cmd.Flags().GetString("sort")
			limit, _ := cmd.Flags().GetInt("limit")
			if len(cliutil.Split(metrics)) == 0 {
				return cliutil.Args("--metrics가 필요합니다 (예: views,estimatedMinutesWatched)")
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *youtube.Client) (any, *cliutil.Meta, error) {
				rep, err := c.RunReport(ctx, youtube.ReportOptions{
					Metrics: cliutil.Split(metrics), Dimensions: cliutil.Split(dims),
					Start: start, End: end, Video: videoID, Filters: filters, Sort: sort, Limit: limit,
				})
				if err != nil {
					return nil, nil, err
				}
				head := make([]string, 0, len(rep.Columns))
				for _, col := range rep.Columns {
					head = append(head, col.Name)
				}
				rows := make([][]string, 0, len(rep.Rows))
				for _, r := range rep.Rows {
					row := make([]string, 0, len(r))
					for _, v := range r {
						row = append(row, fmt.Sprint(v))
					}
					rows = append(rows, row)
				}
				return cliutil.Table(rep, head, rows), &cliutil.Meta{Total: rep.RowCount}, nil
			})
		},
	}
	cmd.Flags().String("metrics", "", "지표, 쉼표 구분 (필수)")
	cmd.Flags().String("dimensions", "", "차원, 쉼표 구분")
	cmd.Flags().String("start", "", "시작일 YYYY-MM-DD (기본: 28일 전)")
	cmd.Flags().String("end", "", "종료일 YYYY-MM-DD (기본: 오늘)")
	cmd.Flags().String("video", "", "이 영상 ID로 한정 (video==ID 필터)")
	cmd.Flags().String("filters", "", "API filters 문자열 (예: country==KR)")
	cmd.Flags().String("sort", "", "정렬, 쉼표 구분, 내림차순은 - 접두사")
	cmd.Flags().Int("limit", 100, "최대 행 수 (기본 100, 최대 1000)")
	return cmd
}
