// @author Seok Kyun. Choi.
// @since 2026-11-04
package cliutil

import (
	"crypto/tls"
	"crypto/x509"
	"math"
	"time"
)

// TLSInfo describes a finished TLS handshake.
type TLSInfo struct {
	Version    string  `json:"version"`
	Cipher     string  `json:"cipher"`
	ALPN       string  `json:"alpn,omitempty"`
	ServerName string  `json:"server_name,omitempty"`
	Verified   bool    `json:"verified"`
	Leaf       *Cert   `json:"certificate,omitempty"`
	Chain      []*Cert `json:"chain,omitempty"`
}

// Cert describes one certificate.
type Cert struct {
	Subject   string   `json:"subject"`
	Issuer    string   `json:"issuer"`
	SANs      []string `json:"sans,omitempty"`
	Serial    string   `json:"serial"`
	NotBefore string   `json:"not_before"`
	NotAfter  string   `json:"not_after"`
	DaysLeft  int      `json:"days_left"`
	IsCA      bool     `json:"is_ca"`
}

// NewTLSInfo summarizes st. verified says whether the peer chain was checked
// (false with --insecure). withChain adds every peer certificate.
func NewTLSInfo(st *tls.ConnectionState, verified, withChain bool, now time.Time) *TLSInfo {
	if st == nil {
		return nil
	}
	info := &TLSInfo{
		Version:    tls.VersionName(st.Version),
		Cipher:     tls.CipherSuiteName(st.CipherSuite),
		ALPN:       st.NegotiatedProtocol,
		ServerName: st.ServerName,
		Verified:   verified,
	}
	if len(st.PeerCertificates) > 0 {
		info.Leaf = NewCert(st.PeerCertificates[0], now)
	}
	if withChain {
		for _, c := range st.PeerCertificates {
			info.Chain = append(info.Chain, NewCert(c, now))
		}
	}
	return info
}

// NewCert summarizes c. DaysLeft is negative for an expired certificate.
func NewCert(c *x509.Certificate, now time.Time) *Cert {
	out := &Cert{
		Subject:   c.Subject.String(),
		Issuer:    c.Issuer.String(),
		Serial:    c.SerialNumber.Text(16),
		NotBefore: c.NotBefore.UTC().Format(time.RFC3339),
		NotAfter:  c.NotAfter.UTC().Format(time.RFC3339),
		DaysLeft:  int(math.Floor(c.NotAfter.Sub(now).Hours() / 24)),
		IsCA:      c.IsCA,
	}
	out.SANs = append(out.SANs, c.DNSNames...)
	for _, ip := range c.IPAddresses {
		out.SANs = append(out.SANs, ip.String())
	}
	for _, u := range c.URIs {
		out.SANs = append(out.SANs, u.String())
	}
	out.SANs = append(out.SANs, c.EmailAddresses...)
	return out
}

// Ms converts d to milliseconds with microsecond precision.
func Ms(d time.Duration) float64 {
	return float64(d.Microseconds()) / 1000
}

// KV is a two-column human table (항목 · 값).
type KV [][2]string

// Header implements output.Tabler.
func (kv KV) Header() []string { return []string{"항목", "값"} }

// Rows implements output.Tabler.
func (kv KV) Rows() [][]string {
	out := make([][]string, len(kv))
	for i, r := range kv {
		out[i] = []string{r[0], r[1]}
	}
	return out
}
