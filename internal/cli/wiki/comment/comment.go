// @author Seok Kyun. Choi.
// @since 2026-07-04
package comment

import (
	"github.com/spf13/cobra"

	"github.com/syaku/go-dooray-cli/internal/dooray"
)

// NewCommand returns the `wiki comment` command with its list/get/create/
// update/delete subcommands. It is nested under `wiki` (not a top-level
// `comment` package) for the same reason as `post comment` — a comment ID
// alone is meaningless without the page it belongs to.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "comment",
		Short: "위키 댓글을 조회·등록·수정·삭제한다",
	}

	cmd.AddCommand(newListCmd(), newGetCmd(), newCreateCmd(), newUpdateCmd(), newDeleteCmd())

	return cmd
}

// resolveWikiID resolves a wiki page ID to its wiki ID via GetWikiPage, so
// `wiki comment` commands need no --project — matching `wiki get`'s
// existing page-id-only lookup.
func resolveWikiID(client *dooray.Client, pageID string) (string, error) {
	page, err := client.GetWikiPage(pageID)
	if err != nil {
		return "", err
	}
	return page.WikiID, nil
}
