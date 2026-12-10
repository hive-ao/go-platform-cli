// @author Seok Kyun. Choi.
// @since 2026-12-10
package keep

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/google/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/pkg/google"
)

// NewCommand는 `keep` 명령이다. 킵 API는 워크스페이스 계정에서만 되는 것으로 알려져 있다.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "keep",
		Short: "구글 킵 — 메모 (워크스페이스 계정 전용으로 알려져 있다)",
	}
	note := &cobra.Command{Use: "note", Short: "메모를 다룬다"}
	note.AddCommand(newList(), newView(), newCreate(), newAttachment(),
		cliutil.NewDelete(cliutil.DeleteSpec{
			Use: "delete <notes/ID>", Short: "메모를 지운다", Reason: "메모가 사라진다(킵 API에는 휴지통이 없다)", Prompt: "%s 메모를 지우시겠습니까?",
			API: google.Keep, Args: cobra.ExactArgs(1),
			Path: func(a []string) (string, error) { return google.NoteName(a[0]) },
		}))
	cmd.AddCommand(note)
	return cmd
}

func noteText(n *google.Note) string {
	if n.Body == nil {
		return ""
	}
	if n.Body.Text != nil {
		return n.Body.Text.Text
	}
	if n.Body.List != nil {
		var b strings.Builder
		for _, it := range n.Body.List.ListItems {
			mark := "[ ] "
			if it.Checked {
				mark = "[x] "
			}
			t := ""
			if it.Text != nil {
				t = it.Text.Text
			}
			b.WriteString(mark + t + "\n")
		}
		return b.String()
	}
	return ""
}

func newList() *cobra.Command {
	var filter, page string
	var max int
	cmd := &cobra.Command{
		Use: "list", Short: "메모 목록", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				l, err := c.ListNotes(ctx, filter, max, page)
				if err != nil {
					return nil, nil, err
				}
				rows := make([][]string, len(l.Notes))
				for i, n := range l.Notes {
					rows[i] = []string{n.Name, cliutil.Cell(n.Title, 40), cliutil.Cell(noteText(&n), 60), n.UpdateTime}
				}
				return cliutil.ListPage("notes", l.Notes, l.NextPageToken, []string{"NAME", "TITLE", "BODY", "UPDATED"}, rows), &cliutil.Meta{Total: len(l.Notes), Truncated: l.NextPageToken != ""}, nil
			})
		},
	}
	cmd.Flags().StringVar(&filter, "filter", "", `거르기 (예: "trashed = true", "create_time > \"2026-01-01T00:00:00Z\"")`)
	cmd.Flags().IntVar(&max, "max", 25, "가져올 최대 개수")
	cmd.Flags().StringVar(&page, "page-token", "", "다음 쪽 토큰")
	return cmd
}

func newView() *cobra.Command {
	return &cobra.Command{
		Use: "view <notes/ID>", Short: "메모 하나", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				n, err := c.GetNote(ctx, args[0])
				if err != nil {
					return nil, nil, err
				}
				return cliutil.View(n, "NAME", n.Name, "TITLE", n.Title, "UPDATED", n.UpdateTime, "TRASHED", fmt.Sprint(n.Trashed),
					"ATTACHMENTS", fmt.Sprint(len(n.Attachments)), "BODY", cliutil.Cell(noteText(n), 2000)), nil, nil
			})
		},
	}
}

func newCreate() *cobra.Command {
	var title, text, file string
	var items []string
	cmd := &cobra.Command{
		Use: "create", Short: "메모를 만든다 (본문 글 또는 --item 체크리스트)", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			body, err := cliutil.ReadText(cmd, text, file, "text", "text-file")
			if err != nil {
				return err
			}
			if title == "" && body == "" && len(items) == 0 {
				return cliutil.Args("--title, --text, --item 중 하나는 필요합니다")
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				n, err := c.CreateNote(ctx, title, body, items)
				if err != nil {
					if _, ok := err.(*google.APIError); !ok {
						return nil, nil, &cliutil.ArgError{Err: err}
					}
					return nil, nil, err
				}
				return cliutil.View(n, "NAME", n.Name, "TITLE", n.Title), nil, nil
			})
		},
	}
	cmd.Flags().StringVar(&title, "title", "", "제목")
	cmd.Flags().StringVar(&text, "text", "", "본문 글")
	cmd.Flags().StringVar(&file, "text-file", "", "본문을 읽을 파일 (-면 표준 입력)")
	cmd.Flags().StringArrayVar(&items, "item", nil, "체크리스트 한 줄 (반복 가능)")
	return cmd
}

func newAttachment() *cobra.Command {
	var out, mimeType string
	cmd := &cobra.Command{
		Use: "attachment <notes/ID/attachments/ID> --mime <형식> --output <파일>", Short: "메모 첨부를 내려받는다", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if out == "" || out == "-" || mimeType == "" {
				return cliutil.Args("--mime(note view의 attachments.mimeType 중 하나)과 --output <파일>이 필요합니다")
			}
			return cliutil.RunLong(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				rc, err := c.DownloadAttachment(ctx, args[0], mimeType)
				if err != nil {
					return nil, nil, err
				}
				defer rc.Close()
				f, err := os.OpenFile(out, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
				if err != nil {
					return nil, nil, fmt.Errorf("파일을 열 수 없습니다 (%s): %w", out, err)
				}
				defer f.Close()
				n, err := io.Copy(f, rc)
				if err != nil {
					return nil, nil, err
				}
				return cliutil.Ack("saved", fmt.Sprintf("%s (%d bytes)", out, n)), nil, nil
			})
		},
	}
	cmd.Flags().StringVarP(&out, "output", "o", "", "저장할 파일")
	cmd.Flags().StringVar(&mimeType, "mime", "", "내려받을 MIME 형식")
	return cmd
}
