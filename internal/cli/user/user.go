// @author Seok Kyun. Choi.
// @since 2026-08-23
package user

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"

	api "gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/slack"
)

// NewCommand returns the `user` command with its list/view subcommands.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "user",
		Short: "Slack 사용자를 조회한다",
	}

	cmd.AddCommand(newListCmd(), newViewCmd())

	return cmd
}

// userListItem is the human/JSON/YAML view of a single entry in a user
// list.
type userListItem struct {
	ID       string `json:"id" yaml:"id"`
	Name     string `json:"name" yaml:"name"`
	RealName string `json:"real_name,omitempty" yaml:"real_name,omitempty"`
	IsBot    bool   `json:"is_bot" yaml:"is_bot"`
}

// userListResult is the human/JSON/YAML view of `user list`. It implements
// output.Tabler for human-mode table rendering.
type userListResult []userListItem

func newUserListResult(users []api.User) userListResult {
	items := make(userListResult, len(users))
	for i, u := range users {
		items[i] = userListItem{ID: u.ID, Name: u.Name, RealName: u.RealName, IsBot: u.IsBot}
	}
	return items
}

// Header implements output.Tabler.
func (l userListResult) Header() []string {
	return []string{"ID", "NAME", "REAL_NAME", "BOT"}
}

// Rows implements output.Tabler.
func (l userListResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, u := range l {
		rows[i] = []string{u.ID, u.Name, u.RealName, strconv.FormatBool(u.IsBot)}
	}
	return rows
}

// userResult is the human/JSON/YAML view of `user view`.
type userResult struct {
	ID       string `json:"id" yaml:"id"`
	Name     string `json:"name" yaml:"name"`
	RealName string `json:"real_name,omitempty" yaml:"real_name,omitempty"`
	IsBot    bool   `json:"is_bot" yaml:"is_bot"`
	Deleted  bool   `json:"deleted" yaml:"deleted"`
}

func newUserResult(u *api.User) userResult {
	return userResult{ID: u.ID, Name: u.Name, RealName: u.RealName, IsBot: u.IsBot, Deleted: u.Deleted}
}

// String renders userResult for human-mode output (used via fmt's %v).
func (r userResult) String() string {
	return fmt.Sprintf("ID:        %s\nName:      %s\nReal Name: %s\nBot:       %t\nDeleted:   %t", r.ID, r.Name, r.RealName, r.IsBot, r.Deleted)
}
