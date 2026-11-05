// @author Seok Kyun. Choi.
// @since 2026-08-23
package cliutil

import (
	"strconv"

	api "github.com/hive-ao/go-integrations-sdk/pkg/slack"
)

// MessageRow is the human/JSON/YAML view of a single message.
type MessageRow struct {
	Timestamp       string `json:"timestamp" yaml:"timestamp"`
	UserID          string `json:"user_id,omitempty" yaml:"user_id,omitempty"`
	UserName        string `json:"user_name,omitempty" yaml:"user_name,omitempty"`
	Text            string `json:"text" yaml:"text"`
	ThreadTimestamp string `json:"thread_timestamp,omitempty" yaml:"thread_timestamp,omitempty"`
	ReplyCount      int    `json:"reply_count,omitempty" yaml:"reply_count,omitempty"`
	LatestReply     string `json:"latest_reply,omitempty" yaml:"latest_reply,omitempty"`
	Truncated       bool   `json:"truncated,omitempty" yaml:"truncated,omitempty"`
}

// MessageListResult is the human/JSON/YAML view of a message list — shared
// by `message list` and `thread view`, which both return []api.Message. It
// implements output.Tabler for human-mode table rendering.
type MessageListResult []MessageRow

// MessageViewOptions shapes how SDK messages are rendered.
type MessageViewOptions struct {
	Names    *NameCache // nil: no user-name lookup
	MaxChars int        // body cut length in runes; 0 keeps full text
}

// NewMessageListResult converts SDK messages into MessageListResult.
func NewMessageListResult(messages []api.Message) MessageListResult {
	return NewMessageListResultWith(messages, MessageViewOptions{})
}

// NewMessageListResultWith converts messages, resolving author names and
// mentions and cutting long bodies per opts.
func NewMessageListResultWith(messages []api.Message, opts MessageViewOptions) MessageListResult {
	items := make(MessageListResult, len(messages))
	for i, m := range messages {
		row := MessageRow{
			Timestamp: m.Timestamp, UserID: m.UserID, Text: m.Text,
			ThreadTimestamp: m.ThreadTimestamp, ReplyCount: m.ReplyCount, LatestReply: m.LatestReply,
		}
		if opts.Names != nil {
			row.UserName = opts.Names.Name(m.UserID)
			row.Text = opts.Names.ReplaceMentions(row.Text)
		}
		row.Text, row.Truncated = Truncate(row.Text, opts.MaxChars)
		items[i] = row
	}
	return items
}

// Header implements output.Tabler.
func (l MessageListResult) Header() []string {
	return []string{"TIMESTAMP", "USER", "REPLIES", "TEXT"}
}

// Rows implements output.Tabler.
func (l MessageListResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, m := range l {
		user := m.UserName
		if user == "" {
			user = m.UserID
		}
		replies := ""
		if m.ReplyCount > 0 {
			replies = strconv.Itoa(m.ReplyCount)
		}
		rows[i] = []string{m.Timestamp, user, replies, m.Text}
	}
	return rows
}
