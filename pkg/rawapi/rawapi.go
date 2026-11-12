// Package rawapi is the shared core of every CLI's `api` command: a raw call
// into a service's API that the SDK passes through, with the dangerous part
// filtered by the CLI.
//
// A CLI wires it in three steps and keeps the SDK call itself:
//
//	f := rawapi.Bind(cmd.Flags())              // -X, -f, --input
//	req, err := f.Parse(args[0], cmd.InOrStdin())
//	err = policy.Check(req)                     // method gate + value-exposure paths
//	body, err := callSDK(ctx, req)              // CLI's own SDK call
//	out := rawapi.Data(body)                    // value for WriteResult's data
//
// The gate:
//   - GET and HEAD go through, unless the path is in Policy.Blocked.
//   - DELETE is never opened — not even by the allow file.
//   - every other method needs "api <METHOD>" in the allow file (pkg/guard).
//
// Nothing here reads the environment or a flag to open a closed call; the
// only way is the allow file that pkg/guard owns.
package rawapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"strings"

	"github.com/spf13/pflag"

	"github.com/hive-ao/go-platform-cli/pkg/guard"
)

// Request is a parsed `api` invocation.
type Request struct {
	Method string     // upper case, default GET
	Path   string     // no leading "/", no query
	Query  url.Values // from -f and from a "?..." in the path argument
	Body   []byte     // from --input, nil otherwise
}

// Flags holds the values of the flags Bind registered.
type Flags struct {
	method string
	fields []string
	input  string
}

// Bind registers -X/--method, -f/--field and --input on fs.
func Bind(fs *pflag.FlagSet) *Flags {
	f := &Flags{}
	fs.StringVarP(&f.method, "method", "X", "GET", "HTTP 메서드. GET·HEAD 외에는 허용 목록(api <METHOD>)이 있어야 하고 DELETE는 열 수 없다")
	fs.StringArrayVarP(&f.fields, "field", "f", nil, "쿼리 문자열 key=value (반복 가능)")
	fs.StringVar(&f.input, "input", "", "요청 본문을 읽을 파일 (-면 표준 입력). POST·PUT·PATCH에만")
	return f
}

// Parse builds the Request from the path argument and the bound flags. stdin
// is read only for --input -.
func (f *Flags) Parse(pathArg string, stdin io.Reader) (*Request, error) {
	method := strings.ToUpper(strings.TrimSpace(f.method))
	if method == "" {
		method = "GET"
	}
	for _, r := range method {
		if r < 'A' || r > 'Z' {
			return nil, fmt.Errorf("메서드가 올바르지 않습니다: %q", f.method)
		}
	}
	path, q, err := splitPath(pathArg)
	if err != nil {
		return nil, err
	}
	for _, kv := range f.fields {
		k, v, ok := strings.Cut(kv, "=")
		if !ok || k == "" {
			return nil, fmt.Errorf("-f는 key=value여야 합니다: %q", kv)
		}
		q.Add(k, v)
	}
	req := &Request{Method: method, Path: path, Query: q}
	if f.input != "" {
		if IsRead(method) {
			return nil, fmt.Errorf("--input은 %s에 쓸 수 없습니다 — 본문은 POST·PUT·PATCH에만", method)
		}
		var b []byte
		if f.input == "-" {
			b, err = io.ReadAll(stdin)
		} else {
			b, err = os.ReadFile(f.input)
		}
		if err != nil {
			return nil, fmt.Errorf("--input을 읽지 못했습니다: %w", err)
		}
		req.Body = b
	}
	return req, nil
}

