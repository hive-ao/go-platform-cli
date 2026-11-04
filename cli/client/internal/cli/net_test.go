// @author Seok Kyun. Choi.
// @since 2026-11-04
package cli

import (
	"context"
	"encoding/binary"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func tcpServer(t *testing.T, handle func(net.Conn)) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				handle(c)
			}()
		}
	}()
	return ln.Addr().String()
}

func TestTCP(t *testing.T) {
	// Echoes one read, then closes.
	echo := tcpServer(t, func(c net.Conn) {
		buf := make([]byte, 1024)
		n, _ := c.Read(buf)
		_, _ = c.Write(buf[:n])
	})
	env, code, _ := agentRun(t, "tcp", echo, "--send", "hello")
	wantSuccess(t, env, code)
	if get(env.Data, "received", "data") != "hello" || get(env.Data, "sent_bytes") != float64(5) || get(env.Data, "closed_by_peer") != true {
		t.Errorf("echo: %v", env.Data)
	}

	// Connect only.
	env, code, _ = agentRun(t, "tcp", echo)
	wantSuccess(t, env, code)
	if get(env.Data, "received") != nil || get(env.Data, "connect_ms") == nil {
		t.Errorf("connect only: %v", env.Data)
	}

	// Banner that stays open: read ends on idle, cut at --max-bytes.
	banner := tcpServer(t, func(c net.Conn) {
		_, _ = c.Write([]byte("220 hello banner\r\n"))
		time.Sleep(2 * time.Second)
	})
	env, code, _ = agentRun(t, "tcp", banner, "--recv", "--read-timeout", "200ms", "--max-bytes", "3")
	wantSuccess(t, env, code)
	if get(env.Data, "received", "data") != "220" || get(env.Data, "received", "truncated") != true {
		t.Errorf("banner: %v", get(env.Data, "received"))
	}
	env, code, _ = agentRun(t, "tcp", banner, "--recv", "--read-timeout", "200ms")
	wantSuccess(t, env, code)
	if get(env.Data, "received", "data") != "220 hello banner\r\n" || get(env.Data, "closed_by_peer") != false {
		t.Errorf("banner idle: %v", env.Data)
	}

	env, code, _ = agentRun(t, "tcp", "127.0.0.1:1")
	wantError(t, env, code, "network", 6)
	env, code, _ = agentRun(t, "tcp", "noport")
	wantError(t, env, code, "usage", 1)
}

func TestUDP(t *testing.T) {
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = pc.Close() })
	go func() {
		buf := make([]byte, 2048)
		for {
			n, addr, err := pc.ReadFrom(buf)
			if err != nil {
				return
			}
			if string(buf[:n]) == "quiet" {
				continue
			}
			_, _ = pc.WriteTo(buf[:n], addr)
		}
	}()
	env, code, _ := agentRun(t, "udp", pc.LocalAddr().String(), "--send", "ping")
	wantSuccess(t, env, code)
	if get(env.Data, "received", 0, "data") != "ping" || get(env.Data, "timed_out") != false {
		t.Errorf("udp echo: %v", env.Data)
	}
	env, code, _ = agentRun(t, "udp", pc.LocalAddr().String(), "--send", "quiet", "--read-timeout", "200ms")
	wantSuccess(t, env, code)
	if get(env.Data, "timed_out") != true || len(get(env.Data, "received").([]any)) != 0 {
		t.Errorf("udp silence: %v", env.Data)
	}
	env, code, _ = agentRun(t, "udp", pc.LocalAddr().String())
	wantError(t, env, code, "usage", 1)
}

func TestTLSCommand(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	t.Cleanup(srv.Close)
	addr := strings.TrimPrefix(srv.URL, "https://")

	env, code, _ := agentRun(t, "tls", addr, "--servername", "example.com")
	wantSuccess(t, env, code)
	if get(env.Data, "verified") != false || get(env.Data, "verify_error") == nil {
		t.Errorf("self-signed must not verify: %v", env.Data)
	}
	if get(env.Data, "server_name") != "example.com" || get(env.Data, "version") == nil || get(env.Data, "chain", 0, "subject") == nil {
		t.Errorf("tls info: %v", env.Data)
	}
	sans, _ := get(env.Data, "chain", 0, "sans").([]any)
	found := false
	for _, s := range sans {
		found = found || s == "example.com"
	}
	if !found {
		t.Errorf("SANs %v lack example.com", sans)
	}
	if d, _ := get(env.Data, "certificate", "days_left").(float64); d <= 0 {
		t.Errorf("days_left = %v", get(env.Data, "certificate", "days_left"))
	}

	// A plain TCP server is not TLS: handshake fails → tls (35).
	plain := tcpServer(t, func(c net.Conn) {
		_, _ = c.Write([]byte("HTTP/1.1 400 Bad Request\r\n\r\n"))
	})
	env, code, _ = agentRun(t, "tls", plain)
	wantError(t, env, code, "tls", 35)

	env, code, _ = agentRun(t, "tls", "127.0.0.1:1")
	wantError(t, env, code, "network", 6)
}

