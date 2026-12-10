// @author Seok Kyun. Choi.
// @since 2026-12-10
package gmail

import (
	"context"
	"mime"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/google/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/pkg/google"
)

// compose는 send·draft create·draft update가 함께 쓰는 메일 작성 플래그다.
type compose struct {
	to, cc, bcc       []string
	from, subject     string
	body, bodyFile    string
	html, htmlFile    string
	attach            []string
	replyTo, threadID string
}

func bindCompose(cmd *cobra.Command) *compose {
	f := &compose{}
	fl := cmd.Flags()
	fl.StringSliceVar(&f.to, "to", nil, "받는 사람 (반복·쉼표 가능)")
	fl.StringSliceVar(&f.cc, "cc", nil, "참조")
	fl.StringSliceVar(&f.bcc, "bcc", nil, "숨은 참조")
	fl.StringVar(&f.from, "from", "", "보내는 주소 (비우면 내 주소 — 별칭을 쓸 때만)")
	fl.StringVar(&f.subject, "subject", "", "제목")
	fl.StringVar(&f.body, "body", "", "본문 글")
	fl.StringVar(&f.bodyFile, "body-file", "", "본문 글을 읽을 파일 (-면 표준 입력)")
	fl.StringVar(&f.html, "html", "", "HTML 본문")
	fl.StringVar(&f.htmlFile, "html-file", "", "HTML 본문을 읽을 파일 (-면 표준 입력)")
	fl.StringArrayVar(&f.attach, "attach", nil, "첨부 파일 경로 (반복 가능)")
	fl.StringVar(&f.replyTo, "reply-to-message", "", "이 메일 ID에 답장한다 — 스레드·제목(Re:)·받는 사람을 원 메일에서 채운다")
	fl.StringVar(&f.threadID, "thread-id", "", "이 대화(스레드)에 붙인다")
	return f
}

// build는 플래그를 MIME 본문과 스레드 ID로 만든다. 답장이면 원 메일의 헤더를 읽어 온다.
func (f *compose) build(cmd *cobra.Command, ctx context.Context, c *google.Client) ([]byte, string, error) {
	text, err := cliutil.ReadText(cmd, f.body, f.bodyFile, "body", "body-file")
	if err != nil {
		return nil, "", err
	}
	html, err := cliutil.ReadText(cmd, f.html, f.htmlFile, "html", "html-file")
	if err != nil {
		return nil, "", err
	}
	m := google.Mail{From: f.from2(), To: f.to, Cc: f.cc, Bcc: f.bcc, Subject: f.subject, Text: text, HTML: html}
	threadID := f.threadID

	if f.replyTo != "" {
		orig, err := c.GetMessage(ctx, f.replyTo, "metadata", []string{"From", "Reply-To", "Subject", "Message-ID", "References"})
		if err != nil {
			return nil, "", err
		}
		if threadID == "" {
			threadID = orig.ThreadID
		}
		if len(m.To) == 0 {
			to := header(orig, "Reply-To")
			if to == "" {
				to = header(orig, "From")
			}
			if to != "" {
				m.To = []string{to}
			}
		}
		if m.Subject == "" {
			s := header(orig, "Subject")
			if !strings.HasPrefix(strings.ToLower(s), "re:") {
				s = "Re: " + s
			}
			m.Subject = s
		}
		if id := header(orig, "Message-ID"); id != "" {
			m.InReplyTo = id
			m.References = strings.TrimSpace(header(orig, "References") + " " + id)
		}
	}

	for _, p := range f.attach {
		data, err := os.ReadFile(p)
		if err != nil {
			return nil, "", cliutil.Args("--attach를 읽지 못했습니다: %v", err)
		}
		ct := mime.TypeByExtension(filepath.Ext(p))
		m.Attachments = append(m.Attachments, google.Attachment{Filename: filepath.Base(p), ContentType: ct, Data: data})
	}
	raw, err := m.Bytes()
	if err != nil {
		return nil, "", &cliutil.ArgError{Err: err}
	}
	return raw, threadID, nil
}

func (f *compose) from2() []string {
	if f.from == "" {
		return nil
	}
	return []string{f.from}
}
