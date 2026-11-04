// @author Seok Kyun. Choi.
// @since 2026-11-04

// Package dnscmd implements "client-cli dns <name>".
package dnscmd

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/client/internal/cli/cliutil"
)

// Types are the record types dns looks up.
var Types = []string{"A", "AAAA", "CNAME", "MX", "TXT", "NS", "SRV", "PTR"}

// Result is the data part of the dns success envelope.
type Result struct {
	Name    string   `json:"name"`
	Type    string   `json:"type"`
	Server  string   `json:"server"`
	Records []Record `json:"records"`
	// NotFound is true when the server answered that the name has no record
	// of this type (NXDOMAIN or an empty answer). That is an answer, not a
	// failure, so it is a success with no records.
	NotFound bool    `json:"not_found"`
	Ms       float64 `json:"ms"`
}

// Record is one answer. Value is the address, host name or text; MX carries
// Priority, SRV Priority·Weight·Port.
type Record struct {
	Value    string `json:"value"`
	Priority *int   `json:"priority,omitempty"`
	Weight   *int   `json:"weight,omitempty"`
	Port     *int   `json:"port,omitempty"`
}

// NewCommand returns the dns command.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "dns <name>",
		Short: "DNS 레코드를 조회한다 (A·AAAA·CNAME·MX·TXT·NS·SRV·PTR)",
		Long: `이름 하나의 DNS 레코드를 조회한다. PTR은 IP 주소를 받는다.

--server를 주면 그 서버(ip:port, 포트를 빼면 53)에 직접 묻는다. 없으면 시스템 설정(/etc/resolv.conf)의 서버.
이름이나 그 종류의 레코드가 없으면(NXDOMAIN·빈 응답) not_found: true인 성공 결과다.
서버 무응답·거절·제한 시간 초과는 network 오류(exit 6)다.`,
		Example: `  client-cli dns example.com --agent
  client-cli dns example.com --type MX --server 1.1.1.1 --agent
  client-cli dns _sip._tcp.example.com --type SRV
  client-cli dns 8.8.8.8 --type PTR`,
		Args: cobra.ExactArgs(1),
		RunE: run,
	}
	f := cmd.Flags()
	f.String("type", "A", "레코드 종류: "+strings.Join(Types, "·"))
	f.String("server", "", "물어볼 DNS 서버 ip[:port] (기본: 시스템 설정)")
	f.Duration("timeout", 10*time.Second, "조회 제한 시간")
	return cmd
}

func run(cmd *cobra.Command, args []string) error {
	name := strings.TrimSpace(args[0])
	typ, _ := cmd.Flags().GetString("type")
	typ = strings.ToUpper(strings.TrimSpace(typ))
	ok := false
	for _, t := range Types {
		ok = ok || t == typ
	}
	if !ok {
		return fmt.Errorf("--type %q는 지원하지 않습니다 — %s 중 하나", typ, strings.Join(Types, "·"))
	}
	if name == "" {
		return errors.New("이름이 비었습니다")
	}
	server, _ := cmd.Flags().GetString("server")
	if server != "" {
		if _, _, err := net.SplitHostPort(server); err != nil {
			server = net.JoinHostPort(strings.Trim(server, "[]"), "53")
		}
		host, _, _ := net.SplitHostPort(server)
		if _, err := netip.ParseAddr(host); err != nil {
			return fmt.Errorf("--server %q는 IP 주소[:포트]여야 합니다", server)
		}
	}
	timeout, _ := cmd.Flags().GetDuration("timeout")
	if timeout <= 0 {
		return errors.New("--timeout은 0보다 커야 합니다")
	}
	if typ == "PTR" {
		if _, err := netip.ParseAddr(name); err != nil {
			return fmt.Errorf("PTR은 IP 주소를 받습니다: %q", name)
		}
	}

	res, err := Lookup(cmd.Context(), name, typ, server, timeout)
	if err != nil {
		return err
	}
	kv := cliutil.KV{}
	for _, r := range res.Records {
		v := r.Value
		if r.Priority != nil {
			v = fmt.Sprintf("%s (priority %d", v, *r.Priority)
			if r.Weight != nil {
				v += fmt.Sprintf(", weight %d, port %d", *r.Weight, *r.Port)
			}
			v += ")"
		}
		kv = append(kv, [2]string{res.Type, v})
	}
	if len(kv) == 0 {
		kv = append(kv, [2]string{res.Type, "(레코드 없음)"})
	}
	return cliutil.WriteResult(cmd, res, kv)
}

// Lookup resolves name. server is "ip:port" or "" for the system resolver.
func Lookup(ctx context.Context, name, typ, server string, timeout time.Duration) (*Result, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	r := &net.Resolver{PreferGo: true}
	shown := "system"
	if server != "" {
		shown = server
		r.Dial = func(ctx context.Context, network, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, network, server)
		}
	}

	res := &Result{Name: name, Type: typ, Server: shown, Records: []Record{}}
	start := time.Now()
	var err error
	add := func(v string) { res.Records = append(res.Records, Record{Value: v}) }
	switch typ {
	case "A", "AAAA":
		network := "ip4"
		if typ == "AAAA" {
			network = "ip6"
		}
		var ips []netip.Addr
		ips, err = r.LookupNetIP(ctx, network, name)
		for _, ip := range ips {
			add(ip.Unmap().String())
		}
	case "CNAME":
		var c string
		c, err = r.LookupCNAME(ctx, name)
		if err == nil {
			add(c)
		}
	case "MX":
		var mxs []*net.MX
		mxs, err = r.LookupMX(ctx, name)
		for _, mx := range mxs {
			p := int(mx.Pref)
			res.Records = append(res.Records, Record{Value: mx.Host, Priority: &p})
		}
	case "TXT":
		var txts []string
		txts, err = r.LookupTXT(ctx, name)
		for _, t := range txts {
			add(t)
		}
	case "NS":
		var nss []*net.NS
		nss, err = r.LookupNS(ctx, name)
		for _, ns := range nss {
			add(ns.Host)
		}
	case "SRV":
		var srvs []*net.SRV
		_, srvs, err = r.LookupSRV(ctx, "", "", name)
		for _, s := range srvs {
			p, w, port := int(s.Priority), int(s.Weight), int(s.Port)
			res.Records = append(res.Records, Record{Value: s.Target, Priority: &p, Weight: &w, Port: &port})
		}
	case "PTR":
		var names []string
		names, err = r.LookupAddr(ctx, name)
		for _, n := range names {
			add(n)
		}
	}
	res.Ms = cliutil.Ms(time.Since(start))
	if err != nil {
		var dnsErr *net.DNSError
		if errors.As(err, &dnsErr) && dnsErr.IsNotFound {
			res.Records, res.NotFound = []Record{}, true
			return res, nil
		}
		return nil, cliutil.Wrap(fmt.Sprintf("%s %s 조회 실패", name, typ), err)
	}
	return res, nil
}
