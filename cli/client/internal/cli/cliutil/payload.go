// @author Seok Kyun. Choi.
// @since 2026-11-04
package cliutil

import (
	"bytes"
	"encoding/base64"
	"io"
	"os"
	"strings"
	"unicode/utf8"
)

// Encoding names how Payload.Data is written.
const (
	EncodingText   = "text"
	EncodingBase64 = "base64"
)

// Payload is received bytes ready for JSON: UTF-8 text as is, anything else
// base64.
type Payload struct {
	Data      string `json:"data"`
	Encoding  string `json:"encoding"`
	Bytes     int    `json:"bytes"`
	Truncated bool   `json:"truncated"`
}

// NewPayload encodes b. When truncated, a multi-byte character cut at the end
// does not make the text binary.
func NewPayload(b []byte, truncated bool) Payload {
	p := Payload{Bytes: len(b), Truncated: truncated}
	if IsText(b, truncated) {
		p.Data, p.Encoding = string(b), EncodingText
	} else {
		p.Data, p.Encoding = base64.StdEncoding.EncodeToString(b), EncodingBase64
	}
	return p
}

// IsText reports whether b is UTF-8 without NUL bytes. With cut set, up to
// three trailing bytes of an incomplete character are ignored.
func IsText(b []byte, cut bool) bool {
	if bytes.IndexByte(b, 0) >= 0 {
		return false
	}
	if utf8.Valid(b) {
		return true
	}
	if !cut {
		return false
	}
	for i := 1; i <= 3 && i <= len(b); i++ {
		if utf8.Valid(b[:len(b)-i]) {
			return true
		}
	}
	return false
}

// ReadLimited reads up to max bytes from r and reports whether more remained.
func ReadLimited(r io.Reader, max int64) ([]byte, bool, error) {
	b, err := io.ReadAll(io.LimitReader(r, max+1))
	if int64(len(b)) > max {
		return b[:max], true, err
	}
	return b, false, err
}

// LoadArg returns the bytes of a --send style value: "@path" reads a file
// ("@-" stdin), anything else is the literal text.
func LoadArg(v string, stdin io.Reader) ([]byte, error) {
	if !strings.HasPrefix(v, "@") {
		return []byte(v), nil
	}
	path := v[1:]
	if path == "-" {
		b, err := io.ReadAll(stdin)
		if err != nil {
			return nil, &FileError{Msg: "표준 입력을 읽지 못했습니다", Err: err}
		}
		return b, nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, &FileError{Msg: "파일을 읽지 못했습니다", Err: err}
	}
	return b, nil
}
