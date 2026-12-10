// @author Seok Kyun. Choi.
// @since 2026-12-10

// Package block은 블록(페이지 본문) 명령이다.
package block

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/notion/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/pkg/notion"
)

// NewCommand는 block 명령이다.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "block", Short: "블록(페이지 본문)을 읽고 덧붙이고 고친다"}
	cmd.AddCommand(newGetCmd(), newChildrenCmd(), newAppendCmd(), newUpdateCmd(), newArchiveCmd(), newRestoreCmd())
	return cmd
}

func newGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get <블록ID>",
		Short: "블록 하나를 읽는다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *notion.Client) (any, *cliutil.Meta, error) {
				raw, err := c.GetBlock(ctx, args[0])
				return raw, nil, err
			})
		},
	}
}

func newChildrenCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "children <블록ID|페이지ID>",
		Short: "자식 블록(페이지 본문)을 읽는다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *notion.Client) (any, *cliutil.Meta, error) {
				return cliutil.FetchList(cmd, func(p notion.Page) (*notion.List, error) {
					return c.ListBlockChildren(ctx, args[0], p)
				})
			})
		},
	}
	cliutil.AddPageFlags(cmd)
	return cmd
}

func newAppendCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "append <블록ID|페이지ID>",
		Short: "끝에 블록을 덧붙인다 (--text 문단 또는 --children JSON)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			texts, _ := cmd.Flags().GetStringArray("text")
			childrenArg, _ := cmd.Flags().GetString("children")
			after, _ := cmd.Flags().GetString("after")
			if (len(texts) == 0) == (childrenArg == "") {
				return &cliutil.ArgError{Err: errors.New("--text와 --children 중 하나만 주어야 합니다")}
			}
			var children []json.RawMessage
			if len(texts) > 0 {
				for _, t := range texts {
					b, _ := json.Marshal(map[string]any{
						"object":    "block",
						"type":      "paragraph",
						"paragraph": map[string]any{"rich_text": []json.RawMessage{cliutil.TextRich(t)}},
					})
					children = append(children, b)
				}
			} else {
				raw, err := cliutil.JSONArg("children", childrenArg, cmd.InOrStdin())
				if err != nil {
					return err
				}
				if json.Unmarshal(raw, &children) != nil {
					return &cliutil.ArgError{Err: errors.New("--children은 JSON 배열이어야 합니다")}
				}
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *notion.Client) (any, *cliutil.Meta, error) {
				l, err := c.AppendBlockChildren(ctx, args[0], children, after)
				if err != nil {
					return nil, nil, err
				}
				return cliutil.NewListData(l), cliutil.ListMeta(l), nil
			})
		},
	}
	cmd.Flags().StringArray("text", nil, "문단 한 개의 글 (반복 가능, 문단 블록으로 만든다)")
	cmd.Flags().String("children", "", "블록 JSON 배열 (@파일·- 표준 입력 가능)")
	cmd.Flags().String("after", "", "이 블록 ID 뒤에 넣는다 (기본: 맨 끝)")
	return cmd
}

func newUpdateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update <블록ID>",
		Short: "블록 내용을 고친다 (--content JSON 또는 --text)",
		Long: `--content는 블록 타입 키가 있는 JSON 객체다(예: {"paragraph":{"rich_text":[…]}}).
--text는 기존 블록 타입을 --type으로 알려 주면 그 타입의 rich_text를 이 글 하나로 바꾼다.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			contentArg, _ := cmd.Flags().GetString("content")
			text, _ := cmd.Flags().GetString("text")
			typ, _ := cmd.Flags().GetString("type")
			if (contentArg == "") == (text == "") {
				return &cliutil.ArgError{Err: errors.New("--content와 --text 중 하나만 주어야 합니다")}
			}
			var body map[string]any
			if contentArg != "" {
				var err error
				if body, err = cliutil.ObjectArg("content", contentArg, cmd.InOrStdin()); err != nil {
					return err
				}
				for _, k := range []string{"archived", "in_trash"} {
					if _, ok := body[k]; ok {
						return &cliutil.ArgError{Err: fmt.Errorf("--content에 %q를 넣을 수 없습니다 — block archive·block restore를 쓰세요(archive는 허용 목록)", k)}
					}
				}
			} else {
				if typ == "" {
					return &cliutil.ArgError{Err: errors.New("--text는 --type(블록 타입, 예: paragraph)이 필요합니다")}
				}
				body = map[string]any{typ: map[string]any{"rich_text": []json.RawMessage{cliutil.TextRich(text)}}}
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *notion.Client) (any, *cliutil.Meta, error) {
				raw, err := c.UpdateBlock(ctx, args[0], body)
				return raw, nil, err
			})
		},
	}
	cmd.Flags().String("content", "", "블록 타입 키가 있는 JSON 객체 (@파일·- 가능)")
	cmd.Flags().String("text", "", "rich_text를 이 글 하나로 바꾼다 (--type 필요)")
	cmd.Flags().String("type", "", "--text를 넣을 블록 타입 (paragraph·heading_1·to_do …)")
	return cmd
}

func newArchiveCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "archive <블록ID>",
		Short: "블록을 보관(삭제 성격)한다 — 허용 목록이 있어야 한다",
		Long:  `블록을 보관한다(block restore로 되돌릴 수 있지만 삭제 성격이라 기본으로 막혀 있다). 허용하려면 사람이 ~/.config/hive-cli/allow.yaml의 notion-cli에 "block archive"를 넣는다.`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cliutil.Guard(cmd, "보관한 블록은 휴지통으로 가고 삭제 성격입니다"); err != nil {
				return err
			}
			if err := cliutil.Confirm(cmd, "블록 "+args[0]); err != nil {
				return err
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *notion.Client) (any, *cliutil.Meta, error) {
				raw, err := c.UpdateBlock(ctx, args[0], map[string]any{"archived": true})
				return raw, nil, err
			})
		},
	}
	cliutil.AddYesFlag(cmd)
	return cmd
}

func newRestoreCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "restore <블록ID>",
		Short: "보관한 블록을 되살린다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *notion.Client) (any, *cliutil.Meta, error) {
				raw, err := c.UpdateBlock(ctx, args[0], map[string]any{"archived": false})
				return raw, nil, err
			})
		},
	}
}
