// @author Seok Kyun. Choi.
// @since 2026-08-23
package cliutil

import (
	api "gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/slack"
)

// MessageRow is the human/JSON/YAML view of a single message.
type MessageRow struct {
	Timestamp       string `json:"timestamp" yaml:"timestamp"`
	UserID          string `json:"user_id,omitempty" yaml:"user_id,omitempty"`
	Text            string `json:"text" yaml:"text"`
	ThreadTimestamp string `json:"thread_timestamp,omitempty" yaml:"thread_timestamp,omitempty"`
}

// MessageListResult is the human/JSON/YAML view of a message list — shared
// by `message list` and `thread view`, which both return []api.Message. It
// implements output.Tabler for human-mode table rendering.
type MessageListResult []MessageRow

// NewMessageListResult converts SDK messages into MessageListResult.
func NewMessageListResult(messages []api.Message) MessageListResult {
	items := make(MessageListResult, len(messages))
	for i, m := range messages {
		items[i] = MessageRow{Timestamp: m.Timestamp, UserID: m.UserID, Text: m.Text, ThreadTimestamp: m.ThreadTimestamp}
	}
	return items
}

// Header implements output.Tabler.
func (l MessageListResult) Header() []string {
	return []string{"TIMESTAMP", "USER", "TEXT"}
}

// Rows implements output.Tabler.
func (l MessageListResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, m := range l {
		rows[i] = []string{m.Timestamp, m.UserID, m.Text}
	}
	return rows
}
