// @author Seok Kyun. Choi.
// @since 2026-11-04

// Package sockcmd implements "client-cli tcp" and "client-cli udp".
package sockcmd

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
	"time"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/client/internal/cli/cliutil"
)

// DefaultMaxBytes caps what tcp/udp read back.
const DefaultMaxBytes = 64 << 10

// TCPResult is the data part of the tcp success envelope.
type TCPResult struct {
	Address    string           `json:"address"`
	RemoteAddr string           `json:"remote_addr"`
	LocalAddr  string           `json:"local_addr"`
	ConnectMs  float64          `json:"connect_ms"`
	SentBytes  int              `json:"sent_bytes"`
	Received   *cliutil.Payload `json:"received,omitempty"`
	// ClosedByPeer is true when the peer closed the connection (EOF) before
	// --max-bytes or --read-timeout ended the read.
	ClosedByPeer bool    `json:"closed_by_peer"`
	TotalMs      float64 `json:"total_ms"`
}

// NewTCPCommand returns the tcp command.
func NewTCPCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "tcp <host:port>",
		Short: "TCP 연결을 확인하고(연결 시간), --send로 보낸 뒤 응답을 읽는다",
		Long: `host:port에 TCP로 연결해 연결 시간을 잰다.

--send를 주면 그 바이트를 보낸 뒤 응답을 읽는다. --recv만 주면 보내지 않고 읽는다(SSH·SMTP 배너 등).
읽기는 --max-bytes를 채우거나, 상대가 닫거나(closed_by_peer), --read-timeout 동안 새 바이트가 없으면 끝난다.
읽기 대기 시간이 다 된 것은 오류가 아니다. 받은 바이트가 UTF-8이 아니면 base64로 담는다.`,
		Example: `  client-cli tcp db.internal:5432 --agent
  client-cli tcp 127.0.0.1:6379 --send $'PING\r\n' --agent
  client-cli tcp mail.example.com:25 --recv --agent
  client-cli tcp 127.0.0.1:9000 --send @./req.bin --max-bytes 1024`,
		Args: cobra.ExactArgs(1),
		RunE: runTCP,
	}
	f := cmd.Flags()
	f.String("send", "", "보낼 내용 — 문자열, @경로는 파일, @-는 표준 입력")
	f.Bool("recv", false, "보내지 않아도 응답을 읽는다")
	f.Int("max-bytes", DefaultMaxBytes, "읽을 최대 바이트")
	f.Duration("timeout", 10*time.Second, "연결 제한 시간")
	f.Duration("read-timeout", 2*time.Second, "새 바이트를 기다리는 시간 (지나면 읽기를 끝낸다)")
	return cmd
}

type sockOpts struct {
	addr        string
	send        []byte
	sendSet     bool
	recv        bool
	maxBytes    int
	timeout     time.Duration
	readTimeout time.Duration
}

func readSockOpts(cmd *cobra.Command, addr string) (*sockOpts, error) {
	f := cmd.Flags()
	if _, port, err := net.SplitHostPort(addr); err != nil || port == "" {
		return nil, fmt.Errorf("주소 %q는 host:port 모양이어야 합니다 (IPv6는 [::1]:80)", addr)
	} else if p, err := strconv.Atoi(port); err != nil || p < 1 || p > 65535 {
		return nil, fmt.Errorf("포트 %q가 올바르지 않습니다 (1-65535)", port)
	}
	o := &sockOpts{addr: addr}
	if f.Changed("send") {
		v, _ := f.GetString("send")
		b, err := cliutil.LoadArg(v, cmd.InOrStdin())
		if err != nil {
			return nil, err
		}
		o.send, o.sendSet = b, true
	}
	if f.Lookup("recv") != nil {
		o.recv, _ = f.GetBool("recv")
	}
	o.maxBytes, _ = f.GetInt("max-bytes")
	o.timeout, _ = f.GetDuration("timeout")
	o.readTimeout, _ = f.GetDuration("read-timeout")
	if o.maxBytes <= 0 {
		return nil, errors.New("--max-bytes는 0보다 커야 합니다")
	}
	if o.timeout <= 0 || o.readTimeout <= 0 {
		return nil, errors.New("--timeout·--read-timeout은 0보다 커야 합니다")
	}
	return o, nil
}

