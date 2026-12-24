// @author Seok Kyun. Choi.
// @since 2026-11-05
package cliutil

import (
	"bytes"
	"encoding/json"
	"errors"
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
// replaced with [REDACTED] in the URL and body. CI variable values and
// *token fields in response bodies are masked too (see maskBody). Only the
// printed text changes; the caller receives the original body. It returns a
// function that restores the previous transport.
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
		fmt.Fprintf(t.w, "%s\n", redact(maskBody(req.URL.Path, body), secrets))
	}
	return resp, readErr
}

// secretPaths are the endpoints whose responses carry secrets; a body from
// one of them that cannot be parsed is not printed at all.
var secretPaths = []string{"/variables", "/triggers", "/pipeline_schedules"}

// maskBody returns the printable form of a response body. In JSON it masks
// every "token"/"*_token" string, and every "value" that is a CI variable's:
// any under a /variables path, or one next to "key" and "variable_type".
// A body with nothing to mask is returned unchanged.
func maskBody(path string, body []byte) string {
	doc, err := decodeJSON(body)
	if err != nil {
		for _, p := range secretPaths {
			if strings.Contains(path, p) {
				return fmt.Sprintf("[debug] 비밀 값이 있을 수 있는 응답이라 본문을 생략합니다 (%d바이트)", len(body))
			}
		}
		return string(body)
	}
	if !maskJSON(doc, strings.Contains(path, "/variables")) {
		return string(body)
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(doc); err != nil {
		return fmt.Sprintf("[debug] 본문을 가려 쓸 수 없어 생략합니다 (%d바이트)", len(body))
	}
	return strings.TrimSuffix(buf.String(), "\n")
}

// decodeJSON parses body as exactly one JSON document, keeping numbers as
// written.
func decodeJSON(body []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	var doc any
	if err := dec.Decode(&doc); err != nil {
		return nil, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, errors.New("trailing data after JSON")
	}
	return doc, nil
}

// maskJSON masks secrets in v in place and reports whether anything changed.
func maskJSON(v any, variables bool) bool {
	changed := false
	switch t := v.(type) {
	case []any:
		for _, e := range t {
			changed = maskJSON(e, variables) || changed
		}
	case map[string]any:
		_, hasKey := t["key"]
		_, hasType := t["variable_type"]
		isVariable := variables || (hasKey && hasType)
		for name, e := range t {
			_, isString := e.(string)
			switch {
			case name == "value" && isVariable && e != nil,
				(name == "token" || strings.HasSuffix(name, "_token")) && isString:
				t[name] = redacted
				changed = true
			default:
				changed = maskJSON(e, variables) || changed
			}
		}
	}
	return changed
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