// dnsServer answers A queries for "host.test." with 192.0.2.7 and everything
// else with NXDOMAIN.
func dnsServer(t *testing.T) string {
	t.Helper()
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = pc.Close() })
	go func() {
		buf := make([]byte, 1500)
		for {
			n, addr, err := pc.ReadFrom(buf)
			if err != nil {
				return
			}
			q := buf[:n]
			if len(q) < 12 {
				continue
			}
			// Question: labels from offset 12, then type and class.
			i := 12
			var labels []string
			for i < len(q) && q[i] != 0 {
				l := int(q[i])
				labels = append(labels, string(q[i+1:i+1+l]))
				i += 1 + l
			}
			end := i + 1 + 4
			if end > len(q) {
				continue
			}
			qtype := binary.BigEndian.Uint16(q[i+1:])
			name := strings.ToLower(strings.Join(labels, "."))

			resp := make([]byte, 12, 512)
			copy(resp, q[:2])
			resp[2], resp[3] = 0x81, 0x80 // response, RD, RA, NOERROR
			binary.BigEndian.PutUint16(resp[4:], 1)
			resp = append(resp, q[12:end]...)
			if name == "host.test" && qtype == 1 {
				binary.BigEndian.PutUint16(resp[6:], 1)
				resp = append(resp, 0xc0, 0x0c, 0, 1, 0, 1, 0, 0, 0, 60, 0, 4, 192, 0, 2, 7)
			} else {
				resp[3] = 0x83 // NXDOMAIN
			}
			_, _ = pc.WriteTo(resp, addr)
		}
	}()
	return pc.LocalAddr().String()
}

func TestDNS(t *testing.T) {
	server := dnsServer(t)
	env, code, _ := agentRun(t, "dns", "host.test.", "--server", server)
	wantSuccess(t, env, code)
	if get(env.Data, "records", 0, "value") != "192.0.2.7" || get(env.Data, "server") != server {
		t.Errorf("A: %v", env.Data)
	}
	env, code, _ = agentRun(t, "dns", "missing.test.", "--server", server)
	wantSuccess(t, env, code)
	if get(env.Data, "not_found") != true {
		t.Errorf("NXDOMAIN: %v", env.Data)
	}
	env, code, _ = agentRun(t, "dns", "host.test.", "--type", "BOGUS")
	wantError(t, env, code, "usage", 1)
	env, code, _ = agentRun(t, "dns", "host.test.", "--type", "PTR")
	wantError(t, env, code, "usage", 1)
	env, code, _ = agentRun(t, "dns", "host.test.", "--server", "not-an-ip")
	wantError(t, env, code, "usage", 1)

	// Nobody answers: timeout → network.
	silent, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = silent.Close() })
	env, code, _ = agentRun(t, "dns", "host.test.", "--server", silent.LocalAddr().String(), "--timeout", "300ms")
	wantError(t, env, code, "network", 6)
}

func TestWebSocket(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/deny" {
			http.Error(w, "no", http.StatusForbidden)
			return
		}
		c, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer c.CloseNow()
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		for {
			typ, b, err := c.Read(ctx)
			if err != nil {
				return
			}
			if string(b) == "bye" {
				_ = c.Close(websocket.StatusGoingAway, "잘 가")
				return
			}
			if string(b) == "quiet" {
				continue
			}
			if err := c.Write(ctx, typ, b); err != nil {
				return
			}
		}
	}))
	t.Cleanup(srv.Close)
	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http")

	env, code, _ := agentRun(t, "ws", wsURL+"/echo", "--send", "a", "--send", "b")
	wantSuccess(t, env, code)
	if get(env.Data, "sent") != float64(2) || get(env.Data, "messages", 0, "data") != "a" || get(env.Data, "messages", 1, "data") != "b" ||
		get(env.Data, "messages", 0, "type") != "text" || get(env.Data, "status") != float64(101) {
		t.Errorf("echo: %v", env.Data)
	}

	env, code, _ = agentRun(t, "ws", wsURL+"/echo", "--send", "\x00\x01", "--binary")
	wantSuccess(t, env, code)
	if get(env.Data, "messages", 0, "type") != "binary" || get(env.Data, "messages", 0, "encoding") != "base64" {
		t.Errorf("binary: %v", env.Data)
	}

	env, code, _ = agentRun(t, "ws", wsURL+"/echo", "--send", "quiet", "--timeout", "300ms")
	wantSuccess(t, env, code)
	if get(env.Data, "timed_out") != true {
		t.Errorf("silence: %v", env.Data)
	}

	env, code, _ = agentRun(t, "ws", wsURL+"/echo", "--send", "bye")
	wantSuccess(t, env, code)
	if get(env.Data, "closed", "code") != float64(1001) || get(env.Data, "closed", "reason") != "잘 가" {
		t.Errorf("close: %v", env.Data)
	}

	env, code, _ = agentRun(t, "ws", wsURL+"/echo")
	wantSuccess(t, env, code)

	env, code, _ = agentRun(t, "ws", wsURL+"/deny")
	wantError(t, env, code, "http", 22)
	env, code, _ = agentRun(t, "ws", srv.URL)
	wantError(t, env, code, "usage", 1)
}
