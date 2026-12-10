// @author Seok Kyun. Choi.
// @since 2026-12-10

// Package page는 페이지 명령이다.
package page

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/notion/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/pkg/notion"
)

// NewCommand는 page 명령이다.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "page", Short: "페이지를 읽고 만들고 속성을 고친다"}
	cmd.AddCommand(newGetCmd(), newCreateCmd(), newUpdateCmd(), newPropertyCmd(), newArchiveCmd(), newRestoreCmd())
	return cmd
}

func newGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get <페이지ID>",
		Short: "페이지와 속성을 읽는다 (본문 블록은 block children)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *notion.Client) (any, *cliutil.Meta, error) {
				raw, err := c.GetPage(ctx, args[0])
				return raw, nil, err
			})
		},
	}
}

// BuildCreateBody는 page create·database add-row가 함께 쓰는 본문 만들기다.
// parentKey는 "page_id"·"database_id", titleProp은 --title을 넣을 제목 속성 이름이다.
func BuildCreateBody(cmd *cobra.Command, parentKey, parentID, titleProp string) (map[string]any, error) {
	in := cmd.InOrStdin()
	props, err := cliutil.ObjectArg("properties", flagStr(cmd, "properties"), in)
	if err != nil {
		return nil, err
	}
	if props == nil {
		props = map[string]any{}
	}
	if title := flagStr(cmd, "title"); title != "" {
		if tp := flagStr(cmd, "title-property"); tp != "" {
			titleProp = tp
		}
		props[titleProp] = map[string]any{"title": []json.RawMessage{cliutil.TextRich(title)}}
	}
	if len(props) == 0 {
		return nil, &cliutil.ArgError{Err: errors.New("--title 또는 --properties가 필요합니다")}
	}
	body := map[string]any{
		"parent":     map[string]any{parentKey: parentID},
		"properties": props,
	}
	if raw, err := cliutil.JSONArg("children", flagStr(cmd, "children"), in); err != nil {
		return nil, err
	} else if raw != nil {
		var arr []json.RawMessage
		if json.Unmarshal(raw, &arr) != nil {
			return nil, &cliutil.ArgError{Err: errors.New("--children은 JSON 배열이어야 합니다")}
		}
		body["children"] = arr
	}
	return body, nil
}

// AddCreateFlags는 BuildCreateBody가 읽는 플래그를 등록한다.
func AddCreateFlags(cmd *cobra.Command) {
	cmd.Flags().String("title", "", "제목 (제목 속성에 넣는다)")
	cmd.Flags().String("title-property", "", "제목 속성 이름 (기본: 페이지 아래는 title, 데이터베이스 행은 Name)")
	cmd.Flags().String("properties", "", "속성 JSON 객체 (@파일·- 표준 입력 가능)")
	cmd.Flags().String("children", "", "본문 블록 JSON 배열 (@파일·- 표준 입력 가능)")
}

func flagStr(cmd *cobra.Command, name string) string {
	v, _ := cmd.Flags().GetString(name)
	return v
}

func newCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create",
		Short: "페이지를 만든다 (--parent-page 아래, 또는 --parent-database의 행)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			pp, pd := flagStr(cmd, "parent-page"), flagStr(cmd, "parent-database")
			if (pp == "") == (pd == "") {
				return &cliutil.ArgError{Err: errors.New("--parent-page와 --parent-database 중 하나만 주어야 합니다")}
			}
			key, id, tp := "page_id", pp, "title"
			if pd != "" {
				key, id, tp = "database_id", pd, "Name"
			}
			body, err := BuildCreateBody(cmd, key, id, tp)
			if err != nil {
				return err
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *notion.Client) (any, *cliutil.Meta, error) {
				raw, err := c.CreatePage(ctx, body)
				return raw, nil, err
			})
		},
	}
	cmd.Flags().String("parent-page", "", "부모 페이지 ID")
	cmd.Flags().String("parent-database", "", "부모 데이터베이스 ID (행으로 만든다)")
	AddCreateFlags(cmd)
	return cmd
}

func newUpdateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update <페이지ID>",
		Short: "페이지 속성·제목을 고친다 (보관은 page archive)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			props, err := cliutil.ObjectArg("properties", flagStr(cmd, "properties"), cmd.InOrStdin())
			if err != nil {
				return err
			}
			if props == nil {
				props = map[string]any{}
			}
			if title := flagStr(cmd, "title"); title != "" {
				tp := flagStr(cmd, "title-property")
				if tp == "" {
					tp = "title"
				}
				props[tp] = map[string]any{"title": []json.RawMessage{cliutil.TextRich(title)}}
			}
			if len(props) == 0 {
				return &cliutil.ArgError{Err: errors.New("--title 또는 --properties가 필요합니다")}
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *notion.Client) (any, *cliutil.Meta, error) {
				raw, err := c.UpdatePage(ctx, args[0], map[string]any{"properties": props})
				return raw, nil, err
			})
		},
	}
	cmd.Flags().String("title", "", "새 제목")
	cmd.Flags().String("title-property", "", "제목 속성 이름 (기본 title — 데이터베이스 행은 그 DB의 제목 속성 이름)")
	cmd.Flags().String("properties", "", "고칠 속성 JSON 객체 (@파일·- 표준 입력 가능)")
	return cmd
}

func newPropertyCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "property <페이지ID> <속성ID>",
		Short: "속성 하나의 전체 값을 읽는다 (관계·롤업·긴 제목)",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			limit, _ := cmd.Flags().GetInt("limit")
			cursor, _ := cmd.Flags().GetString("cursor")
			return cliutil.Run(cmd, func(ctx context.Context, c *notion.Client) (any, *cliutil.Meta, error) {
				raw, err := c.GetPageProperty(ctx, args[0], args[1], notion.Page{Cursor: cursor, Size: limit})
				return raw, nil, err
			})
		},
	}
	cmd.Flags().Int("limit", 0, "한 번에 받을 개수 (0이면 서버 기본)")
	cmd.Flags().String("cursor", "", "이어 받을 위치")
	return cmd
}

func newArchiveCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "archive <페이지ID>",
		Short: "페이지를 보관(휴지통)한다 — 허용 목록이 있어야 한다",
		Long:  `페이지를 보관한다(노션 휴지통으로 가며 page restore로 되돌릴 수 있지만 삭제 성격이라 기본으로 막혀 있다). 허용하려면 사람이 ~/.config/hive-cli/allow.yaml의 notion-cli에 "page archive"를 넣는다.`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cliutil.Guard(cmd, "보관한 페이지는 휴지통으로 가고 삭제 성격입니다"); err != nil {
				return err
			}
			if err := cliutil.Confirm(cmd, "페이지 "+args[0]); err != nil {
				return err
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *notion.Client) (any, *cliutil.Meta, error) {
				raw, err := c.UpdatePage(ctx, args[0], map[string]any{"archived": true})
				return raw, nil, err
			})
		},
	}
	cliutil.AddYesFlag(cmd)
	return cmd
}

func newRestoreCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "restore <페이지ID>",
		Short: "보관한 페이지를 되살린다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *notion.Client) (any, *cliutil.Meta, error) {
				raw, err := c.UpdatePage(ctx, args[0], map[string]any{"archived": false})
				return raw, nil, err
			})
		},
	}
}
