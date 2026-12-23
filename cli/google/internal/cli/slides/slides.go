// @author Seok Kyun. Choi.
// @since 2026-12-23
package slides

import (
	"context"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/google/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/pkg/google"
)

// NewCommand는 `slides` 명령이다.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "slides", Short: "구글 프레젠테이션 — 읽기·만들기·글 바꾸기"}
	cmd.AddCommand(newView(), newCreate(), newReplace())
	return cmd
}

func newView() *cobra.Command {
	return &cobra.Command{
		Use: "view <ID>", Short: "제목과 슬라이드별 글", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				p, err := c.GetPresentation(ctx, args[0])
				if err != nil {
					return nil, nil, err
				}
				rows := make([][]string, len(p.Slides))
				for i, s := range p.Slides {
					rows[i] = []string{strconv.Itoa(i + 1), s.ID, cliutil.Cell(s.Text, 100)}
				}
				return cliutil.Table(p, []string{"NO", "ID", "TEXT"}, rows), &cliutil.Meta{Total: len(p.Slides)}, nil
			})
		},
	}
}

func newCreate() *cobra.Command {
	var title string
	cmd := &cobra.Command{
		Use: "create --title <제목>", Short: "프레젠테이션을 만든다", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if title == "" {
				return cliutil.Args("--title이 필요합니다")
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				p, err := c.CreatePresentation(ctx, title)
				if err != nil {
					return nil, nil, err
				}
				return cliutil.View(p, "ID", p.ID, "TITLE", p.Title), nil, nil
			})
		},
	}
	cmd.Flags().StringVar(&title, "title", "", "제목")
	return cmd
}

func newReplace() *cobra.Command {
	var find, replace string
	var matchCase bool
	cmd := &cobra.Command{
		Use: "replace <ID> --find <글> --replace <글>", Short: "모든 슬라이드에서 글을 바꾼다", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if find == "" || !cmd.Flags().Changed("replace") {
				return cliutil.Args("--find와 --replace가 필요합니다")
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				n, err := c.ReplaceAllText(ctx, args[0], find, replace, matchCase)
				if err != nil {
					return nil, nil, err
				}
				res := struct {
					ID      string `json:"presentationId"`
					Changed int    `json:"occurrencesChanged"`
				}{args[0], n}
				return cliutil.View(res, "ID", res.ID, "CHANGED", strconv.Itoa(n)), nil, nil
			})
		},
	}
	cmd.Flags().StringVar(&find, "find", "", "찾을 글")
	cmd.Flags().StringVar(&replace, "replace", "", "바꿀 글 (빈 값이면 지운다)")
	cmd.Flags().BoolVar(&matchCase, "match-case", false, "대소문자를 가린다")
	return cmd
}
