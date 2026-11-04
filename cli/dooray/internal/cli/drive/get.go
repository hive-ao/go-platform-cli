// @author Seok Kyun. Choi.
// @since 2026-09-08
package drive

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/config"
)

// getResult is the human/JSON/YAML view of a single drive's detail.
type getResult struct {
	ProjectID string   `json:"projectId,omitempty" yaml:"projectId,omitempty"`
	Name      string   `json:"name,omitempty" yaml:"name,omitempty"`
	Type      string   `json:"type" yaml:"type"`
	Members   []string `json:"members,omitempty" yaml:"members,omitempty"`
}

// String renders getResult for human-mode output.
func (r getResult) String() string {
	s := fmt.Sprintf("Type: %s\nProjectID: %s\nName: %s", r.Type, r.ProjectID, r.Name)
	if len(r.Members) > 0 {
		s += "\nMembers: " + strings.Join(r.Members, ", ")
	}
	return s
}

func newGetCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <drive-id>",
		Short: "드라이브 상세 정보를 조회한다 (--project 불필요, drive-id로 직접 조회)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}

			client := dooray.New(cfg.Dooray.Host, cfg.Dooray.Token)
			detail, err := client.GetDrive(args[0])
			if err != nil {
				return err
			}

			members := make([]string, len(detail.Members))
			for i, m := range detail.Members {
				members[i] = fmt.Sprintf("%s(%s)", m.OrganizationMemberID, m.Role)
			}

			result := getResult{ProjectID: detail.ProjectID, Name: detail.Name, Type: detail.Type, Members: members}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, result, nil)
		},
	}

	return cmd
}
