// @author Seok Kyun. Choi.
// @since 2026-12-11
package message

import (
	"errors"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/config"
)

// defaultSize is the number of messages read when --size is not given.
const defaultSize = 50

// listItem is the human/JSON/YAML view of one message in `messenger
// message list`.
type listItem struct {
	ID              string   `json:"id" yaml:"id"`
	Seq             int64    `json:"seq" yaml:"seq"`
	Type            string   `json:"type" yaml:"type"`
	Edited          bool     `json:"edited,omitempty" yaml:"edited,omitempty"`
	SenderMemberID  string   `json:"senderMemberId,omitempty" yaml:"senderMemberId,omitempty"`
	SentAt          string   `json:"sentAt" yaml:"sentAt"`
	Text            string   `json:"text" yaml:"text"`
	MentionedIDs    []string `json:"mentionedMemberIds,omitempty" yaml:"mentionedMemberIds,omitempty"`
	ThreadChannelID string   `json:"threadChannelId,omitempty" yaml:"threadChannelId,omitempty"`
	ThreadCount     int      `json:"threadTotalCount,omitempty" yaml:"threadTotalCount,omitempty"`
	OriginalLogID   string   `json:"originalLogId,omitempty" yaml:"originalLogId,omitempty"`
	FileName        string   `json:"fileName,omitempty" yaml:"fileName,omitempty"`
	AttachmentCount int      `json:"attachmentCount,omitempty" yaml:"attachmentCount,omitempty"`
}

// listResult implements output.Tabler for human-mode table rendering.
type listResult []listItem

// Header implements output.Tabler.
func (l listResult) Header() []string {
	return []string{"ID", "SENT_AT", "TYPE", "SENDER", "TEXT"}
}

// Rows implements output.Tabler.
func (l listResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{r.ID, r.SentAt, r.Type, r.SenderMemberID, oneLine(r.Text)}
	}
	return rows
}

// oneLine folds newlines so one message stays on one table row.
func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// listOptions are the parsed flags of `messenger message list`.
type listOptions struct {
	ChannelID string
	Size      int
	Before    string
	After     string
	Since     string
}

// fetchMessages reads the messages the options select. hasMore is only
// meaningful without --since (the since read stops at the time boundary or
// the size limit, never reporting server paging).
func fetchMessages(client *dooray.Client, o listOptions) (result listResult, hasMore bool, err error) {
	if o.ChannelID == "" {
		return nil, false, errors.New("channel id is required")
	}
	if o.Before != "" && o.After != "" {
		return nil, false, errors.New("--before and --after are mutually exclusive")
	}

	var msgs []dooray.MessengerMessage
	if o.Since != "" {
		if o.Before != "" || o.After != "" {
			return nil, false, errors.New("--since cannot be combined with --before or --after")
		}
		since, perr := time.Parse(time.RFC3339, o.Since)
		if perr != nil {
			return nil, false, errors.New("--since must be RFC 3339, e.g. 2026-12-11T09:00:00+09:00")
		}
		msgs, err = client.ListChannelMessagesSince(o.ChannelID, since, o.Size)
		if err != nil {
			return nil, false, err
		}
		// 몇 개까지 읽는지가 limit이라 꽉 찼으면 더 있을 수 있다.
		hasMore = len(msgs) >= o.Size
	} else {
		page, perr := client.ListChannelMessages(o.ChannelID, dooray.ListChannelMessagesOptions{
			Size:     o.Size,
			BeforeID: o.Before,
			AfterID:  o.After,
		})
		if perr != nil {
			return nil, false, perr
		}
		msgs, hasMore = page.Messages, page.HasMore
	}

	result = make(listResult, len(msgs))
	for i, m := range msgs {
		result[i] = listItem{
			ID:              m.ID,
			Seq:             m.Seq,
			Type:            m.Type,
			Edited:          m.Flags == "MODIFIED",
			SenderMemberID:  m.SenderMemberID,
			SentAt:          m.SentAt,
			Text:            m.Text,
			MentionedIDs:    m.MentionedMemberIDs,
			ThreadChannelID: m.ThreadChannelID,
			ThreadCount:     m.ThreadTotalCount,
			OriginalLogID:   m.OriginalLogID,
			FileName:        m.FileName,
			AttachmentCount: len(m.Attachments),
		}
	}
	return result, hasMore, nil
}

func newListCmd() *cobra.Command {
	var o listOptions

	cmd := &cobra.Command{
		Use:   "list <channel-id>",
		Short: "메신저 채널(또는 스레드 채널)의 메시지를 조회한다",
		Long: "채널의 메시지를 읽는다. 기본은 최신 메시지부터 최신순이다.\n" +
			"--before <메시지 id>는 그 메시지보다 오래된 것을 최신순으로, --after <메시지 id>는 그 메시지보다 새것을 오래된 순으로 읽는다.\n" +
			"--since <RFC 3339 시각>은 그 시각 이후 메시지를 오래된 순으로 최대 --size개 읽는다(서버에 시각 필터가 없어 뒤로 훑는다).\n" +
			"스레드가 달린 메시지의 threadChannelId를 채널 id 자리에 넣으면 스레드를 읽는다. 공식 문서 밖 엔드포인트다.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			o.ChannelID = args[0]

			client := dooray.New(cfg.Dooray.Host, cfg.Dooray.Token)
			result, hasMore, err := fetchMessages(client, o)
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, result, &cliutil.Meta{
				Total:     len(result),
				Truncated: hasMore,
			})
		},
	}

	cmd.Flags().IntVar(&o.Size, "size", defaultSize, "읽을 최대 메시지 수 (서버 상한 1000)")
	cmd.Flags().StringVar(&o.Before, "before", "", "이 메시지 id보다 오래된 메시지를 최신순으로 읽는다")
	cmd.Flags().StringVar(&o.After, "after", "", "이 메시지 id보다 새 메시지를 오래된 순으로 읽는다")
	cmd.Flags().StringVar(&o.Since, "since", "", "이 시각(RFC 3339) 이후 메시지를 오래된 순으로 읽는다")

	return cmd
}
