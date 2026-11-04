// @author Seok Kyun. Choi.
// @since 2026-09-08
package sharedlink

import (
	"github.com/spf13/cobra"

	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/config"
)

// listItem is the human/JSON/YAML view of one shared link in `shared-link list`.
type listItem struct {
	ID         string `json:"id" yaml:"id"`
	SharedLink string `json:"sharedLink" yaml:"sharedLink"`
	Scope      string `json:"scope" yaml:"scope"`
}

// listResult implements output.Tabler for human-mode table rendering.
type listResult []listItem

// Header implements output.Tabler.
func (l listResult) Header() []string {
	return []string{"ID", "SCOPE", "SHARED_LINK"}
}

// Rows implements output.Tabler.
func (l listResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{r.ID, r.Scope, r.SharedLink}
	}
	return rows
}

func newListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list <file-id>",
		Short: "파일에 생성된 공유링크 목록을 조회한다 (기본은 유효한 링크만, --valid=false면 만료된 링크)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}

			valid, _ := cmd.Flags().GetBool("valid")
			fileID := args[0]

			client := dooray.New(cfg.Dooray.Host, cfg.Dooray.Token)
			driveID, err := resolveDriveID(client, fileID)
			if err != nil {
				return err
			}

			links, total, err := client.ListSharedLinks(driveID, fileID, valid)
			if err != nil {
				return err
			}

			result := make(listResult, len(links))
			for i, l := range links {
				result[i] = listItem{ID: l.ID, SharedLink: l.SharedLink, Scope: l.Scope}
			}

			meta := &cliutil.Meta{Total: total}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, result, meta)
		},
	}

	cmd.Flags().Bool("valid", true, "true면 유효한 링크, false면 만료된 링크")

	return cmd
}
