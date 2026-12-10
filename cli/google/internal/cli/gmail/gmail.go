// @author Seok Kyun. Choi.
// @since 2026-12-10
package gmail

import (
	"context"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/google/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/pkg/google"
)

// NewCommand는 `gmail` 명령이다.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "gmail", Short: "지메일 — 메일·라벨·대화·초안·보내기"}
	cmd.AddCommand(newProfileCmd(), newLabelCmd(), newMessageCmd(), newThreadCmd(), newDraftCmd(), newSendCmd())
	return cmd
}

func newProfileCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "profile",
		Short: "내 사서함 주소와 메일·대화 수를 보여 준다",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				p, err := c.GmailProfile(ctx)
				if err != nil {
					return nil, nil, err
				}
				return cliutil.View(p, "EMAIL", p.EmailAddress, "MESSAGES", fmt.Sprint(p.MessagesTotal), "THREADS", fmt.Sprint(p.ThreadsTotal)), nil, nil
			})
		},
	}
}

// ---- 라벨 ----

func newLabelCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "label", Short: "라벨을 다룬다"}
	cmd.AddCommand(newLabelList(), newLabelView(), newLabelCreate(), newLabelUpdate(),
		cliutil.NewDelete(cliutil.DeleteSpec{
			Use: "delete <labelId>", Short: "라벨을 지운다", Reason: "라벨이 모든 메일에서 떨어진다", Prompt: "%s 라벨을 지우시겠습니까?",
			API: google.Gmail, Args: cobra.ExactArgs(1),
			Path: func(a []string) (string, error) { return "users/me/labels/" + cliutil.Esc(a[0]), nil },
		}))
	return cmd
}

func newLabelList() *cobra.Command {
	return &cobra.Command{
		Use: "list", Short: "라벨 목록", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				ls, err := c.ListLabels(ctx)
				if err != nil {
					return nil, nil, err
				}
				rows := make([][]string, len(ls))
				for i, l := range ls {
					rows[i] = []string{l.ID, l.Name, l.Type}
				}
				return cliutil.List("labels", ls, []string{"ID", "NAME", "TYPE"}, rows), &cliutil.Meta{Total: len(ls)}, nil
			})
		},
	}
}

func newLabelView() *cobra.Command {
	return &cobra.Command{
		Use: "view <labelId>", Short: "라벨 하나(메일·안 읽은 수 포함)", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				l, err := c.GetLabel(ctx, args[0])
				if err != nil {
					return nil, nil, err
				}
				return cliutil.View(l, "ID", l.ID, "NAME", l.Name, "TYPE", l.Type, "MESSAGES", fmt.Sprint(l.MessagesTotal),
					"UNREAD", fmt.Sprint(l.MessagesUnread), "THREADS", fmt.Sprint(l.ThreadsTotal)), nil, nil
			})
		},
	}
}

func newLabelCreate() *cobra.Command {
	cmd := &cobra.Command{
		Use: "create <이름>", Short: "라벨을 만든다", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				l, err := c.CreateLabel(ctx, google.Label{Name: args[0], LabelListVisibility: "labelShow", MessageListVisibility: "show"})
				if err != nil {
					return nil, nil, err
				}
				return cliutil.View(l, "ID", l.ID, "NAME", l.Name), nil, nil
			})
		},
	}
	return cmd
}

func newLabelUpdate() *cobra.Command {
	var name string
	cmd := &cobra.Command{
		Use: "update <labelId> --name <새 이름>", Short: "라벨 이름을 바꾼다", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if name == "" {
				return cliutil.Args("--name이 필요합니다")
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				l, err := c.UpdateLabel(ctx, args[0], google.Label{Name: name})
				if err != nil {
					return nil, nil, err
				}
				return cliutil.View(l, "ID", l.ID, "NAME", l.Name), nil, nil
			})
		},
	}
	cmd.Flags().StringVar(&name, "name", "", "새 이름")
	return cmd
}

// ---- 공통 ----

func listFlags(cmd *cobra.Command, o *google.ListOpts) {
	cmd.Flags().StringVarP(&o.Query, "query", "q", "", "지메일 검색식 (예: is:unread from:a@x.com newer_than:7d)")
	cmd.Flags().StringSliceVar(&o.LabelIDs, "label", nil, "라벨 ID로 거른다 (반복 가능, 예: INBOX)")
	cmd.Flags().IntVar(&o.MaxResults, "max", 20, "가져올 최대 개수")
	cmd.Flags().StringVar(&o.PageToken, "page-token", "", "다음 쪽 토큰 (이전 결과의 nextPageToken)")
	cmd.Flags().BoolVar(&o.IncludeSpamTrash, "include-spam-trash", false, "스팸·휴지통도 포함")
}

func labelOps(cmd *cobra.Command) (add, remove *[]string) {
	add = new([]string)
	remove = new([]string)
	cmd.Flags().StringSliceVar(add, "add-label", nil, "붙일 라벨 ID (반복 가능)")
	cmd.Flags().StringSliceVar(remove, "remove-label", nil, "뗄 라벨 ID (반복 가능, 읽음 처리는 UNREAD, 보관은 INBOX)")
	return
}

func header(m *google.Message, name string) string { return strings.TrimSpace(m.Header(name)) }
