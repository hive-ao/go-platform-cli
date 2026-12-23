// @author Seok Kyun. Choi.
// @since 2026-12-23
package tasks

import (
	"context"
	"time"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/google/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/pkg/google"
)

// NewCommand는 `tasks` 명령이다.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "tasks", Short: "구글 할일 — 목록·더하기·완료·지우기"}
	cmd.AddCommand(newLists(), newList(), newAdd(), newDone(), newDelete())
	return cmd
}

func listFlag(cmd *cobra.Command, dst *string) {
	cmd.Flags().StringVar(dst, "list", "@default", "할일 목록 ID (tasks lists의 ID, 기본 내 기본 목록)")
}

func taskView(t *google.Task) any {
	return cliutil.View(t, "ID", t.ID, "TITLE", t.Title, "STATUS", t.Status, "DUE", t.Due)
}

func newLists() *cobra.Command {
	var page string
	var max int
	cmd := &cobra.Command{
		Use: "lists", Short: "할일 목록들", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				l, err := c.ListTaskLists(ctx, max, page)
				if err != nil {
					return nil, nil, err
				}
				rows := make([][]string, len(l.Items))
				for i, x := range l.Items {
					rows[i] = []string{x.ID, cliutil.Cell(x.Title, 60), x.Updated}
				}
				return cliutil.ListPage("taskLists", l.Items, l.NextPageToken, []string{"ID", "TITLE", "UPDATED"}, rows),
					&cliutil.Meta{Total: len(l.Items), Truncated: l.NextPageToken != ""}, nil
			})
		},
	}
	cmd.Flags().IntVar(&max, "max", 25, "가져올 최대 개수")
	cmd.Flags().StringVar(&page, "page-token", "", "다음 쪽 토큰")
	return cmd
}

func newList() *cobra.Command {
	var list, page string
	var max int
	var completed bool
	cmd := &cobra.Command{
		Use: "list", Short: "할일 (기본은 안 끝난 것)", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				l, err := c.ListTasks(ctx, list, completed, max, page)
				if err != nil {
					return nil, nil, err
				}
				rows := make([][]string, len(l.Items))
				for i, t := range l.Items {
					rows[i] = []string{t.ID, cliutil.Cell(t.Title, 60), t.Status, t.Due}
				}
				return cliutil.ListPage("tasks", l.Items, l.NextPageToken, []string{"ID", "TITLE", "STATUS", "DUE"}, rows),
					&cliutil.Meta{Total: len(l.Items), Truncated: l.NextPageToken != ""}, nil
			})
		},
	}
	listFlag(cmd, &list)
	cmd.Flags().BoolVar(&completed, "completed", false, "끝낸 할일도 함께")
	cmd.Flags().IntVar(&max, "max", 25, "가져올 최대 개수")
	cmd.Flags().StringVar(&page, "page-token", "", "다음 쪽 토큰")
	return cmd
}

func newAdd() *cobra.Command {
	var list, title, notes, due string
	cmd := &cobra.Command{
		Use: "add --title <제목>", Short: "할일을 더한다", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if title == "" {
				return cliutil.Args("--title이 필요합니다")
			}
			t := google.Task{Title: title, Notes: notes}
			if due != "" {
				d, err := time.Parse("2006-01-02", due)
				if err != nil {
					return cliutil.Args("--due는 YYYY-MM-DD 형식입니다: %q", due)
				}
				t.Due = d.Format("2006-01-02") + "T00:00:00.000Z"
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				out, err := c.InsertTask(ctx, list, t)
				if err != nil {
					return nil, nil, err
				}
				return taskView(out), nil, nil
			})
		},
	}
	listFlag(cmd, &list)
	cmd.Flags().StringVar(&title, "title", "", "제목")
	cmd.Flags().StringVar(&notes, "notes", "", "메모")
	cmd.Flags().StringVar(&due, "due", "", "마감일 YYYY-MM-DD")
	return cmd
}

func newDone() *cobra.Command {
	var list string
	cmd := &cobra.Command{
		Use: "done <할일 ID>", Short: "할일을 끝낸다", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				t, err := c.CompleteTask(ctx, list, args[0])
				if err != nil {
					return nil, nil, err
				}
				return taskView(t), nil, nil
			})
		},
	}
	listFlag(cmd, &list)
	return cmd
}

func newDelete() *cobra.Command {
	var list string
	return cliutil.NewDelete(cliutil.DeleteSpec{
		Use: "delete <할일 ID>", Short: "할일을 지운다", Reason: "지운 할일은 되살릴 수 없다", Prompt: "%s 할일을 지우시겠습니까?",
		API: google.Tasks, Args: cobra.ExactArgs(1),
		Path: func(a []string) (string, error) {
			// "."·".."이 경로에 들어가면 할일이 아니라 목록을 가리킬 수 있다.
			for _, id := range []string{list, a[0]} {
				if id == "" || id == "." || id == ".." {
					return "", cliutil.Args("ID가 올바르지 않습니다: %q", id)
				}
			}
			return "lists/" + cliutil.Esc(list) + "/tasks/" + cliutil.Esc(a[0]), nil
		},
		Setup: func(cmd *cobra.Command) { listFlag(cmd, &list) },
	})
}
