// @author Seok Kyun. Choi.
// @since 2026-11-04
package sockcmd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"net"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/client/internal/cli/cliutil"
)

// UDPResult is the data part of the udp success envelope.
type UDPResult struct {
	Address    string            `json:"address"`
	RemoteAddr string            `json:"remote_addr"`
	LocalAddr  string            `json:"local_addr"`
	SentBytes  int               `json:"sent_bytes"`
	Received   []cliutil.Payload `json:"received"`
	// TimedOut is true when fewer than --count datagrams arrived within
	// --read-timeout. UDP has no connection, so silence is a result, not an
	// error.
	TimedOut bool    `json:"timed_out"`
	TotalMs  float64 `json:"total_ms"`
}

// NewUDPCommand returns the udp command.
func NewUDPCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "udp <host:port> --send <내용>",
		Short: "UDP 데이터그램을 보내고 응답 데이터그램을 받는다",
		Long: `host:port로 --send 데이터그램 하나를 보내고 응답을 --count개까지 받는다.

UDP는 연결이 없어 응답이 없을 수 있다. --read-timeout 안에 오지 않으면 timed_out: true인 성공 결과다.
상대 포트가 닫혀 ICMP로 거절되면 network 오류다. 데이터그램은 --max-bytes에서 자른다.`,
		Example: `  client-cli udp 127.0.0.1:9999 --send ping --agent
  client-cli udp 10.0.0.5:161 --send @./snmp-get.bin --read-timeout 1s --agent`,
		Args: cobra.ExactArgs(1),
		RunE: runUDP,
	}
	f := cmd.Flags()
	f.String("send", "", "보낼 데이터그램 — 문자열, @경로는 파일, @-는 표준 입력 (필수)")
	f.Int("count", 1, "받을 데이터그램 수")
	f.Int("max-bytes", DefaultMaxBytes, "데이터그램 하나의 최대 바이트")
	f.Duration("timeout", 10*time.Second, "주소 확인·소켓 준비 제한 시간")
	f.Duration("read-timeout", 2*time.Second, "응답 데이터그램을 기다리는 시간")
	_ = cmd.MarkFlagRequired("send")
	return cmd
}

func runUDP(cmd *cobra.Command, args []string) error {
	o, err := readSockOpts(cmd, args[0])
	if err != nil {
		return err
	}
	count, _ := cmd.Flags().GetInt("count")
	if count < 1 {
		return errors.New("--count는 1 이상이어야 합니다")
	}
	res, err := UDP(cmd.Context(), o, count)
	if err != nil {
		return err
	}
	kv := cliutil.KV{
		{"주소", res.Address},
		{"원격", res.RemoteAddr},
		{"보냄", fmt.Sprintf("%d바이트", res.SentBytes)},
		{"받은 수", strconv.Itoa(len(res.Received))},
		{"대기 시간 다 됨", strconv.FormatBool(res.TimedOut)},
	}
	for i := range res.Received {
		kv = append(kv, receivedRows(&res.Received[i])...)
	}
	return cliutil.WriteResult(cmd, res, kv)
}

// UDP sends one datagram and reads up to count replies.
func UDP(ctx context.Context, o *sockOpts, count int) (*UDPResult, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	start := time.Now()
	d := net.Dialer{Timeout: o.timeout}
	conn, err := d.DialContext(ctx, "udp", o.addr)
	if err != nil {
		return nil, cliutil.Wrap(o.addr+"로 보낼 소켓을 열지 못했습니다", err)
	}
	defer conn.Close()
	res := &UDPResult{
		Address:    o.addr,
		RemoteAddr: conn.RemoteAddr().String(),
		LocalAddr:  conn.LocalAddr().String(),
		Received:   []cliutil.Payload{},
	}
	n, err := conn.Write(o.send)
	res.SentBytes = n
	if err != nil {
		return nil, cliutil.Wrap("보내는 중 실패했습니다", err)
	}
	buf := make([]byte, o.maxBytes+1)
	deadline := time.Now().Add(o.readTimeout)
	_ = conn.SetReadDeadline(deadline)
	for len(res.Received) < count {
		n, err := conn.Read(buf)
		if errors.Is(err, os.ErrDeadlineExceeded) {
			res.TimedOut = true
			break
		}
		if err != nil {
			return nil, cliutil.Wrap("받는 중 실패했습니다", err)
		}
		truncated := n > o.maxBytes
		res.Received = append(res.Received, cliutil.NewPayload(append([]byte(nil), trim(buf[:n], o.maxBytes)...), truncated))
	}
	res.TotalMs = cliutil.Ms(time.Since(start))
	return res, nil
}
