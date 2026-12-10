// @author Seok Kyun. Choi.
// @since 2026-12-10

// Package todo is the `todo` command: Microsoft To Do lists and tasks.
// There is no delete.
package todo

import (
	"context"
	"time"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/msgraph/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/pkg/msgraph"
)

var taskCols = []cliutil.Col{
	{Head: "ID", Path: "id", Width: 14}, {Head: "STATUS", Path: "status"}, {Head: "IMPORTANCE", Path: "importance"},
	{Head: "DUE", Path: "dueDateTime.dateTime"}, {Head: "TITLE", Path: "title", Width: 50},
}

// NewCommand returns the `todo` command.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "todo", Short: "To Do — 목록·작업 (삭제는 제공하지 않는다)"}
	cmd.AddCommand(newListsCmd(), newListCmd(), newTasksCmd(), newTaskCmd())
	return cmd
}

func newListsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use: "lists", Short: "To Do 목록을 나열한다", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			limit, _ := cmd.Flags().GetInt("limit")
			return cliutil.Run(cmd, func(ctx context.Context, c *msgraph.Client) (any, *cliutil.Meta, error) {
				items, err := c.ListTodoLists(ctx, limit)
				if err != nil {
					return nil, nil, err
				}
				return cliutil.ListOf("lists", items, []cliutil.Col{
					{Head: "ID", Path: "id", Width: 20}, {Head: "NAME", Path: "displayName"}, {Head: "KIND", Path: "wellknownListName"}}), &cliutil.Meta{Total: len(items)}, nil
			})
		},
	}
	cmd.Flags().Int("limit", 50, "최대 개수")
	return cmd
}

func newListCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "list", Short: "To Do 목록을 만들거나 이름을 바꾼다"}
	create := &cobra.Command{
		Use: "create <이름>", Short: "목록을 만든다", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *msgraph.Client) (any, *cliutil.Meta, error) {
				o, err := c.CreateTodoList(ctx, args[0])
				if err != nil {
					return nil, nil, err
				}
				return cliutil.ViewOf(o, cliutil.Col{Head: "ID", Path: "id"}, cliutil.Col{Head: "NAME", Path: "displayName"}), nil, nil
			})
		},
	}
	rename := &cobra.Command{
		Use: "rename <목록ID> <새 이름>", Short: "목록 이름을 바꾼다", Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *msgraph.Client) (any, *cliutil.Meta, error) {
				o, err := c.RenameTodoList(ctx, args[0], args[1])
				if err != nil {
					return nil, nil, err
				}
				return cliutil.ViewOf(o, cliutil.Col{Head: "ID", Path: "id"}, cliutil.Col{Head: "NAME", Path: "displayName"}), nil, nil
			})
		},
	}
	cmd.AddCommand(create, rename)
	return cmd
}

func newTasksCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use: "tasks <목록ID>", Short: "목록의 작업을 나열한다", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			status, _ := cmd.Flags().GetString("status")
			limit, _ := cmd.Flags().GetInt("limit")
			return cliutil.Run(cmd, func(ctx context.Context, c *msgraph.Client) (any, *cliutil.Meta, error) {
				items, err := c.ListTasks(ctx, args[0], status, limit)
				if err != nil {
					return nil, nil, err
				}
				return cliutil.ListOf("tasks", items, taskCols), &cliutil.Meta{Total: len(items)}, nil
			})
		},
	}
	cmd.Flags().String("status", "", "notStarted | inProgress | completed | waitingOnOthers | deferred")
	cmd.Flags().Int("limit", 50, "최대 개수")
	return cmd
}

func taskView(o msgraph.Object) any {
	return cliutil.ViewOf(o, cliutil.Col{Head: "ID", Path: "id"}, cliutil.Col{Head: "TITLE", Path: "title"},
		cliutil.Col{Head: "STATUS", Path: "status"}, cliutil.Col{Head: "IMPORTANCE", Path: "importance"},
		cliutil.Col{Head: "DUE", Path: "dueDateTime.dateTime"}, cliutil.Col{Head: "BODY", Path: "body.content", Width: 500})
}

func newTaskCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "task", Short: "작업 한 건을 보고 만들고 고치고 완료한다"}

	view := &cobra.Command{
		Use: "view <목록ID> <작업ID>", Short: "작업을 본다", Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *msgraph.Client) (any, *cliutil.Meta, error) {
				o, err := c.GetTask(ctx, args[0], args[1])
				if err != nil {
					return nil, nil, err
				}
				return taskView(o), nil, nil
			})
		},
	}

	create := &cobra.Command{
		Use: "create <목록ID>", Short: "작업을 추가한다", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			var t msgraph.TaskInput
			t.Title, _ = fl.GetString("title")
			t.Body, _ = fl.GetString("body")
			t.Importance, _ = fl.GetString("importance")
			if t.Title == "" {
				return cliutil.Args("--title이 필요합니다")
			}
			if d, _ := fl.GetString("due"); d != "" {
				var err error
				if t.Due, err = parseDate(d); err != nil {
					return err
				}
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *msgraph.Client) (any, *cliutil.Meta, error) {
				o, err := c.CreateTask(ctx, args[0], t)
				if err != nil {
					return nil, nil, err
				}
				return taskView(o), nil, nil
			})
		},
	}
	create.Flags().String("title", "", "제목 (필수)")
	create.Flags().String("body", "", "메모")
	create.Flags().String("due", "", "마감일 (YYYY-MM-DD)")
	create.Flags().String("importance", "", "low | normal | high")

	update := &cobra.Command{
		Use: "update <목록ID> <작업ID>", Short: "작업을 고친다 (준 필드만)", Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			patch := msgraph.Object{}
			if fl.Changed("title") {
				patch["title"], _ = fl.GetString("title")
			}
			if fl.Changed("body") {
				b, _ := fl.GetString("body")
				patch["body"] = msgraph.Object{"contentType": "text", "content": b}
			}
			if fl.Changed("importance") {
				patch["importance"], _ = fl.GetString("importance")
			}
			if fl.Changed("status") {
				patch["status"], _ = fl.GetString("status")
			}
			if fl.Changed("due") {
				d, _ := fl.GetString("due")
				t, err := parseDate(d)
				if err != nil {
					return err
				}
				patch["dueDateTime"] = msgraph.Object{"dateTime": t.Format("2006-01-02") + "T00:00:00", "timeZone": "UTC"}
			}
			if len(patch) == 0 {
				return cliutil.Args("바꿀 항목이 없습니다 — --title·--body·--due·--importance·--status 중 하나 이상")
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *msgraph.Client) (any, *cliutil.Meta, error) {
				o, err := c.UpdateTask(ctx, args[0], args[1], patch)
				if err != nil {
					return nil, nil, err
				}
				return taskView(o), nil, nil
			})
		},
	}
	update.Flags().String("title", "", "새 제목")
	update.Flags().String("body", "", "새 메모")
	update.Flags().String("due", "", "새 마감일 (YYYY-MM-DD)")
	update.Flags().String("importance", "", "low | normal | high")
	update.Flags().String("status", "", "notStarted | inProgress | completed | waitingOnOthers | deferred")

	done := &cobra.Command{
		Use: "done <목록ID> <작업ID>", Short: "작업을 완료로 표시한다", Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error { return setDone(cmd, args, true) },
	}
	reopen := &cobra.Command{
		Use: "reopen <목록ID> <작업ID>", Short: "완료한 작업을 다시 연다", Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error { return setDone(cmd, args, false) },
	}
	cmd.AddCommand(view, create, update, done, reopen)
	return cmd
}

func setDone(cmd *cobra.Command, args []string, done bool) error {
	return cliutil.Run(cmd, func(ctx context.Context, c *msgraph.Client) (any, *cliutil.Meta, error) {
		o, err := c.SetTaskDone(ctx, args[0], args[1], done)
		if err != nil {
			return nil, nil, err
		}
		return taskView(o), nil, nil
	})
}

func parseDate(v string) (t time.Time, err error) {
	if t, err = time.Parse("2006-01-02", v); err != nil {
		return t, cliutil.Args("날짜는 YYYY-MM-DD 형식이어야 합니다: %q", v)
	}
	return t, nil
}
