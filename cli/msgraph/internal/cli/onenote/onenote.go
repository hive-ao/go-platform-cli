// @author Seok Kyun. Choi.
// @since 2026-12-10

// Package onenote is the `onenote` command: notebooks, sections and pages.
// There is no delete.
package onenote

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/msgraph/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/pkg/msgraph"
)

// NewCommand returns the `onenote` command.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "onenote", Short: "OneNote — 전자 필기장·섹션·페이지 (삭제는 제공하지 않는다)"}
	cmd.AddCommand(newNotebooksCmd(), newNotebookCmd(), newSectionsCmd(), newSectionCmd(), newPagesCmd(), newPageCmd())
	return cmd
}

func newNotebooksCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use: "notebooks", Short: "전자 필기장을 나열한다", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			limit, _ := cmd.Flags().GetInt("limit")
			return cliutil.Run(cmd, func(ctx context.Context, c *msgraph.Client) (any, *cliutil.Meta, error) {
				items, err := c.ListNotebooks(ctx, limit)
				if err != nil {
					return nil, nil, err
				}
				return cliutil.ListOf("notebooks", items, []cliutil.Col{
					{Head: "ID", Path: "id", Width: 24}, {Head: "NAME", Path: "displayName"}, {Head: "MODIFIED", Path: "lastModifiedDateTime"}}), &cliutil.Meta{Total: len(items)}, nil
			})
		},
	}
	cmd.Flags().Int("limit", 50, "최대 개수")
	return cmd
}

func newNotebookCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "notebook", Short: "전자 필기장을 만든다"}
	cmd.AddCommand(&cobra.Command{
		Use: "create <이름>", Short: "전자 필기장을 만든다", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *msgraph.Client) (any, *cliutil.Meta, error) {
				o, err := c.CreateNotebook(ctx, args[0])
				if err != nil {
					return nil, nil, err
				}
				return cliutil.ViewOf(o, cliutil.Col{Head: "ID", Path: "id"}, cliutil.Col{Head: "NAME", Path: "displayName"}), nil, nil
			})
		},
	})
	return cmd
}

func newSectionsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use: "sections", Short: "섹션을 나열한다 (--notebook으로 한 필기장만)", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			nb, _ := cmd.Flags().GetString("notebook")
			limit, _ := cmd.Flags().GetInt("limit")
			return cliutil.Run(cmd, func(ctx context.Context, c *msgraph.Client) (any, *cliutil.Meta, error) {
				items, err := c.ListSections(ctx, nb, limit)
				if err != nil {
					return nil, nil, err
				}
				return cliutil.ListOf("sections", items, []cliutil.Col{
					{Head: "ID", Path: "id", Width: 24}, {Head: "NAME", Path: "displayName"}, {Head: "MODIFIED", Path: "lastModifiedDateTime"}}), &cliutil.Meta{Total: len(items)}, nil
			})
		},
	}
	cmd.Flags().String("notebook", "", "전자 필기장 ID")
	cmd.Flags().Int("limit", 50, "최대 개수")
	return cmd
}

func newSectionCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "section", Short: "섹션을 만든다"}
	cmd.AddCommand(&cobra.Command{
		Use: "create <필기장ID> <이름>", Short: "섹션을 만든다", Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *msgraph.Client) (any, *cliutil.Meta, error) {
				o, err := c.CreateSection(ctx, args[0], args[1])
				if err != nil {
					return nil, nil, err
				}
				return cliutil.ViewOf(o, cliutil.Col{Head: "ID", Path: "id"}, cliutil.Col{Head: "NAME", Path: "displayName"}), nil, nil
			})
		},
	})
	return cmd
}

func newPagesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use: "pages", Short: "페이지를 최신순으로 나열한다 (--section으로 한 섹션만)", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			sec, _ := cmd.Flags().GetString("section")
			limit, _ := cmd.Flags().GetInt("limit")
			return cliutil.Run(cmd, func(ctx context.Context, c *msgraph.Client) (any, *cliutil.Meta, error) {
				items, err := c.ListPages(ctx, sec, limit)
				if err != nil {
					return nil, nil, err
				}
				return cliutil.ListOf("pages", items, []cliutil.Col{
					{Head: "ID", Path: "id", Width: 24}, {Head: "TITLE", Path: "title", Width: 50}, {Head: "CREATED", Path: "createdDateTime"}}), &cliutil.Meta{Total: len(items)}, nil
			})
		},
	}
	cmd.Flags().String("section", "", "섹션 ID")
	cmd.Flags().Int("limit", 25, "최대 개수")
	return cmd
}

func newPageCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "page", Short: "페이지를 읽고 만들고 덧붙인다"}

	view := &cobra.Command{
		Use: "view <페이지ID>", Short: "페이지 내용을 HTML로 읽는다", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *msgraph.Client) (any, *cliutil.Meta, error) {
				meta, err := c.GetPage(ctx, args[0])
				if err != nil {
					return nil, nil, err
				}
				html, err := c.GetPageContent(ctx, args[0])
				if err != nil {
					return nil, nil, err
				}
				obj := msgraph.Object{"page": meta, "html": html}
				return cliutil.View(obj, "ID", args[0], "TITLE", cliutil.Get(meta, "title"), "HTML", html), nil, nil
			})
		},
	}

	create := &cobra.Command{
		Use: "create <섹션ID>", Short: "섹션에 페이지를 만든다", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			title, _ := cmd.Flags().GetString("title")
			if title == "" {
				return cliutil.Args("--title이 필요합니다")
			}
			body, err := pageBody(cmd)
			if err != nil {
				return err
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *msgraph.Client) (any, *cliutil.Meta, error) {
				o, err := c.CreatePage(ctx, args[0], title, body)
				if err != nil {
					return nil, nil, err
				}
				return cliutil.ViewOf(o, cliutil.Col{Head: "ID", Path: "id"}, cliutil.Col{Head: "TITLE", Path: "title"}, cliutil.Col{Head: "WEB", Path: "links.oneNoteWebUrl.href"}), nil, nil
			})
		},
	}
	create.Flags().String("title", "", "제목 (필수)")
	addBodyFlags(create)

	appendCmd := &cobra.Command{
		Use: "append <페이지ID>", Short: "페이지 끝에 내용을 덧붙인다 (기존 내용은 그대로)", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			body, err := pageBody(cmd)
			if err != nil {
				return err
			}
			if body == "" {
				return cliutil.Args("--body 또는 --body-file이 필요합니다")
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *msgraph.Client) (any, *cliutil.Meta, error) {
				if err := c.AppendToPage(ctx, args[0], body); err != nil {
					return nil, nil, err
				}
				return cliutil.Done("page append", "id", args[0]), nil, nil
			})
		},
	}
	addBodyFlags(appendCmd)
	cmd.AddCommand(view, create, appendCmd)
	return cmd
}

func addBodyFlags(cmd *cobra.Command) {
	cmd.Flags().String("body", "", "내용 (기본은 일반 글, --html이면 HTML)")
	cmd.Flags().String("body-file", "", "내용을 읽을 파일 (-면 표준 입력)")
	cmd.Flags().Bool("html", false, "내용이 HTML")
}

// pageBody returns the body as HTML: plain text is wrapped and escaped.
func pageBody(cmd *cobra.Command) (string, error) {
	body, err := cliutil.ReadBody(cmd, cmd.InOrStdin())
	if err != nil || body == "" {
		return "", err
	}
	if h, _ := cmd.Flags().GetBool("html"); h {
		return body, nil
	}
	return "<p>" + escape(body) + "</p>", nil
}

func escape(s string) string {
	r := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '&':
			r = append(r, "&amp;"...)
		case '<':
			r = append(r, "&lt;"...)
		case '>':
			r = append(r, "&gt;"...)
		case '\n':
			r = append(r, "<br/>"...)
		default:
			r = append(r, s[i])
		}
	}
	return string(r)
}
