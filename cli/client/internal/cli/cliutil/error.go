// @author Seok Kyun. Choi.
// @since 2026-11-04
package cliutil

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"

	"github.com/hive-ao/go-platform-cli/pkg/agent"
	"github.com/hive-ao/go-platform-cli/pkg/guard"
)

// Error codes reported in the agent-mode error envelope (docs/design.md
// 「출력 계약」).
const (
	CodeUsage      = "usage"
	CodeNotAllowed = guard.Code // "not_allowed"
	CodeNetwork    = "network"
	CodeTLS        = "tls"
	CodeHTTP       = "http"
	CodeFile       = "file"
	CodeProtocol   = "protocol"
)

// Exit codes. network·tls·http follow curl (6, 35, 22) so scripts that read
// curl's codes keep working.
const (
	ExitUsage      = 1
	ExitNotAllowed = 2
	ExitNetwork    = 6
	ExitTLS        = 35
	ExitHTTP       = 22
	ExitFile       = 1
	ExitProtocol   = 1
)

// NetworkError marks a failure to reach the peer: DNS, dial, timeout, reset.
type NetworkError struct {
	Msg string
	Err error
}

func (e *NetworkError) Error() string { return join(e.Msg, e.Err) }
func (e *NetworkError) Unwrap() error { return e.Err }

// TLSError marks a failed TLS handshake or certificate verification.
type TLSError struct {
	Msg string
	Err error
}

func (e *TLSError) Error() string { return join(e.Msg, e.Err) }
func (e *TLSError) Unwrap() error { return e.Err }

// HTTPError marks an HTTP status the caller asked to treat as failure
// (--fail) or a WebSocket handshake the server refused.
type HTTPError struct {
	Status     int
	StatusText string
	Msg        string
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("%s: HTTP %d %s", e.Msg, e.Status, e.StatusText)
}

// ProtocolError marks a peer that answered but broke the protocol: too many
// redirects, a malformed HTTP response, a WebSocket frame error.
type ProtocolError struct {
	Msg string
	Err error
}

func (e *ProtocolError) Error() string { return join(e.Msg, e.Err) }
func (e *ProtocolError) Unwrap() error { return e.Err }

// FileError marks a local file that could not be read or written.
type FileError struct {
	Msg string
	Err error
}

func (e *FileError) Error() string { return join(e.Msg, e.Err) }
func (e *FileError) Unwrap() error { return e.Err }

func join(msg string, err error) string {
	if err == nil {
		return msg
	}
	if msg == "" {
		return err.Error()
	}
	return msg + ": " + err.Error()
}

// Wrap classifies an error from talking to a peer (with msg as the leading
// Korean phrase): TLSError, NetworkError, else ProtocolError. Errors this CLI
// already classified (file, http, guard) are returned as is.
func Wrap(msg string, err error) error {
	if err == nil {
		return nil
	}
	var (
		fileErr *FileError
		httpErr *HTTPError
		netErr  *NetworkError
		tlsErr  *TLSError
		prErr   *ProtocolError
	)
	if errors.As(err, &fileErr) || errors.As(err, &httpErr) || errors.As(err, &netErr) ||
		errors.As(err, &tlsErr) || errors.As(err, &prErr) || guard.IsNotAllowed(err) {
		return err
	}
	inner := stripURL(err)
	if isTLS(inner) {
		return &TLSError{Msg: msg, Err: inner}
	}
	if isNetwork(inner) {
		return &NetworkError{Msg: msg, Err: inner}
	}
	return &ProtocolError{Msg: msg, Err: inner}
}

// stripURL drops net/http's *url.Error wrapper (Get "…": …): it repeats
// the URL (which may carry a password) and implements net.Error for any cause.
func stripURL(err error) error {
	var ue *url.Error
	if errors.As(err, &ue) {
		return ue.Err
	}
	return err
}

func isTLS(err error) bool {
	var (
		verr  *tls.CertificateVerificationError
		rerr  tls.RecordHeaderError
		aerr  tls.AlertError
		uaerr x509.UnknownAuthorityError
		herr  x509.HostnameError
		cierr x509.CertificateInvalidError
	)
	return errors.As(err, &verr) || errors.As(err, &rerr) || errors.As(err, &aerr) ||
		errors.As(err, &uaerr) || errors.As(err, &herr) || errors.As(err, &cierr)
}

func isNetwork(err error) bool {
	var netErr net.Error
	var dnsErr *net.DNSError
	var opErr *net.OpError
	err = stripURL(err)
	return errors.As(err, &netErr) || errors.As(err, &dnsErr) || errors.As(err, &opErr) ||
		errors.Is(err, context.DeadlineExceeded) || errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, io.EOF)
}

// PrintAgentError writes err to w as the JSON error envelope.
func PrintAgentError(w io.Writer, err error) {
	code, _ := classify(err)
	_ = agent.WriteError(w, code, err.Error(), agent.Compact())
}

// ErrorCode returns the error.code reported for err.
func ErrorCode(err error) string {
	code, _ := classify(err)
	return code
}

// ExitCode maps err to the process exit code.
func ExitCode(err error) int {
	_, exit := classify(err)
	return exit
}

func classify(err error) (string, int) {
	if guard.IsNotAllowed(err) {
		return CodeNotAllowed, ExitNotAllowed
	}
	var httpErr *HTTPError
	if errors.As(err, &httpErr) {
		return CodeHTTP, ExitHTTP
	}
	var fileErr *FileError
	if errors.As(err, &fileErr) {
		return CodeFile, ExitFile
	}
	var prErr *ProtocolError
	if errors.As(err, &prErr) {
		return CodeProtocol, ExitProtocol
	}
	var tlsErr *TLSError
	if errors.As(err, &tlsErr) || isTLS(err) {
		return CodeTLS, ExitTLS
	}
	var netErr *NetworkError
	if errors.As(err, &netErr) || isNetwork(err) {
		return CodeNetwork, ExitNetwork
	}
	return CodeUsage, ExitUsage
}
