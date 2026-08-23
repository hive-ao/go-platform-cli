// @author Seok Kyun. Choi.
// @since 2026-08-23
package channel

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"

	api "gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/slack"
)

// NewCommand returns the `channel` command with its list/view/members
// subcommands.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "channel",
		Short: "Slack 채널을 조회한다",
	}

	cmd.AddCommand(newListCmd(), newViewCmd(), newMembersCmd())

	return cmd
}

// channelListItem is the human/JSON/YAML view of a single entry in a
// channel list.
type channelListItem struct {
	ID         string `json:"id" yaml:"id"`
	Name       string `json:"name" yaml:"name"`
	IsPrivate  bool   `json:"is_private" yaml:"is_private"`
	NumMembers int    `json:"num_members" yaml:"num_members"`
}

// channelListResult is the human/JSON/YAML view of `channel list`. It
// implements output.Tabler for human-mode table rendering.
type channelListResult []channelListItem

func newChannelListResult(channels []api.Channel) channelListResult {
	items := make(channelListResult, len(channels))
	for i, c := range channels {
		items[i] = channelListItem{ID: c.ID, Name: c.Name, IsPrivate: c.IsPrivate, NumMembers: c.NumMembers}
	}
	return items
}

// Header implements output.Tabler.
func (l channelListResult) Header() []string {
	return []string{"ID", "NAME", "PRIVATE", "MEMBERS"}
}

// Rows implements output.Tabler.
func (l channelListResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, c := range l {
		rows[i] = []string{c.ID, c.Name, strconv.FormatBool(c.IsPrivate), strconv.Itoa(c.NumMembers)}
	}
	return rows
}

// channelResult is the human/JSON/YAML view of `channel view`.
type channelResult struct {
	ID         string `json:"id" yaml:"id"`
	Name       string `json:"name" yaml:"name"`
	IsPrivate  bool   `json:"is_private" yaml:"is_private"`
	IsArchived bool   `json:"is_archived" yaml:"is_archived"`
	NumMembers int    `json:"num_members" yaml:"num_members"`
	Topic      string `json:"topic,omitempty" yaml:"topic,omitempty"`
	Purpose    string `json:"purpose,omitempty" yaml:"purpose,omitempty"`
}

func newChannelResult(c *api.Channel) channelResult {
	return channelResult{
		ID: c.ID, Name: c.Name, IsPrivate: c.IsPrivate, IsArchived: c.IsArchived,
		NumMembers: c.NumMembers, Topic: c.Topic, Purpose: c.Purpose,
	}
}

// String renders channelResult for human-mode output (used via fmt's %v).
func (r channelResult) String() string {
	return fmt.Sprintf(
		"ID:       %s\nName:     %s\nPrivate:  %t\nArchived: %t\nMembers:  %d\nTopic:    %s\nPurpose:  %s",
		r.ID, r.Name, r.IsPrivate, r.IsArchived, r.NumMembers, r.Topic, r.Purpose,
	)
}

// memberListResult is the human/JSON/YAML view of `channel members`. It
// implements output.Tabler for human-mode table rendering.
type memberListResult []string

// Header implements output.Tabler.
func (l memberListResult) Header() []string {
	return []string{"USER_ID"}
}

// Rows implements output.Tabler.
func (l memberListResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, id := range l {
		rows[i] = []string{id}
	}
	return rows
}
