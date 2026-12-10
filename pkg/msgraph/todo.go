// @author Seok Kyun. Choi.
// @since 2026-12-10
package msgraph

import (
	"context"
	"fmt"
	"net/url"
	"time"
)

// ListTodoLists lists the user's To Do lists.
func (c *Client) ListTodoLists(ctx context.Context, limit int) ([]Object, error) {
	return c.List(ctx, "me/todo/lists", nil, limit)
}

// CreateTodoList creates a list.
func (c *Client) CreateTodoList(ctx context.Context, name string) (Object, error) {
	if name == "" {
		return nil, fmt.Errorf("목록 이름이 필요합니다")
	}
	return c.post(ctx, "me/todo/lists", Object{"displayName": name})
}

// RenameTodoList renames a list.
func (c *Client) RenameTodoList(ctx context.Context, listID, name string) (Object, error) {
	return c.patch(ctx, "me/todo/lists/"+esc(listID), Object{"displayName": name})
}

// ListTasks lists a list's tasks. status filters on "notStarted",
// "inProgress", "completed", "waitingOnOthers" or "deferred"; empty means all.
func (c *Client) ListTasks(ctx context.Context, listID, status string, limit int) ([]Object, error) {
	q := url.Values{}
	if status != "" {
		q.Set("$filter", "status eq "+odataStr(status))
	}
	return c.List(ctx, "me/todo/lists/"+esc(listID)+"/tasks", q, limit)
}

// GetTask reads one task.
func (c *Client) GetTask(ctx context.Context, listID, taskID string) (Object, error) {
	return c.get(ctx, "me/todo/lists/"+esc(listID)+"/tasks/"+esc(taskID), nil)
}

// TaskInput is a task to create.
type TaskInput struct {
	Title      string
	Body       string
	Due        time.Time // zero means none; only the date counts
	Importance string    // low | normal | high
}

// CreateTask adds a task.
func (c *Client) CreateTask(ctx context.Context, listID string, t TaskInput) (Object, error) {
	if t.Title == "" {
		return nil, fmt.Errorf("작업 제목이 필요합니다")
	}
	o := Object{"title": t.Title}
	if t.Body != "" {
		o["body"] = Object{"contentType": "text", "content": t.Body}
	}
	if !t.Due.IsZero() {
		o["dueDateTime"] = Object{"dateTime": t.Due.Format("2006-01-02") + "T00:00:00", "timeZone": "UTC"}
	}
	if t.Importance != "" {
		o["importance"] = t.Importance
	}
	return c.post(ctx, "me/todo/lists/"+esc(listID)+"/tasks", o)
}

// UpdateTask changes the fields set in patch.
func (c *Client) UpdateTask(ctx context.Context, listID, taskID string, patch Object) (Object, error) {
	return c.patch(ctx, "me/todo/lists/"+esc(listID)+"/tasks/"+esc(taskID), patch)
}

// SetTaskDone marks a task completed, or puts it back to notStarted.
func (c *Client) SetTaskDone(ctx context.Context, listID, taskID string, done bool) (Object, error) {
	st := "notStarted"
	if done {
		st = "completed"
	}
	return c.UpdateTask(ctx, listID, taskID, Object{"status": st})
}
