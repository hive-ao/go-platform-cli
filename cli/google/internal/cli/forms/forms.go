// @author Seok Kyun. Choi.
// @since 2026-12-23
package forms

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/google/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/pkg/google"
)

// NewCommand는 `forms` 명령이다.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "forms", Short: "구글 설문지 — 보기·응답 읽기·만들기"}
	cmd.AddCommand(newView(), newResponses(), newCreate())
	return cmd
}

func formView(f *google.Form) any {
	return cliutil.View(f, "ID", f.ID, "TITLE", f.Info.Title, "DESCRIPTION", f.Info.Description, "RESPONDER_URI", f.ResponderURI, "ITEMS", strconv.Itoa(len(f.Items)))
}

func newView() *cobra.Command {
	return &cobra.Command{
		Use: "view <ID>", Short: "설문지의 제목과 질문 (질문은 --json으로)", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				f, err := c.GetForm(ctx, args[0])
				if err != nil {
					return nil, nil, err
				}
				return formView(f), nil, nil
			})
		},
	}
}

func newResponses() *cobra.Command {
	var page string
	var max int
	cmd := &cobra.Command{
		Use: "responses <ID>", Short: "응답 목록", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				l, err := c.ListFormResponses(ctx, args[0], max, page)
				if err != nil {
					return nil, nil, err
				}
				rows := make([][]string, len(l.Responses))
				for i, r := range l.Responses {
					answers, _ := json.Marshal(r.Answers)
					rows[i] = []string{r.ID, r.Submitted, r.Email, cliutil.Cell(string(answers), 80)}
				}
				return cliutil.ListPage("responses", l.Responses, l.NextPageToken, []string{"ID", "SUBMITTED", "EMAIL", "ANSWERS"}, rows),
					&cliutil.Meta{Total: len(l.Responses), Truncated: l.NextPageToken != ""}, nil
			})
		},
	}
	cmd.Flags().IntVar(&max, "max", 25, "가져올 최대 개수")
	cmd.Flags().StringVar(&page, "page-token", "", "다음 쪽 토큰")
	return cmd
}

func newCreate() *cobra.Command {
	var title, document, description string
	cmd := &cobra.Command{
		Use: "create --title <제목>", Short: "설문지를 만든다 (질문은 api --api forms로 더한다)", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if title == "" {
				return cliutil.Args("--title이 필요합니다")
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				f, err := c.CreateForm(ctx, title, document)
				if err != nil {
					return nil, nil, err
				}
				if description != "" {
					if err := c.SetFormDescription(ctx, f.ID, description); err != nil {
						return nil, nil, fmt.Errorf("설문지 %s는 만들었지만 설명을 넣지 못했습니다: %w", f.ID, err)
					}
					f.Info.Description = description
				}
				return formView(f), nil, nil
			})
		},
	}
	cmd.Flags().StringVar(&title, "title", "", "응답자에게 보이는 제목")
	cmd.Flags().StringVar(&document, "document-title", "", "드라이브의 파일 이름")
	cmd.Flags().StringVar(&description, "description", "", "설명")
	return cmd
}
