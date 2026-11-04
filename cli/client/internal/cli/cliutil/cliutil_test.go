// @author Seok Kyun. Choi.
// @since 2026-11-04
package cliutil

import (
	"context"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"net/url"
	"testing"

	"github.com/hive-ao/go-platform-cli/pkg/guard"
)

func TestClassify(t *testing.T) {
	cases := []struct {
		name string
		err  error
		code string
		exit int
	}{
		{"허용 목록", &guard.NotAllowedError{Bin: BinName, Op: "http DELETE"}, CodeNotAllowed, 2},
		{"--fail", &HTTPError{Status: 404}, CodeHTTP, 22},
		{"파일", &FileError{Msg: "x"}, CodeFile, 1},
		{"TLS", Wrap("x", &url.Error{Op: "Get", URL: "u", Err: x509.UnknownAuthorityError{}}), CodeTLS, 35},
		{"접속", Wrap("x", &url.Error{Op: "Get", URL: "u", Err: &net.OpError{Op: "dial", Err: errors.New("refused")}}), CodeNetwork, 6},
		{"시간 초과", Wrap("x", context.DeadlineExceeded), CodeNetwork, 6},
		{"프로토콜", Wrap("x", &url.Error{Op: "Get", URL: "u", Err: errors.New("stopped after 10 redirects")}), CodeProtocol, 1},
		{"그 밖", fmt.Errorf("unknown flag"), CodeUsage, 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := ErrorCode(c.err); got != c.code {
				t.Errorf("code = %s, want %s", got, c.code)
			}
			if got := ExitCode(c.err); got != c.exit {
				t.Errorf("exit = %d, want %d", got, c.exit)
			}
		})
	}
}

func TestIsSecretHeader(t *testing.T) {
	for _, h := range []string{"Authorization", "Proxy-Authorization", "Cookie", "Set-Cookie", "X-Api-Key", "X-Auth-Token", "Private-Token", "X-Amz-Security-Token"} {
		if !IsSecretHeader(h) {
			t.Errorf("%s must be secret", h)
		}
	}
	for _, h := range []string{"Content-Type", "Accept", "Location", "X-Request-Id"} {
		if IsSecretHeader(h) {
			t.Errorf("%s must not be secret", h)
		}
	}
}

func TestPayload(t *testing.T) {
	if p := NewPayload([]byte("한글"), false); p.Encoding != EncodingText || p.Data != "한글" {
		t.Errorf("text: %+v", p)
	}
	// "한" is 3 bytes; cut after 4 bytes leaves one byte of "글".
	if p := NewPayload([]byte("한글")[:4], true); p.Encoding != EncodingText {
		t.Errorf("cut text: %+v", p)
	}
	if p := NewPayload([]byte{0xff, 0xfe}, false); p.Encoding != EncodingBase64 || p.Data != "//4=" {
		t.Errorf("binary: %+v", p)
	}
}
