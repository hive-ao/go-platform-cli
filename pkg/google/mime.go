// @author Seok Kyun. Choi.
// @since 2026-12-10
package google

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"mime"
	"mime/multipart"
	"net/textproto"
	"strings"
	"time"
)

// Attachment는 메일 첨부 하나다.
type Attachment struct {
	Filename    string
	ContentType string // 비면 application/octet-stream
	Data        []byte
}

// Mail은 보낼 메일이다. Bytes가 RFC 5322 본문으로 만든다.
type Mail struct {
	From, To, Cc, Bcc []string
	Subject           string
	Text, HTML        string
	// InReplyTo·References는 답장일 때 원 메일의 Message-ID(꺾쇠 포함)다.
	InReplyTo   string
	References  string
	Attachments []Attachment
}

func noCRLF(name, v string) error {
	if strings.ContainsAny(v, "\r\n") {
		return fmt.Errorf("%s에 줄바꿈을 쓸 수 없습니다", name)
	}
	return nil
}

func wrap76(s string) string {
	var b strings.Builder
	for len(s) > 76 {
		b.WriteString(s[:76])
		b.WriteString("\r\n")
		s = s[76:]
	}
	b.WriteString(s)
	return b.String()
}

func b64(data []byte) string { return wrap76(base64.StdEncoding.EncodeToString(data)) }

// Bytes는 메일을 MIME 본문으로 만든다. 받는 사람이 없거나 헤더에 줄바꿈이 있으면 오류다.
func (m Mail) Bytes() ([]byte, error) {
	if len(m.To)+len(m.Cc)+len(m.Bcc) == 0 {
		return nil, errors.New("받는 사람(To·Cc·Bcc)이 없습니다")
	}
	if m.Text == "" && m.HTML == "" {
		return nil, errors.New("본문이 비었습니다")
	}
	var buf bytes.Buffer
	hdr := func(k, v string) error {
		if v == "" {
			return nil
		}
		if err := noCRLF(k, v); err != nil {
			return err
		}
		buf.WriteString(k + ": " + v + "\r\n")
		return nil
	}
	list := func(k string, v []string) error {
		for _, a := range v {
			if err := noCRLF(k, a); err != nil {
				return err
			}
		}
		return hdr(k, strings.Join(v, ", "))
	}
	for _, step := range []func() error{
		func() error { return list("From", m.From) },
		func() error { return list("To", m.To) },
		func() error { return list("Cc", m.Cc) },
		func() error { return list("Bcc", m.Bcc) },
		func() error {
			if err := noCRLF("Subject", m.Subject); err != nil {
				return err
			}
			return hdr("Subject", mime.QEncoding.Encode("UTF-8", m.Subject))
		},
		func() error { return hdr("In-Reply-To", m.InReplyTo) },
		func() error { return hdr("References", m.References) },
		func() error { return hdr("Date", time.Now().Format(time.RFC1123Z)) },
		func() error { return hdr("MIME-Version", "1.0") },
	} {
		if err := step(); err != nil {
			return nil, err
		}
	}

	body, ctype, err := m.body()
	if err != nil {
		return nil, err
	}
	buf.WriteString("Content-Type: " + ctype + "\r\n\r\n")
	buf.Write(body)
	return buf.Bytes(), nil
}

// body는 본문 부분(Content-Type 헤더 값과 내용)을 만든다.
func (m Mail) body() ([]byte, string, error) {
	text, html := m.Text, m.HTML
	var inner []byte
	var innerType string
	switch {
	case text != "" && html != "":
		var b bytes.Buffer
		w := multipart.NewWriter(&b)
		if err := writeTextPart(w, "text/plain", text); err != nil {
			return nil, "", err
		}
		if err := writeTextPart(w, "text/html", html); err != nil {
			return nil, "", err
		}
		if err := w.Close(); err != nil {
			return nil, "", err
		}
		inner, innerType = b.Bytes(), `multipart/alternative; boundary="`+w.Boundary()+`"`
	case html != "":
		inner, innerType = []byte(b64([]byte(html))), "text/html; charset=UTF-8\r\nContent-Transfer-Encoding: base64"
	default:
		inner, innerType = []byte(b64([]byte(text))), "text/plain; charset=UTF-8\r\nContent-Transfer-Encoding: base64"
	}
	if len(m.Attachments) == 0 {
		return inner, innerType, nil
	}

	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	h := textproto.MIMEHeader{}
	parts := strings.SplitN(innerType, "\r\n", 2)
	h.Set("Content-Type", parts[0])
	if len(parts) == 2 {
		k, v, _ := strings.Cut(parts[1], ": ")
		h.Set(k, v)
	}
	pw, err := w.CreatePart(h)
	if err != nil {
		return nil, "", err
	}
	pw.Write(inner)
	for _, a := range m.Attachments {
		if err := noCRLF("첨부 파일 이름", a.Filename); err != nil {
			return nil, "", err
		}
		ct := a.ContentType
		if ct == "" {
			ct = "application/octet-stream"
		}
		if err := noCRLF("첨부 형식", ct); err != nil {
			return nil, "", err
		}
		ah := textproto.MIMEHeader{}
		ah.Set("Content-Type", ct)
		ah.Set("Content-Transfer-Encoding", "base64")
		ah.Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": a.Filename}))
		aw, err := w.CreatePart(ah)
		if err != nil {
			return nil, "", err
		}
		aw.Write([]byte(b64(a.Data)))
	}
	if err := w.Close(); err != nil {
		return nil, "", err
	}
	return b.Bytes(), `multipart/mixed; boundary="` + w.Boundary() + `"`, nil
}

func writeTextPart(w *multipart.Writer, ctype, text string) error {
	h := textproto.MIMEHeader{}
	h.Set("Content-Type", ctype+"; charset=UTF-8")
	h.Set("Content-Transfer-Encoding", "base64")
	pw, err := w.CreatePart(h)
	if err != nil {
		return err
	}
	_, err = pw.Write([]byte(b64([]byte(text))))
	return err
}
