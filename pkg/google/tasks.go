// @author Seok Kyun. Choi.
// @since 2026-12-23
package google

import "context"

// TaskList는 할일 목록 하나다.
type TaskList struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Updated string `json:"updated,omitempty"`
}

// Task는 할일 하나다.
type Task struct {
	ID        string `json:"id,omitempty"`
	Title     string `json:"title,omitempty"`
	Notes     string `json:"notes,omitempty"`
	Status    string `json:"status,omitempty"` // needsAction | completed
	Due       string `json:"due,omitempty"`    // RFC 3339 — 구글은 날짜만 쓴다
	Completed string `json:"completed,omitempty"`
	Parent    string `json:"parent,omitempty"`
	Updated   string `json:"updated,omitempty"`
}

// TaskListPage는 할일 목록들의 한 쪽이다.
type TaskListPage struct {
	Items []TaskList `json:"items"`
	Page
}

// TaskPage는 할일의 한 쪽이다.
type TaskPage struct {
	Items []Task `json:"items"`
	Page
}

// ListTaskLists는 할일 목록들을 돌려준다.
func (c *Client) ListTaskLists(ctx context.Context, max int, page string) (*TaskListPage, error) {
	p := &TaskListPage{}
	err := c.call(ctx, Tasks, "GET", "users/@me/lists", qs("maxResults", itoa(max), "pageToken", page), nil, p)
	if p.Items == nil {
		p.Items = []TaskList{}
	}
	return p, err
}

// ListTasks는 목록의 할일이다. completed면 끝낸 것도 싣는다.
func (c *Client) ListTasks(ctx context.Context, list string, completed bool, max int, page string) (*TaskPage, error) {
	q := qs("maxResults", itoa(max), "pageToken", page)
	if completed {
		q.Set("showCompleted", "true")
		q.Set("showHidden", "true") // 구글 화면에서 끝낸 할일은 hidden이다
	} else {
		q.Set("showCompleted", "false")
	}
	p := &TaskPage{}
	err := c.call(ctx, Tasks, "GET", "lists/"+esc(list)+"/tasks", q, nil, p)
	if p.Items == nil {
		p.Items = []Task{}
	}
	return p, err
}

// InsertTask는 할일을 더한다.
func (c *Client) InsertTask(ctx context.Context, list string, t Task) (*Task, error) {
	out := &Task{}
	return out, c.call(ctx, Tasks, "POST", "lists/"+esc(list)+"/tasks", nil, t, out)
}

// CompleteTask는 할일을 끝낸 것으로 바꾼다.
func (c *Client) CompleteTask(ctx context.Context, list, id string) (*Task, error) {
	out := &Task{}
	return out, c.call(ctx, Tasks, "PATCH", "lists/"+esc(list)+"/tasks/"+esc(id), nil, Task{Status: "completed"}, out)
}
