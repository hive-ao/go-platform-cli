// @author Seok Kyun. Choi.
// @since 2026-12-10

// Package database는 데이터베이스 명령이다.
package database

import (
	"context"
	"encoding/json"
	"errors"
	"sort"
	"strings"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/notion/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/notion/internal/cli/page"
	"github.com/hive-ao/go-platform-cli/pkg/notion"
)

// NewCommand는 database 명령이다.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "database", Aliases: []string{"db"}, Short: "데이터베이스를 읽고 질의하고 행을 만든다"}
	cmd.AddCommand(newGetCmd(), newQueryCmd(), newAddRowCmd(), newCreateCmd(), newUpdateCmd(), newArchiveCmd(), newRestoreCmd())
	return cmd
}

func flagStr(cmd *cobra.Command, name string) string {
	v, _ := cmd.Flags().GetString(name)
	return v
}

func newGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get <데이터베이스ID>",
		Short: "데이터베이스와 속성 스키마를 읽는다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *notion.Client) (any, *cliutil.Meta, error) {
				raw, err := c.GetDatabase(ctx, args[0])
				return raw, nil, err
			})
		},
	}
}

func newQueryCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "query <데이터베이스ID>",
		Short: "행(페이지)을 필터·정렬로 읽는다",
		Long:  `--filter·--sorts는 Notion API의 filter·sorts JSON 그대로다. 질의는 POST지만 읽기라 허용 목록 없이 쓸 수 있다.`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			in := cmd.InOrStdin()
			filter, err := cliutil.JSONArg("filter", flagStr(cmd, "filter"), in)
			if err != nil {
				return err
			}
			sorts, err := cliutil.JSONArg("sorts", flagStr(cmd, "sorts"), in)
			if err != nil {
				return err
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *notion.Client) (any, *cliutil.Meta, error) {
				return cliutil.FetchList(cmd, func(p notion.Page) (*notion.List, error) {
					return c.QueryDatabase(ctx, args[0], notion.QueryOptions{Filter: filter, Sorts: sorts, Page: p})
				})
			})
		},
	}
	cmd.Flags().String("filter", "", "filter JSON 객체 (@파일·- 가능)")
	cmd.Flags().String("sorts", "", "sorts JSON 배열 (@파일·- 가능)")
	cliutil.AddPageFlags(cmd)
	return cmd
}

func newAddRowCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "add-row <데이터베이스ID>",
		Short: "행(페이지)을 만든다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			body, err := page.BuildCreateBody(cmd, "database_id", args[0], "Name")
			if err != nil {
				return err
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *notion.Client) (any, *cliutil.Meta, error) {
				raw, err := c.CreatePage(ctx, body)
				return raw, nil, err
			})
		},
	}
	page.AddCreateFlags(cmd)
	return cmd
}

func newCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create",
		Short: "페이지 아래에 데이터베이스를 만든다",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			parent := flagStr(cmd, "parent-page")
			if parent == "" {
				return &cliutil.ArgError{Err: errors.New("--parent-page가 필요합니다")}
			}
			props, err := cliutil.ObjectArg("properties", flagStr(cmd, "properties"), cmd.InOrStdin())
			if err != nil {
				return err
			}
			if props == nil {
				props = map[string]any{"Name": map[string]any{"title": map[string]any{}}}
			}
			body := map[string]any{
				"parent":     map[string]any{"type": "page_id", "page_id": parent},
				"properties": props,
			}
			if t := flagStr(cmd, "title"); t != "" {
				body["title"] = []json.RawMessage{cliutil.TextRich(t)}
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *notion.Client) (any, *cliutil.Meta, error) {
				raw, err := c.CreateDatabase(ctx, body)
				return raw, nil, err
			})
		},
	}
	cmd.Flags().String("parent-page", "", "부모 페이지 ID")
	cmd.Flags().String("title", "", "데이터베이스 제목")
	cmd.Flags().String("properties", "", "속성 스키마 JSON 객체 (기본: 제목 속성 Name 하나)")
	return cmd
}

func newUpdateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update <데이터베이스ID>",
		Short: "데이터베이스 제목·설명·속성 스키마를 고친다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			body := map[string]any{}
			if t := flagStr(cmd, "title"); t != "" {
				body["title"] = []json.RawMessage{cliutil.TextRich(t)}
			}
			if d := flagStr(cmd, "description"); d != "" {
				body["description"] = []json.RawMessage{cliutil.TextRich(d)}
			}
			props, err := cliutil.ObjectArg("properties", flagStr(cmd, "properties"), cmd.InOrStdin())
			if err != nil {
				return err
			}
			if props != nil {
				body["properties"] = props
			}
			if len(body) == 0 {
				return &cliutil.ArgError{Err: errors.New("--title·--description·--properties 중 하나가 필요합니다")}
			}
			removed := nullProperties(props)
			if len(removed) > 0 {
				if err := cliutil.Guard(cmd, "속성 "+strings.Join(removed, "·")+"을(를) 지우면 그 칸의 모든 값이 사라집니다", "remove-property"); err != nil {
					return err
				}
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *notion.Client) (any, *cliutil.Meta, error) {
				var changes schemaChanges
				if len(removed) < len(props) {
					// null이 아닌 항목이 있으면 지금 스키마와 견줘 형 바꾸기·선택지 빼기를 찾는다.
					current, err := c.GetDatabase(ctx, args[0])
					if err != nil {
						return nil, nil, err
					}
					if changes, err = diffSchema(current, props); err != nil {
						return nil, nil, err
					}
					if err := guardChanges(cmd, changes); err != nil {
						return nil, nil, err
					}
				}
				if len(removed) > 0 {
					if err := cliutil.ConfirmAction(cmd, "속성 "+strings.Join(removed, "·")+"을(를) 지웁니다 (그 칸의 모든 값이 사라집니다)"); err != nil {
						return nil, nil, err
					}
				}
				if err := confirmChanges(cmd, changes); err != nil {
					return nil, nil, err
				}
				raw, err := c.UpdateDatabase(ctx, args[0], body)
				return raw, nil, err
			})
		},
	}
	cmd.Flags().String("title", "", "새 제목")
	cmd.Flags().String("description", "", "새 설명")
	cmd.Flags().String("properties", "", "속성 스키마 변경 JSON 객체. 되돌릴 수 없는 변경은 기본으로 막힌다 — 속성을 null로 두기(허용 목록 \"database update --remove-property\"), 속성의 형 바꾸기(\"database update --change-type\"), 지금 선택지 빼기(\"database update --remove-option\"). select·multi_select·status의 options는 남길 선택지 전체라서 선택지를 더할 때도 지금 목록을 모두 담는다")
	cliutil.AddYesFlag(cmd)
	return cmd
}

func newArchiveCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "archive <데이터베이스ID>",
		Short: "데이터베이스를 보관(삭제 성격)한다 — 허용 목록이 있어야 한다",
		Long:  `데이터베이스를 보관한다(database restore로 되돌릴 수 있지만 삭제 성격이라 기본으로 막혀 있다). 허용하려면 사람이 ~/.config/hive-cli/allow.yaml의 notion-cli에 "database archive"를 넣는다.`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cliutil.Guard(cmd, "보관한 데이터베이스는 휴지통으로 가고 삭제 성격입니다"); err != nil {
				return err
			}
			if err := cliutil.Confirm(cmd, "데이터베이스 "+args[0]); err != nil {
				return err
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *notion.Client) (any, *cliutil.Meta, error) {
				raw, err := c.UpdateDatabase(ctx, args[0], map[string]any{"archived": true})
				return raw, nil, err
			})
		},
	}
	cliutil.AddYesFlag(cmd)
	return cmd
}

func newRestoreCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "restore <데이터베이스ID>",
		Short: "보관한 데이터베이스를 되살린다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *notion.Client) (any, *cliutil.Meta, error) {
				raw, err := c.UpdateDatabase(ctx, args[0], map[string]any{"archived": false})
				return raw, nil, err
			})
		},
	}
}

// nullProperties는 값이 null인 최상위 속성 이름(정렬)이다 — Notion은 그 속성을 지운다.
func nullProperties(props map[string]any) []string {
	var out []string
	for k, v := range props {
		if v == nil {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

// guardChanges는 형 바꾸기·선택지 빼기가 있으면 허용 목록을 본다. 하나라도 막히면 그 오류다 —
// 사람에게 묻는 확인(confirmChanges)은 모든 문이 열린 뒤에 한다.
func guardChanges(cmd *cobra.Command, ch schemaChanges) error {
	if len(ch.Types) > 0 {
		if err := cliutil.Guard(cmd, "속성의 형을 바꾸면 기존 값을 읽지 못하게 될 수 있습니다 ("+describeTypes(ch.Types)+")", "change-type"); err != nil {
			return err
		}
	}
	if len(ch.Options) > 0 {
		if err := cliutil.Guard(cmd, "선택지를 빼면 그 선택지가 사라집니다 ("+describeOptions(ch.Options)+")", "remove-option"); err != nil {
			return err
		}
	}
	return nil
}

// confirmChanges는 열린 형 바꾸기·선택지 빼기를 터미널에서 한 번 더 묻는다(--yes·--agent면 생략).
func confirmChanges(cmd *cobra.Command, ch schemaChanges) error {
	if len(ch.Types) > 0 {
		if err := cliutil.ConfirmAction(cmd, "속성의 형을 바꿉니다: "+describeTypes(ch.Types)+" (기존 값을 읽지 못하게 될 수 있습니다)"); err != nil {
			return err
		}
	}
	if len(ch.Options) > 0 {
		if err := cliutil.ConfirmAction(cmd, "선택지를 뺍니다: "+describeOptions(ch.Options)); err != nil {
			return err
		}
	}
	return nil
}

func describeTypes(ts []typeChange) string {
	parts := make([]string, len(ts))
	for i, t := range ts {
		parts[i] = t.Property + ": " + t.From + " → " + t.To
	}
	return strings.Join(parts, ", ")
}

func describeOptions(rs []optionRemoval) string {
	parts := make([]string, len(rs))
	for i, o := range rs {
		parts[i] = o.Property + ": " + strings.Join(o.Options, "·")
	}
	return strings.Join(parts, ", ")
}
