// @author Seok Kyun. Choi.
// @since 2026-11-04

// Package wscmd implements "client-cli ws <url>".
package wscmd

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/coder/websocket"
	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/client/internal/cli/cliutil"
)

// DefaultMaxBytes caps one received message in the result.
const DefaultMaxBytes = 64 << 10

// Result is the data part of the ws success envelope.
type Result struct {
	URL         string              `json:"url"`
	Status      int                 `json:"status"`
	Subprotocol string              `json:"subprotocol,omitempty"`
	Headers     map[string][]string `json:"headers"`
	ConnectMs   float64             `json:"connect_ms"`
	Sent        int                 `json:"sent"`
	Messages    []Message           `json:"messages"`
	// TimedOut is true when fewer than --count messages arrived before
	// --timeout. Silence is a result, not an error.
	TimedOut bool             `json:"timed_out"`
	Closed   *Closed          `json:"closed,omitempty"`
	TLS      *cliutil.TLSInfo `json:"tls,omitempty"`
	TotalMs  float64          `json:"total_ms"`
	Warnings []string         `json:"warnings,omitempty"`
}

// Message is one received message.
type Message struct {
	Type string `json:"type"` // text | binary
	cliutil.Payload
}

// Closed reports a close frame from the server.
type Closed struct {
	Code   int    `json:"code"`
	Reason string `json:"reason"`
}

// NewCommand returns the ws command.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "ws <ws(s)://URL>",
		Short: "WebSocket에 연결해 --send 메시지를 보내고 응답 메시지를 받는다",
		Long: `ws:// 또는 wss:// URL에 WebSocket으로 연결한다.

--send로 메시지를 차례로 보내고(여러 번), 메시지를 --count개까지 받는다(기본: 보낸 메시지 수).
--count 0이고 --send가 없으면 연결만 확인한다. --timeout 안에 다 오지 않으면 timed_out: true인 성공 결과다.
서버가 업그레이드를 거절하면(101이 아닌 응답) http 오류(exit 22)다.`,
		Example: `  client-cli ws wss://echo.example.com --send hello --agent
  client-cli ws ws://127.0.0.1:8080/ws --send '{"op":"sub"}' --count 5 --timeout 30s --agent
  client-cli ws wss://api.example.com/stream -H 'Authorization: Bearer $TOKEN' --count 1`,
		Args: cobra.ExactArgs(1),
		RunE: run,
	}
	f := cmd.Flags()
	f.StringArrayP("header", "H", nil, "핸드셰이크 헤더 'Key: Value' (여러 번)")
	f.StringArray("send", nil, "보낼 메시지 — 문자열, @경로는 파일 (여러 번, 순서대로)")
	f.Bool("binary", false, "--send를 바이너리 메시지로 보낸다")
	f.Int("count", -1, "받을 메시지 수 (기본: --send 수)")
	f.StringSlice("subprotocol", nil, "제안할 하위 프로토콜")
	f.Int("max-bytes", DefaultMaxBytes, "결과에 담을 메시지 하나의 최대 바이트")
	f.Duration("timeout", 10*time.Second, "연결부터 받기까지 전체 제한 시간")
	f.Bool("insecure", false, "TLS 인증서를 검증하지 않는다 (경고를 남긴다)")
	return cmd
}

func run(cmd *cobra.Command, args []string) error {
	f := cmd.Flags()
	raw := args[0]
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "ws" && u.Scheme != "wss") || u.Host == "" {
		return fmt.Errorf("URL %q가 올바르지 않습니다 — ws:// 또는 wss://로 시작하는 절대 URL", cliutil.RedactURLString(raw))
	}
	headers, _ := f.GetStringArray("header")
	h := http.Header{}
	for _, l := range headers {
		k, v, ok := strings.Cut(l, ":")
		if !ok || strings.TrimSpace(k) == "" {
			return fmt.Errorf("헤더 %q는 'Key: Value' 모양이어야 합니다", l)
		}
		h.Add(strings.TrimSpace(k), strings.TrimSpace(v))
	}
	sendArgs, _ := f.GetStringArray("send")
	var sends [][]byte
	for _, s := range sendArgs {
		b, err := cliutil.LoadArg(s, cmd.InOrStdin())
		if err != nil {
			return err
		}
		sends = append(sends, b)
	}
	o := opts{
		url:     raw,
		header:  h,
		sends:   sends,
		count:   len(sends),
		maxSize: DefaultMaxBytes,
	}
	if f.Changed("count") {
		o.count, _ = f.GetInt("count")
		if o.count < 0 {
			return errors.New("--count는 0 이상이어야 합니다")
		}
	}
	o.binary, _ = f.GetBool("binary")
	o.subprotocols, _ = f.GetStringSlice("subprotocol")
	o.maxSize, _ = f.GetInt("max-bytes")
	o.timeout, _ = f.GetDuration("timeout")
	o.insecure, _ = f.GetBool("insecure")
	o.showSecrets, _ = f.GetBool("show-secrets")
	if o.maxSize <= 0 || o.timeout <= 0 {
		return errors.New("--max-bytes·--timeout은 0보다 커야 합니다")
	}
	if o.insecure && !cliutil.AgentMode(cmd) {
		fmt.Fprintln(cmd.ErrOrStderr(), "경고: --insecure — TLS 인증서를 검증하지 않습니다. 중간자 공격을 막지 못합니다")
	}

	res, err := Do(cmd.Context(), o)
	if err != nil {
		return err
	}
	kv := cliutil.KV{
		{"URL", res.URL},
		{"상태", strconv.Itoa(res.Status)},
		{"연결", fmt.Sprintf("%.3fms", res.ConnectMs)},
		{"보냄", strconv.Itoa(res.Sent)},
		{"받음", strconv.Itoa(len(res.Messages))},
		{"대기 시간 다 됨", strconv.FormatBool(res.TimedOut)},
	}
	for i, m := range res.Messages {
		kv = append(kv, [2]string{fmt.Sprintf("[%d] %s", i, m.Type), fmt.Sprintf("%q", m.Data)})
	}
	if res.Closed != nil {
		kv = append(kv, [2]string{"닫힘", fmt.Sprintf("%d %s", res.Closed.Code, res.Closed.Reason)})
	}
	return cliutil.WriteResult(cmd, res, kv)
}