func runTCP(cmd *cobra.Command, args []string) error {
	o, err := readSockOpts(cmd, args[0])
	if err != nil {
		return err
	}
	res, err := TCP(cmd.Context(), o)
	if err != nil {
		return err
	}
	kv := cliutil.KV{
		{"주소", res.Address},
		{"원격", res.RemoteAddr},
		{"연결", fmt.Sprintf("%.3fms", res.ConnectMs)},
	}
	if o.sendSet {
		kv = append(kv, [2]string{"보냄", fmt.Sprintf("%d바이트", res.SentBytes)})
	}
	if res.Received != nil {
		kv = append(kv, receivedRows(res.Received)...)
		kv = append(kv, [2]string{"상대가 닫음", strconv.FormatBool(res.ClosedByPeer)})
	}
	return cliutil.WriteResult(cmd, res, kv)
}

func receivedRows(p *cliutil.Payload) cliutil.KV {
	kv := cliutil.KV{{"받음", fmt.Sprintf("%d바이트 (%s, 잘림 %t)", p.Bytes, p.Encoding, p.Truncated)}}
	if p.Bytes > 0 {
		kv = append(kv, [2]string{"내용", fmt.Sprintf("%q", p.Data)})
	}
	return kv
}

// TCP connects, optionally sends and reads.
func TCP(ctx context.Context, o *sockOpts) (*TCPResult, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	start := time.Now()
	d := net.Dialer{Timeout: o.timeout}
	conn, err := d.DialContext(ctx, "tcp", o.addr)
	if err != nil {
		return nil, cliutil.Wrap(o.addr+"에 연결하지 못했습니다", err)
	}
	defer conn.Close()
	res := &TCPResult{
		Address:    o.addr,
		RemoteAddr: conn.RemoteAddr().String(),
		LocalAddr:  conn.LocalAddr().String(),
		ConnectMs:  cliutil.Ms(time.Since(start)),
	}
	if o.sendSet {
		_ = conn.SetWriteDeadline(time.Now().Add(o.timeout))
		n, err := conn.Write(o.send)
		res.SentBytes = n
		if err != nil {
			return nil, cliutil.Wrap("보내는 중 실패했습니다", err)
		}
	}
	if o.sendSet || o.recv {
		buf, closed, truncated, err := readUntilIdle(conn, o.maxBytes, o.readTimeout)
		if err != nil {
			return nil, cliutil.Wrap("받는 중 실패했습니다", err)
		}
		p := cliutil.NewPayload(buf, truncated)
		res.Received = &p
		res.ClosedByPeer = closed
	}
	res.TotalMs = cliutil.Ms(time.Since(start))
	return res, nil
}

// readUntilIdle reads until max bytes, EOF, or idle for readTimeout. Running
// out of the idle wait is the normal end, not an error.
func readUntilIdle(conn net.Conn, max int, idle time.Duration) (buf []byte, closed, truncated bool, err error) {
	chunk := make([]byte, 32<<10)
	for len(buf) < max {
		_ = conn.SetReadDeadline(time.Now().Add(idle))
		n, rerr := conn.Read(chunk)
		buf = append(buf, chunk[:n]...)
		if rerr == nil {
			continue
		}
		if errors.Is(rerr, io.EOF) {
			return trim(buf, max), true, len(buf) > max, nil
		}
		if errors.Is(rerr, os.ErrDeadlineExceeded) {
			return trim(buf, max), false, len(buf) > max, nil
		}
		return nil, false, false, rerr
	}
	return trim(buf, max), false, true, nil
}

func trim(b []byte, max int) []byte {
	if len(b) > max {
		return b[:max]
	}
	return b
}
