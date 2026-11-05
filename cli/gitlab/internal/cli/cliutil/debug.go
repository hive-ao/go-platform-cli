// @author Seok Kyun. Choi.
// @since 2026-11-05
package cliutil

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const redacted = "[REDACTED]"

// tokenQueryParams are the query parameters GitLab accepts as credentials.
var tokenQueryParams = []string{"private_token", "job_token", "access_token"}

// tokenHeaders are the request headers go-gitlab puts the token in.
var tokenHeaders = []string{"PRIVATE-TOKEN", "JOB-TOKEN", "Authorization"}

// EnableHTTPDebug makes every HTTP request sent through http.DefaultTransport
// print its method, URL, status code and response body to w (--debug).
// The GitLab client built by api.NewClient uses http.DefaultTransport, so
// this covers every command without touching each call site. Headers are
// not printed, and token query parameters plus the token value itself are
// replaced with [REDACTED] in the URL and body. It returns a function that
// restores the previous transport.
func EnableHTTPDebug(w io.Writer) (restore func()) {
	prev := http.DefaultTransport
	http.DefaultTransport = &debugTransport{base: prev, w: w}
	return func() { http.DefaultTransport = prev }
}

type debugTransport struct {
	base http.RoundTripper
	w    io.Writer
}

func (t *debugTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	secrets := requestSecrets(req)
	target := redact(redactURL(req.URL), secrets)

	resp, err := t.base.RoundTrip(req)
	if err != nil {
		fmt.Fprintf(t.w, "[debug] %s %s → %s\n", req.Method, target, redact(err.Error(), secrets))
		return nil, err
	}

	body, readErr := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	resp.Body = io.NopCloser(bytes.NewReader(body))

	fmt.Fprintf(t.w, "[debug] %s %s → %s\n", req.Method, target, resp.Status)
	if readErr != nil {
		fmt.Fprintf(t.w, "[debug] 응답 본문을 읽을 수 없습니다: %v\n", readErr)
	}
	if len(body) > 0 {
		fmt.Fprintf(t.w, "%s\n", redact(string(body), secrets))
	}
	return resp, readErr
}

// requestSecrets collects the token values carried by req so they can be
// masked wherever they appear in the debug output.
func requestSecrets(req *http.Request) []string {
	var secrets []string
	for _, h := range tokenHeaders {
		for _, v := range req.Header.Values(h) {
			if _, tok, ok := strings.Cut(v, " "); ok && strings.EqualFold(h, "Authorization") {
				v = tok
			}
			if v != "" {
				secrets = append(secrets, v)
			}
		}
	}
	q := req.URL.Query()
	for _, p := range tokenQueryParams {
		for _, v := range q[p] {
			if v != "" {
				secrets = append(secrets, v)
			}
		}
	}
	return secrets
}

// redactURL renders u with credential query parameters masked.
func redactURL(u *url.URL) string {
	c := *u
	q := c.Query()
	changed := false
	for _, p := range tokenQueryParams {
		if _, ok := q[p]; ok {
			q.Set(p, redacted)
			changed = true
		}
	}
	if changed {
		c.RawQuery = q.Encode()
	}
	if c.User != nil {
		c.User = url.User(c.User.Username())
	}
	return c.String()
}

func redact(s string, secrets []string) string {
	for _, v := range secrets {
		s = strings.ReplaceAll(s, v, redacted)
	}
	return s
}
