// @author Seok Kyun. Choi.
// @since 2026-07-04
package wiki

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/config"
	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
)

// getResult is the human/JSON/YAML view of a single wiki page's detail.
type getResult struct {
	ID           string `json:"id" yaml:"id"`
	WikiID       string `json:"wikiId" yaml:"wikiId"`
	Subject      string `json:"subject" yaml:"subject"`
	ParentPageID string `json:"parentPageId,omitempty" yaml:"parentPageId,omitempty"`
	Root         bool   `json:"root" yaml:"root"`
	Body         string `json:"body,omitempty" yaml:"body,omitempty"`
}

// String renders getResult for human-mode output.
func (r getResult) String() string {
	return fmt.Sprintf("ID:      %s\nWikiID:  %s\nSubject: %s\n\n%s", r.ID, r.WikiID, r.Subject, r.Body)
}

func newGetCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <page-id>",
		Short: "위키 페이지 상세 정보를 조회한다 (--project 불필요)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}

			client := dooray.New(cfg.Dooray.Host, cfg.Dooray.Token)
			detail, err := client.GetWikiPage(args[0])
			if err != nil {
				return err
			}

			result := getResult{
				ID:           detail.ID,
				WikiID:       detail.WikiID,
				Subject:      detail.Subject,
				ParentPageID: detail.ParentPageID,
				Root:         detail.Root,
				Body:         detail.Body,
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, result, nil)
		},
	}

	return cmd
}