type opts struct {
	url          string
	header       http.Header
	sends        [][]byte
	binary       bool
	count        int
	subprotocols []string
	maxSize      int
	timeout      time.Duration
	insecure     bool
	showSecrets  bool
}

// Do connects, sends and receives as o says.
func Do(ctx context.Context, o opts) (*Result, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancel := context.WithTimeout(ctx, o.timeout)
	defer cancel()

	transport := &http.Transport{
		Proxy:           http.ProxyFromEnvironment,
		DialContext:     (&net.Dialer{}).DialContext,
		TLSClientConfig: &tls.Config{InsecureSkipVerify: o.insecure}, //nolint:gosec // --insecure, warned
	}
	defer transport.CloseIdleConnections()

	start := time.Now()
	conn, resp, err := websocket.Dial(ctx, o.url, &websocket.DialOptions{
		HTTPClient:   &http.Client{Transport: transport},
		HTTPHeader:   o.header,
		Subprotocols: o.subprotocols,
	})
	if err != nil {
		if resp != nil && resp.StatusCode != http.StatusSwitchingProtocols {
			return nil, &cliutil.HTTPError{Status: resp.StatusCode, StatusText: http.StatusText(resp.StatusCode), Msg: "서버가 WebSocket 업그레이드를 거절했습니다"}
		}
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, &cliutil.NetworkError{Msg: fmt.Sprintf("연결이 제한 시간 %s를 넘었습니다", o.timeout), Err: context.DeadlineExceeded}
		}
		return nil, cliutil.Wrap(cliutil.RedactURLString(o.url)+"에 연결하지 못했습니다", err)
	}
	defer conn.CloseNow()
	// Messages larger than --max-bytes are cut in the result but still read
	// whole, so a large message does not kill the connection.
	conn.SetReadLimit(-1)

	res := &Result{
		URL:         cliutil.RedactURLString(o.url),
		Status:      resp.StatusCode,
		Subprotocol: conn.Subprotocol(),
		Headers:     cliutil.Headers(resp.Header, o.showSecrets),
		ConnectMs:   cliutil.Ms(time.Since(start)),
		Messages:    []Message{},
	}
	if resp.TLS != nil {
		res.TLS = cliutil.NewTLSInfo(resp.TLS, !o.insecure, false, time.Now())
	}
	if o.insecure {
		res.Warnings = append(res.Warnings, "insecure: TLS 인증서를 검증하지 않았습니다")
	}

	typ := websocket.MessageText
	if o.binary {
		typ = websocket.MessageBinary
	}
	for _, m := range o.sends {
		if err := conn.Write(ctx, typ, m); err != nil {
			if closed := closeOf(err); closed != nil {
				res.Closed = closed
				break
			}
			return nil, cliutil.Wrap("메시지를 보내지 못했습니다", err)
		}
		res.Sent++
	}

	for res.Closed == nil && len(res.Messages) < o.count {
		mt, r, err := conn.Reader(ctx)
		if err == nil {
			var b []byte
			var truncated bool
			b, truncated, err = cliutil.ReadLimited(r, int64(o.maxSize))
			if err == nil {
				_, err = io.Copy(io.Discard, r)
			}
			if err == nil {
				kind := "text"
				if mt == websocket.MessageBinary {
					kind = "binary"
				}
				res.Messages = append(res.Messages, Message{Type: kind, Payload: cliutil.NewPayload(b, truncated)})
				continue
			}
		}
		if closed := closeOf(err); closed != nil {
			res.Closed = closed
			break
		}
		if errors.Is(err, context.DeadlineExceeded) || ctx.Err() != nil {
			res.TimedOut = true
			break
		}
		return nil, cliutil.Wrap("메시지를 받지 못했습니다", err)
	}

	if res.Closed == nil && !res.TimedOut {
		_ = conn.Close(websocket.StatusNormalClosure, "")
	}
	res.TotalMs = cliutil.Ms(time.Since(start))
	return res, nil
}

func closeOf(err error) *Closed {
	var ce websocket.CloseError
	if errors.As(err, &ce) {
		return &Closed{Code: int(ce.Code), Reason: ce.Reason}
	}
	return nil
}
