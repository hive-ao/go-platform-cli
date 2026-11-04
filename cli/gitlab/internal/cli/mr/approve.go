// @author Seok Kyun. Choi.
// @since 2026-07-13
package mr

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/xanzy/go-gitlab"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
)

// approvalResult is the human/JSON/YAML view of a merge request approval.
type approvalResult struct {
	IID               int      `json:"iid" yaml:"iid"`
	Approved          bool     `json:"approved" yaml:"approved"`
	ApprovalsRequired int      `json:"approvals_required" yaml:"approvals_required"`
	ApprovalsLeft     int      `json:"approvals_left" yaml:"approvals_left"`
	ApprovedBy        []string `json:"approved_by" yaml:"approved_by"`
}

// String renders approvalResult for human-mode output (used via fmt's %v).
func (r approvalResult) String() string {
	return fmt.Sprintf(
		"IID:               !%d\nApproved:          %t\nApprovals Required: %d\nApprovals Left:    %d\nApproved By:       %s",
		r.IID, r.Approved, r.ApprovalsRequired, r.ApprovalsLeft, r.ApprovedBy,
	)
}

func newApprovalResult(a *gitlab.MergeRequestApprovals) approvalResult {
	approvedBy := make([]string, len(a.ApprovedBy))
	for i, u := range a.ApprovedBy {
		if u.User != nil {
			approvedBy[i] = u.User.Username
		}
	}

	return approvalResult{
		IID:               a.IID,
		Approved:          a.Approved,
		ApprovalsRequired: a.ApprovalsRequired,
		ApprovalsLeft:     a.ApprovalsLeft,
		ApprovedBy:        approvedBy,
	}
}

func newApproveCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "approve <iid>",
		Short: "MR을 승인한다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			project, err := cliutil.ProjectPath(cmd.Flags())
			if err != nil {
				return err
			}
			iid, err := parseIID(args[0])
			if err != nil {
				return err
			}

			sha, _ := cmd.Flags().GetString("sha")

			client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
			if err != nil {
				return err
			}

			approvals, err := api.ApproveMergeRequest(client, project, iid, sha)
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newApprovalResult(approvals), nil)
		},
	}

	cmd.Flags().String("sha", "", "승인 대상 커밋 SHA 고정 (생략 시 현재 HEAD 기준)")

	return cmd
}