// splitPath separates the query from an API path argument and rejects
// anything that is not a relative API path.
func splitPath(arg string) (string, url.Values, error) {
	// "//host/x" and "\\host" are network-path references: an HTTP client
	// resolves them against the base URL to another host and sends the token
	// there. They are refused before any request is built.
	if strings.Contains(arg, "://") || strings.HasPrefix(arg, "//") || strings.Contains(arg, `\`) {
		return "", nil, errors.New("경로는 서비스 안의 상대 경로여야 합니다 (절대 URL·//host·역슬래시 불가)")
	}
	rest, _, _ := strings.Cut(arg, "#")
	path, rawQuery, _ := strings.Cut(rest, "?")
	q, err := url.ParseQuery(rawQuery)
	if err != nil {
		return "", nil, fmt.Errorf("경로의 쿼리가 올바르지 않습니다: %w", err)
	}
	path = strings.TrimLeft(path, "/")
	if path == "" {
		return "", nil, errors.New("경로가 비었습니다")
	}
	return path, q, nil
}

// IsRead reports whether method is GET or HEAD.
func IsRead(method string) bool { return method == "GET" || method == "HEAD" }

// Rule is a value-exposure path: a GET that still must not go through.
type Rule struct {
	// Pattern is a path without query, segments separated by "/". "*" matches
	// exactly one segment, e.g. "projects/*/variables".
	Pattern string
	// Reason is the one-line why, shown when the call is blocked.
	Reason string
}

// Policy is one CLI's filter.
type Policy struct {
	// Bin is the binary name as in the allow file, e.g. "gitlab-cli".
	Bin string
	// Blocked lists the value-exposure paths. They apply to GET and HEAD.
	Blocked []Rule
	// Prefix is the API prefix the SDK adds (e.g. "api/v4"). A path that
	// starts with it is matched with and without it.
	Prefix string
}

// BlockedError reports a call the CLI closes for good (DELETE, value paths).
type BlockedError struct {
	Msg string
}

func (e *BlockedError) Error() string { return e.Msg }

// Code is the string error code for agent envelopes, the same as guard's.
func (e *BlockedError) Code() string { return guard.Code }

// IsBlocked reports whether err is a BlockedError or a guard NotAllowedError.
func IsBlocked(err error) bool {
	var b *BlockedError
	return errors.As(err, &b) || guard.IsNotAllowed(err)
}

// Check applies the method gate and the value-exposure paths to req. It
// returns nil when the call may be sent.
func (p Policy) Check(req *Request) error {
	switch {
	case req.Method == "DELETE":
		return &BlockedError{Msg: p.Bin + " api DELETE는 열 수 없습니다 — 삭제는 이 명령으로 하지 않습니다"}
	case IsRead(req.Method):
		return p.checkPath(req.Path)
	}
	return guard.Check(p.Bin, "api "+req.Method, "쓰기 호출은 되돌리기 어렵습니다")
}

// CheckName is the gate for services whose calls are named instead of
// addressed by method and path (Slack). isRead says which names are reads;
// every other name needs "api <name>" in the allow file.
func (p Policy) CheckName(name string, isRead func(string) bool) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return errors.New("API 메서드 이름이 비었습니다")
	}
	if isRead != nil && isRead(name) {
		return nil
	}
	return guard.Check(p.Bin, "api "+name, "읽기로 알려지지 않은 호출은 기본으로 막습니다")
}

func (p Policy) checkPath(path string) error {
	segs, err := segments(path)
	if err != nil {
		return err
	}
	cands := [][]string{segs}
	if p.Prefix != "" {
		pre := strings.Split(strings.Trim(p.Prefix, "/"), "/")
		if len(segs) > len(pre) && equal(segs[:len(pre)], pre) {
			cands = append(cands, segs[len(pre):])
		}
	}
	// Servers such as GitLab's Grape router accept a ".json" suffix on the
	// last segment as the same route, so match the stripped form too.
	for _, c := range cands {
		last := c[len(c)-1]
		if s := strings.TrimSuffix(last, ".json"); s != last && s != "" {
			stripped := append(append([]string{}, c[:len(c)-1]...), s)
			cands = append(cands, stripped)
		}
	}
	for _, r := range p.Blocked {
		pat := strings.Split(strings.Trim(r.Pattern, "/"), "/")
		for _, c := range cands {
			if match(pat, c) {
				return &BlockedError{Msg: fmt.Sprintf("%s api %s는 값이 그대로 노출돼 막습니다 — %s", p.Bin, "/"+path, r.Reason)}
			}
		}
	}
	return nil
}

// MatchPath reports whether path (no query) matches pattern. "*" is one
// segment; an encoded segment such as group%2Frepo is one segment too.
func MatchPath(pattern, path string) bool {
	segs, err := segments(path)
	if err != nil {
		return false
	}
	return match(strings.Split(strings.Trim(pattern, "/"), "/"), segs)
}

// segments splits path on "/" first and decodes each segment after, so an
// encoded "/" stays inside its segment. Dot segments and empty interior
// segments are rejected: servers collapse them and a filter must not see a
// different path than the server does.
func segments(path string) ([]string, error) {
	path = strings.Trim(path, "/")
	parts := strings.Split(path, "/")
	out := make([]string, len(parts))
	for i, s := range parts {
		d, err := url.PathUnescape(s)
		if err != nil {
			return nil, fmt.Errorf("경로의 인코딩이 올바르지 않습니다: %q", s)
		}
		if d == "" || d == "." || d == ".." {
			return nil, fmt.Errorf("경로에 빈 마디나 . / .. 는 쓸 수 없습니다: %q", path)
		}
		out[i] = d
	}
	return out, nil
}

func match(pat, segs []string) bool {
	if len(pat) != len(segs) {
		return false
	}
	for i := range pat {
		if pat[i] != "*" && pat[i] != segs[i] {
			return false
		}
	}
	return true
}

func equal(a, b []string) bool { return match(a, b) && !containsStar(a) }

func containsStar(s []string) bool {
	for _, x := range s {
		if x == "*" {
			return true
		}
	}
	return false
}

// Data turns a 2xx response body into the value for an output's data: the
// JSON itself when the body is JSON, the text otherwise.
func Data(body []byte) any {
	if json.Valid(body) {
		return json.RawMessage(body)
	}
	return string(body)
}
