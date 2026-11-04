// @author Seok Kyun. Choi.
// @since 2026-07-26
package commit

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/xanzy/go-gitlab"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
)

func newCommentCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "comment",
		Short: "커밋 댓글을 조회·작성한다",
	}
	cmd.AddCommand(newCommentListCmd(), newCommentCreateCmd())
	return cmd
}

type commentItem struct {
	Author string `json:"author" yaml:"author"`
	Note   string `json:"note" yaml:"note"`
}

type commentListResult []commentItem

func newCommentListResult(comments []*gitlab.CommitComment) commentListResult {
	results := make(commentListResult, len(comments))
	for i, c := range comments {
		results[i] = commentItem{Author: c.Author.Username, Note: c.Note}
	}
	return results
}

// Header implements output.Tabler.
func (l commentListResult) Header() []string { return []string{"AUTHOR", "NOTE"} }

// Rows implements output.Tabler.
func (l commentListResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{r.Author, r.Note}
	}
	return rows
}

func newCommentListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list <sha>",
		Short: "커밋 댓글 목록을 조회한다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, cfg, err := newClient(cmd)
			if err != nil {
				return err
			}
			project, err := cliutil.ProjectPath(cmd.Flags())
			if err != nil {
				return err
			}

			comments, err := api.GetCommitComments(client, project, args[0])
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newCommentListResult(comments), nil)
		},
	}
}

func newCommentCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create <sha> <body>",
		Short: "커밋 댓글을 작성한다. --path 지정 시 특정 라인에 인라인 댓글",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, cfg, err := newClient(cmd)
			if err != nil {
				return err
			}
			project, err := cliutil.ProjectPath(cmd.Flags())
			if err != nil {
				return err
			}

			flags := cmd.Flags()
			path, _ := flags.GetString("path")
			line, _ := flags.GetInt("line")
			lineType, _ := flags.GetString("line-type")

			comment, err := api.PostCommitComment(client, project, args[0], args[1], path, line, lineType)
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, commentItem{Author: comment.Author.Username, Note: comment.Note}, nil)
		},
	}

	cmd.Flags().String("path", "", "인라인 댓글을 남길 파일 경로 (생략 시 일반 댓글)")
	cmd.Flags().Int("line", 0, "인라인 댓글을 남길 라인 번호")
	cmd.Flags().String("line-type", "new", `"new" 또는 "old"`)

	return cmd
}

// String renders commentItem for human-mode output.
func (r commentItem) String() string {
	return fmt.Sprintf("Author: %s\nNote:   %s", r.Author, r.Note)
}
