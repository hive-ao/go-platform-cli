// @author Seok Kyun. Choi.
// @since 2026-12-23
package sheets

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/google/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/pkg/google"
)

// NewCommand는 `sheets` 명령이다.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "sheets", Short: "구글 스프레드시트 — 범위 읽기·쓰기·줄 더하기·만들기"}
	cmd.AddCommand(newView(), newCreate(), newRead(),
		newValues("write", "<ID> <범위>", "범위의 값을 덮어쓴다", (*google.Client).UpdateValues),
		newValues("append", "<ID> <범위>", "범위의 표 아래에 줄을 더한다", (*google.Client).AppendValues))
	return cmd
}

func view(s *google.Spreadsheet) any {
	rows := make([][]string, len(s.Sheets))
	for i, sh := range s.Sheets {
		p := sh.Properties
		rows[i] = []string{s.ID, s.Properties.Title, p.Title, strconv.Itoa(p.Grid.Rows), strconv.Itoa(p.Grid.Columns)}
	}
	return cliutil.Table(s, []string{"ID", "TITLE", "SHEET", "ROWS", "COLUMNS"}, rows)
}

func newView() *cobra.Command {
	return &cobra.Command{
		Use: "view <ID>", Short: "제목과 시트 목록", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				s, err := c.GetSpreadsheet(ctx, args[0])
				if err != nil {
					return nil, nil, err
				}
				return view(s), nil, nil
			})
		},
	}
}

func newCreate() *cobra.Command {
	var title string
	var names []string
	cmd := &cobra.Command{
		Use: "create --title <제목>", Short: "스프레드시트를 만든다", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if title == "" {
				return cliutil.Args("--title이 필요합니다")
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				s, err := c.CreateSpreadsheet(ctx, title, names)
				if err != nil {
					return nil, nil, err
				}
				return view(s), nil, nil
			})
		},
	}
	cmd.Flags().StringVar(&title, "title", "", "제목")
	cmd.Flags().StringArrayVar(&names, "sheet", nil, "시트 이름 (반복 가능)")
	return cmd
}

func newRead() *cobra.Command {
	var formulas bool
	cmd := &cobra.Command{
		Use: "read <ID> <범위>", Short: "범위의 값을 읽는다 (A1 표기: Sheet1!A1:C10, Sheet1)", Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				v, err := c.GetValues(ctx, args[0], args[1], formulas)
				if err != nil {
					return nil, nil, err
				}
				width := 0
				for _, r := range v.Values {
					width = max(width, len(r))
				}
				head := make([]string, width)
				for i := range head {
					head[i] = strconv.Itoa(i + 1)
				}
				rows := make([][]string, len(v.Values))
				for i, r := range v.Values {
					rows[i] = make([]string, width)
					for j, x := range r {
						rows[i][j] = fmt.Sprint(x)
					}
				}
				return cliutil.Table(v, head, rows), &cliutil.Meta{Total: len(v.Values)}, nil
			})
		},
	}
	cmd.Flags().BoolVar(&formulas, "formulas", false, "계산한 값 대신 수식을 읽는다")
	return cmd
}

// values는 --row(CSV 한 줄씩)나 --values-file(JSON 2차원 배열)에서 값을 읽는다.
func values(cmd *cobra.Command, lines []string, file string) ([][]any, error) {
	if (len(lines) > 0) == (file != "") {
		return nil, cliutil.Args("--row와 --values-file 중 하나만 주세요")
	}
	if file != "" {
		text, err := cliutil.ReadText(cmd, "", file, "row", "values-file")
		if err != nil {
			return nil, err
		}
		var out [][]any
		if err := json.Unmarshal([]byte(text), &out); err != nil || len(out) == 0 {
			return nil, cliutil.Args(`--values-file은 JSON 2차원 배열입니다 (예: [["a",1],["b",2]])`)
		}
		return out, nil
	}
	out := make([][]any, len(lines))
	for i, l := range lines {
		rec, err := csv.NewReader(strings.NewReader(l)).Read()
		if err != nil {
			return nil, cliutil.Args("--row를 CSV로 읽지 못했습니다: %q", l)
		}
		out[i] = make([]any, len(rec))
		for j, x := range rec {
			out[i][j] = x
		}
	}
	return out, nil
}

type writeFunc func(c *google.Client, ctx context.Context, id, rng string, v [][]any, parse bool) (*google.ValueUpdate, error)

func newValues(name, args, short string, write writeFunc) *cobra.Command {
	var lines []string
	var file string
	var parse bool
	cmd := &cobra.Command{
		Use: name + " " + args, Short: short, Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, a []string) error {
			v, err := values(cmd, lines, file)
			if err != nil {
				return err
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				u, err := write(c, ctx, a[0], a[1], v, parse)
				if err != nil {
					return nil, nil, err
				}
				return cliutil.View(u, "RANGE", u.UpdatedRange, "ROWS", strconv.Itoa(u.UpdatedRows), "CELLS", strconv.Itoa(u.UpdatedCells)), nil, nil
			})
		},
	}
	cmd.Flags().StringArrayVar(&lines, "row", nil, `한 줄의 값, 쉼표로 가른다 (반복 가능, 예: --row "이름,3")`)
	cmd.Flags().StringVar(&file, "values-file", "", "JSON 2차원 배열 파일 (-면 표준 입력)")
	cmd.Flags().BoolVar(&parse, "parse", false, "사람이 친 것처럼 해석한다(수식·숫자·날짜). 기본은 글자 그대로")
	return cmd
}
