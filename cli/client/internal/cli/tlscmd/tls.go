// @author Seok Kyun. Choi.
// @since 2026-11-04

// Package tlscmd implements "client-cli tls <host:port>".
package tlscmd

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/client/internal/cli/cliutil"
)

// Result is the data part of the tls success envelope.
type Result struct {
	Address     string  `json:"address"`
	RemoteAddr  string  `json:"remote_addr"`
	ServerName  string  `json:"server_name"`
	ConnectMs   float64 `json:"connect_ms"`
	HandshakeMs float64 `json:"handshake_ms"`
	*cliutil.TLSInfo
	// VerifyError says why the chain did not verify against the system roots
	// for ServerName. The handshake itself still succeeded, so the
	// certificates are reported — inspecting a broken certificate is the point.
	VerifyError string `json:"verify_error,omitempty"`
}

// NewCommand returns the tls command.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "tls <host:port>",
		Short: "TLS 핸드셰이크를 하고 버전·암호·인증서 체인(만료까지 남은 날)을 돌려준다",
		Long: `host:port에 TLS로 연결해 핸드셰이크 결과와 인증서 체인을 돌려준다(포트를 빼면 443).

인증서 검증(시스템 루트, --servername 또는 호스트 이름)에 실패해도 핸드셰이크가 됐으면 성공 결과다 —
verified: false와 verify_error에 이유를 담는다. 만료·자체 서명 인증서를 살펴보는 것이 이 명령의 쓰임이다.
핸드셰이크 자체가 실패하면 tls 오류(exit 35)다.`,
		Example: `  client-cli tls example.com:443 --agent
  client-cli tls 10.0.0.5:8443 --servername api.example.com --agent
  client-cli tls smtp.example.com:465 --alpn h2,http/1.1`,
		Args: cobra.ExactArgs(1),
		RunE: run,
	}
	f := cmd.Flags()
	f.String("servername", "", "SNI·검증에 쓸 서버 이름 (기본: 주소의 호스트)")
	f.StringSlice("alpn", nil, "제안할 ALPN 프로토콜 (예: h2,http/1.1)")
	f.Duration("timeout", 10*time.Second, "연결·핸드셰이크 제한 시간")
	return cmd
}

func run(cmd *cobra.Command, args []string) error {
	addr := args[0]
	if _, _, err := net.SplitHostPort(addr); err != nil {
		addr = net.JoinHostPort(strings.Trim(addr, "[]"), "443")
	}
	host, port, _ := net.SplitHostPort(addr)
	if p, err := strconv.Atoi(port); err != nil || p < 1 || p > 65535 || host == "" {
		return fmt.Errorf("주소 %q는 host:port 모양이어야 합니다", args[0])
	}
	sni, _ := cmd.Flags().GetString("servername")
	if sni == "" {
		sni = host
	}
	alpn, _ := cmd.Flags().GetStringSlice("alpn")
	timeout, _ := cmd.Flags().GetDuration("timeout")
	if timeout <= 0 {
		return errors.New("--timeout은 0보다 커야 합니다")
	}

	res, err := Handshake(cmd.Context(), addr, sni, alpn, timeout)
	if err != nil {
		return err
	}

	if !res.Verified && !cliutil.AgentMode(cmd) {
		fmt.Fprintf(cmd.ErrOrStderr(), "경고: 인증서 검증 실패 — %s\n", res.VerifyError)
	}
	kv := cliutil.KV{
		{"주소", res.Address},
		{"원격", res.RemoteAddr},
		{"서버 이름", res.ServerName},
		{"버전", res.Version},
		{"암호", res.Cipher},
		{"ALPN", res.ALPN},
		{"검증", strconv.FormatBool(res.Verified)},
	}
	for i, c := range res.Chain {
		p := fmt.Sprintf("[%d] ", i)
		kv = append(kv,
			[2]string{p + "주체", c.Subject},
			[2]string{p + "발급자", c.Issuer},
			[2]string{p + "SAN", strings.Join(c.SANs, ", ")},
			[2]string{p + "만료", fmt.Sprintf("%s (%d일 남음)", c.NotAfter, c.DaysLeft)},
		)
	}
	return cliutil.WriteResult(cmd, res, kv)
}

// Handshake connects to addr, completes a TLS handshake without letting
// crypto/tls reject the chain, then verifies the chain itself so a bad
// certificate is still described.
func Handshake(ctx context.Context, addr, sni string, alpn []string, timeout time.Duration) (*Result, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	start := time.Now()
	raw, err := (&net.Dialer{}).DialContext(ctx, "tcp", addr)
	if err != nil {
		return nil, cliutil.Wrap(addr+"에 연결하지 못했습니다", err)
	}
	defer raw.Close()
	connectMs := cliutil.Ms(time.Since(start))

	hs := time.Now()
	conn := tls.Client(raw, &tls.Config{
		ServerName:         sni,
		NextProtos:         alpn,
		InsecureSkipVerify: true, //nolint:gosec // verified below so a bad chain can still be reported
	})
	if err := conn.HandshakeContext(ctx); err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, &cliutil.NetworkError{Msg: fmt.Sprintf("핸드셰이크가 제한 시간 %s를 넘었습니다", timeout), Err: err}
		}
		var netErr net.Error
		if errors.As(err, &netErr) {
			return nil, cliutil.Wrap("TLS 핸드셰이크 중 연결이 끊겼습니다", err)
		}
		return nil, &cliutil.TLSError{Msg: "TLS 핸드셰이크 실패", Err: err}
	}
	handshakeMs := cliutil.Ms(time.Since(hs))
	st := conn.ConnectionState()

	verifyErr := verify(st.PeerCertificates, sni)
	res := &Result{
		Address:     addr,
		RemoteAddr:  raw.RemoteAddr().String(),
		ServerName:  sni,
		ConnectMs:   connectMs,
		HandshakeMs: handshakeMs,
		TLSInfo:     cliutil.NewTLSInfo(&st, verifyErr == nil, true, time.Now()),
	}
	if verifyErr != nil {
		res.VerifyError = verifyErr.Error()
	}
	return res, nil
}

func verify(certs []*x509.Certificate, name string) error {
	if len(certs) == 0 {
		return errors.New("서버가 인증서를 보내지 않았습니다")
	}
	inter := x509.NewCertPool()
	for _, c := range certs[1:] {
		inter.AddCert(c)
	}
	_, err := certs[0].Verify(x509.VerifyOptions{DNSName: name, Intermediates: inter})
	return err
}
