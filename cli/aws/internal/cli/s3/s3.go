// @author Seok Kyun. Choi.
// @since 2026-10-09
package s3

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/aws/internal/cli/cliutil"
	awscli "github.com/hive-ao/go-integrations-sdk/pkg/aws"
)

// NewCommand returns the `s3` command group. Object bodies are never read.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "s3", Short: "S3 객체 목록을 조회한다 (본문은 읽지 않는다)"}
	cmd.AddCommand(newLsCmd())
	return cmd
}

type lsResult struct {
	*awscli.S3List
}

// Header implements output.Tabler.
func (r lsResult) Header() []string { return []string{"KEY", "SIZE", "MODIFIED", "CLASS"} }

// Rows implements output.Tabler.
func (r lsResult) Rows() [][]string {
	rows := make([][]string, 0, len(r.Objects))
	for _, o := range r.Objects {
		rows = append(rows, []string{o.Key, fmt.Sprint(o.Size), cliutil.Time(o.LastModified), o.StorageClass})
	}
	return rows
}

func newLsCmd() *cobra.Command {
	var prefix string
	var limit int
	cmd := &cobra.Command{
		Use:   "ls <bucket>",
		Short: "버킷의 객체 키·크기·수정 시각 (기본 50건, 최대 500)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *awscli.Client) (any, *cliutil.Meta, error) {
				res, err := c.ListS3Objects(ctx, args[0], awscli.S3Options{Prefix: prefix, Limit: limit})
				if err != nil {
					return nil, nil, err
				}
				if res.Objects == nil {
					res.Objects = []awscli.S3Object{}
				}
				return lsResult{res}, &cliutil.Meta{Total: len(res.Objects)}, nil
			})
		},
	}
	cmd.Flags().StringVar(&prefix, "prefix", "", "키 접두사")
	cmd.Flags().IntVar(&limit, "limit", 0, "최대 건수 (기본 50, 최대 500)")
	return cmd
}
