// @author Seok Kyun. Choi.
// @since 2026-10-09
package logs

import (
	"context"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/aws/internal/cli/cliutil"
	awscli "github.com/hive-ao/go-integrations-sdk/pkg/aws"
)

// NewCommand returns the `logs` command group.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "logs", Short: "CloudWatch Logs를 조회한다"}
	cmd.AddCommand(newTailCmd())
	return cmd
}

type tailResult struct {
	*awscli.LogsResult
}

// Header implements output.Tabler.
func (r tailResult) Header() []string { return []string{"TIME", "STREAM", "MESSAGE"} }

// Rows implements output.Tabler.
func (r tailResult) Rows() [][]string {
	rows := make([][]string, 0, len(r.Events))
	for _, e := range r.Events {
		rows = append(rows, []string{cliutil.Time(e.Time), e.Stream, strings.TrimRight(e.Message, "\r\n")})
	}
	return rows
}

func newTailCmd() *cobra.Command {
	var since time.Duration
	var filter string
	var limit int
	cmd := &cobra.Command{
		Use:   "tail <group>",
		Short: "로그 그룹의 최근 이벤트 (기본 최근 15분·100줄)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *awscli.Client) (any, *cliutil.Meta, error) {
				res, err := c.TailLogs(ctx, args[0], awscli.LogsOptions{Since: since, Filter: filter, Limit: limit})
				if err != nil {
					return nil, nil, err
				}
				if res.Events == nil {
					res.Events = []awscli.LogEvent{}
				}
				return tailResult{res}, &cliutil.Meta{Total: len(res.Events)}, nil
			})
		},
	}
	cmd.Flags().DurationVar(&since, "since", 0, "조회 시작 시점 (예: 15m, 2h — 기본 15m)")
	cmd.Flags().StringVar(&filter, "filter", "", "CloudWatch 필터 패턴")
	cmd.Flags().IntVar(&limit, "limit", 0, "최대 줄 수 (기본 100)")
	return cmd
}
