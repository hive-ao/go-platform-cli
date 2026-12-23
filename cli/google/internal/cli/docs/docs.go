// @author Seok Kyun. Choi.
// @since 2026-12-23
package docs

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/google/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/pkg/google"
)

// NewCommand는 `docs` 명령이다.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "docs", Short: "구글 문서 — 읽기·만들기·글 넣기"}
	cmd.AddCommand(newView(), newCreate(), newAppend())
	return cmd
}

func newView() *cobra.Command {
	return &cobra.Command{
		Use: "view <문서 ID>", Short: "문서의 제목과 본문 글", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				d, err := c.GetDocument(ctx, args[0])
				if err != nil {
					return nil, nil, err
				}
				// 본문은 줄바꿈을 살려야 해서 표(View)의 한 줄 접기를 거치지 않는다.
				return cliutil.Table(d, []string{"FIELD", "VALUE"}, [][]string{{"ID", d.ID}, {"TITLE", d.Title}, {"TEXT", d.Text}}), nil, nil
			})
		},
	}
}

func newCreate() *cobra.Command {
	var title, text, file string
	cmd := &cobra.Command{
		Use: "create --title <제목>", Short: "문서를 만든다 (--text로 첫 글)", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			body, err := cliutil.ReadText(cmd, text, file, "text", "text-file")
			if err != nil {
				return err
			}
			if title == "" {
				return cliutil.Args("--title이 필요합니다")
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				d, err := c.CreateDocument(ctx, title)
				if err != nil {
					return nil, nil, err
				}
				if body != "" {
					if err := c.InsertText(ctx, d.ID, body, "", 0); err != nil {
						return nil, nil, fmt.Errorf("문서 %s는 만들었지만 글을 넣지 못했습니다: %w", d.ID, err)
					}
					d.Text = body
				}
				return cliutil.View(d, "ID", d.ID, "TITLE", d.Title), nil, nil
			})
		},
	}
	cmd.Flags().StringVar(&title, "title", "", "제목")
	cmd.Flags().StringVar(&text, "text", "", "본문 글")
	cmd.Flags().StringVar(&file, "text-file", "", "본문을 읽을 파일 (-면 표준 입력)")
	return cmd
}

func newAppend() *cobra.Command {
	var text, file, tab string
	var index int
	cmd := &cobra.Command{
		Use: "append <문서 ID> --text <글>", Short: "문서에 글을 넣는다 (기본은 본문 끝)", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			body, err := cliutil.ReadText(cmd, text, file, "text", "text-file")
			if err != nil {
				return err
			}
			if body == "" {
				return cliutil.Args("--text나 --text-file이 필요합니다")
			}
			if index < 0 {
				return cliutil.Args("--index는 1 이상입니다")
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				if err := c.InsertText(ctx, args[0], body, tab, index); err != nil {
					return nil, nil, err
				}
				return cliutil.Ack("inserted", args[0]), nil, nil
			})
		},
	}
	cmd.Flags().StringVar(&text, "text", "", "넣을 글 (줄을 바꾸려면 글 앞에 줄바꿈을 넣는다)")
	cmd.Flags().StringVar(&file, "text-file", "", "글을 읽을 파일 (-면 표준 입력)")
	cmd.Flags().StringVar(&tab, "tab", "", "넣을 탭 ID (기본 첫 탭)")
	cmd.Flags().IntVar(&index, "index", 0, "넣을 위치 (본문 처음은 1, 비우면 끝)")
	return cmd
}
