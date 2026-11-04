// @author Seok Kyun. Choi.
// @since 2026-10-09
package whoami

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/aws/internal/cli/cliutil"
	awscli "github.com/hive-ao/go-integrations-sdk/pkg/aws"
)

type result struct{ *awscli.Identity }

// Header implements output.Tabler.
func (r result) Header() []string { return []string{"ACCOUNT", "ARN", "USER_ID"} }

// Rows implements output.Tabler.
func (r result) Rows() [][]string {
	return [][]string{{r.Account, r.ARN, r.UserID}}
}

// NewCommand returns the `whoami` command (STS GetCallerIdentity).
func NewCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "whoami",
		Short: "지금 어느 계정·역할로 인증됐는지 조회한다 (STS GetCallerIdentity)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *awscli.Client) (any, *cliutil.Meta, error) {
				id, err := c.CallerIdentity(ctx)
				if err != nil {
					return nil, nil, err
				}
				return result{id}, nil, nil
			})
		},
	}
}
