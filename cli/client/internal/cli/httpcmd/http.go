// @author Seok Kyun. Choi.
// @since 2026-11-04

// Package httpcmd implements "client-cli http <METHOD> <URL>".
package httpcmd

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/client/internal/cli/cliutil"
)

// Methods are the HTTP methods http accepts. DELETE is additionally closed by
// the allow list (pkg/guard).
var Methods = []string{"GET", "HEAD", "OPTIONS", "POST", "PUT", "PATCH", "DELETE"}

// DefaultMaxBody caps the response body captured into the result.
const DefaultMaxBody = 1 << 20

// Result is the data part of the success envelope.
type Result struct {
	Request       Request             `json:"request"`
	Status        int                 `json:"status"`
	StatusText    string              `json:"status_text"`
	Proto         string              `json:"proto"`
	URL           string              `json:"url"`
	Redirects     []Redirect          `json:"redirects,omitempty"`
	Headers       map[string][]string `json:"headers"`
	ContentLength *int64              `json:"content_length,omitempty"`
	Body          *cliutil.Payload    `json:"body,omitempty"`
	Saved         *Saved              `json:"saved,omitempty"`
	Timing        Timing              `json:"timing"`
	TLS           *cliutil.TLSInfo    `json:"tls,omitempty"`
	Warnings      []string            `json:"warnings,omitempty"`
}

// Request echoes what was sent (secret header values redacted).
type Request struct {
	Method    string              `json:"method"`
	URL       string              `json:"url"`
	Headers   map[string][]string `json:"headers"`
	BodyBytes int                 `json:"body_bytes"`
}

// Redirect is one followed redirect hop.
type Redirect struct {
	Status   int    `json:"status"`
	From     string `json:"from"`
	Location string `json:"location"`
}

// Saved reports a body written to --output.
type Saved struct {
	Path   string `json:"path"`
	Bytes  int64  `json:"bytes"`
	SHA256 string `json:"sha256"`
}

// Timing is measured with net/http/httptrace, in milliseconds from the start
// of the (last) request. A phase that did not happen (IP literal, plain HTTP,
// reused connection) is left out.
type Timing struct {
	DNSMs     float64 `json:"dns_ms,omitempty"`
	ConnectMs float64 `json:"connect_ms,omitempty"`
	TLSMs     float64 `json:"tls_ms,omitempty"`
	TTFBMs    float64 `json:"ttfb_ms"`
	TotalMs   float64 `json:"total_ms"`
}

type options struct {
	method      string
	rawURL      string
	headers     []string
	data        string
	dataSet     bool
	dataFile    string
	jsonBody    string
	jsonSet     bool
	forms       []string
	timeout     time.Duration
	follow      bool
	maxRedirect int
	insecure    bool
	outPath     string
	maxBody     int64
	showSecrets bool
}

// NewCommand returns the http command.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "http <METHOD> <URL>",
		Short: "HTTP(S) 요청을 보내고 상태·헤더·본문·소요 시간·TLS 정보를 돌려준다 (DELETE는 허용 목록)",
		Long: `HTTP(S) 요청 하나를 보낸다. METHOD는 GET·HEAD·OPTIONS·POST·PUT·PATCH·DELETE.

DELETE는 서버의 자원을 지워 되돌릴 수 없으므로 기본으로 막혀 있다. 사람이
~/.config/hive-cli/allow.yaml의 "client-cli" 목록에 "http DELETE"를 넣어야 열린다.
열려도 --yes·--agent가 없으면 확인을 묻는다.

4xx·5xx도 응답을 받았으면 성공 결과다(status에 코드). --fail이면 400 이상을 오류(exit 22)로 본다.
리다이렉트는 기본으로 따라가지 않는다(3xx와 Location을 그대로 돌려준다). --follow로 따라간다.
본문은 --max-body(기본 1MiB)까지만 결과에 담고 truncated로 알린다. UTF-8이 아니면 base64.
--output은 본문 전체를 파일에 쓴다. 이미 있는 파일은 덮어쓰지 않는다.
환경변수 HTTPS_PROXY·HTTP_PROXY·NO_PROXY를 따른다.`,
		Example: `  client-cli http GET https://example.com --agent
  client-cli http POST https://api.example.com/items --json-body '{"name":"a"}' -H 'Authorization: Bearer $TOKEN'
  client-cli http PUT https://api.example.com/upload --data-file ./a.bin -H 'Content-Type: application/octet-stream'
  client-cli http POST https://api.example.com/form --form name=a --form file=@./a.png
  client-cli http GET https://example.com/a.tar.gz --follow --output ./a.tar.gz`,
		Args: cobra.ExactArgs(2),
		RunE: run,
	}

	f := cmd.Flags()
	f.StringArrayP("header", "H", nil, "요청 헤더 'Key: Value' (여러 번)")
	f.String("data", "", "요청 본문 문자열")
	f.String("data-file", "", "요청 본문 파일 (- 는 표준 입력)")
	f.String("json-body", "", "JSON 요청 본문 (Content-Type·Accept: application/json을 채운다)")
	f.StringArray("form", nil, "multipart 폼 필드 key=value, 파일은 key=@경로 (여러 번)")
	f.Duration("timeout", 30*time.Second, "요청 전체 제한 시간")
	f.Bool("follow", false, "리다이렉트를 따라간다")
	f.Int("max-redirects", 10, "--follow일 때 따라갈 최대 리다이렉트 수")
	f.Bool("insecure", false, "TLS 인증서를 검증하지 않는다 (경고를 남긴다)")
	f.String("output", "", "본문 전체를 이 파일에 쓴다 (이미 있으면 거절)")
	f.Int64("max-body", DefaultMaxBody, "결과에 담을 본문 최대 바이트")
	f.Bool("include", false, "사람용 출력에 상태 줄·응답 헤더를 함께 쓴다")
	f.Bool("fail", false, "HTTP 400 이상이면 오류로 끝낸다 (exit 22)")
	f.Bool("yes", false, "허용 목록으로 연 DELETE의 확인 프롬프트를 건너뛴다")
	return cmd
}

func run(cmd *cobra.Command, args []string) error {
	method := strings.ToUpper(strings.TrimSpace(args[0]))

	// The allow list is checked before anything else so a closed DELETE never
	// reaches the network.
	if method == http.MethodDelete {
		if err := cliutil.Guard(cmd, method, "HTTP DELETE는 서버의 자원을 지운다"); err != nil {
			return err
		}
	}

	opts, err := readOptions(cmd, method, args[1])
	if err != nil {
		return err
	}

	if method == http.MethodDelete {
		yes, _ := cmd.Flags().GetBool("yes")
		if !yes && !cliutil.AgentMode(cmd) {
			ok, err := cliutil.Confirm(cmd.InOrStdin(), cmd.ErrOrStderr(),
				fmt.Sprintf("%s 에 DELETE를 보내시겠습니까? (되돌릴 수 없습니다)", cliutil.RedactURLString(opts.rawURL)))
			if err != nil {
				return err
			}
			if !ok {
				return errors.New("취소했습니다")
			}
		}
	}

	if opts.insecure && !cliutil.AgentMode(cmd) {
		fmt.Fprintln(cmd.ErrOrStderr(), "경고: --insecure — TLS 인증서를 검증하지 않습니다. 중간자 공격을 막지 못합니다")
	}

	res, body, err := Do(cmd.Context(), opts, cmd.InOrStdin())
	if err != nil {
		return err
	}

	fail, _ := cmd.Flags().GetBool("fail")
	if fail && res.Status >= 400 {
		return &cliutil.HTTPError{Status: res.Status, StatusText: res.StatusText, Msg: "서버가 오류 상태로 응답했습니다(--fail)"}
	}

	if cliutil.AgentMode(cmd) || cliutil.JSONMode(cmd) {
		return cliutil.WriteResult(cmd, res, nil)
	}
	return writeHuman(cmd, res, body)
}

func readOptions(cmd *cobra.Command, method, rawURL string) (*options, error) {
	f := cmd.Flags()
	if !isMethod(method) {
		return nil, fmt.Errorf("지원하지 않는 메서드 %q — %s 중 하나", method, strings.Join(Methods, "·"))
	}
	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, fmt.Errorf("URL %q가 올바르지 않습니다 — http:// 또는 https://로 시작하는 절대 URL", cliutil.RedactURLString(rawURL))
	}
	o := &options{method: method, rawURL: rawURL}
	o.headers, _ = f.GetStringArray("header")
	o.data, _ = f.GetString("data")
	o.dataSet = f.Changed("data")
	o.dataFile, _ = f.GetString("data-file")
	o.jsonBody, _ = f.GetString("json-body")
	o.jsonSet = f.Changed("json-body")
	o.forms, _ = f.GetStringArray("form")
	o.timeout, _ = f.GetDuration("timeout")
	o.follow, _ = f.GetBool("follow")
	o.maxRedirect, _ = f.GetInt("max-redirects")
	o.insecure, _ = f.GetBool("insecure")
	o.outPath, _ = f.GetString("output")
	o.maxBody, _ = f.GetInt64("max-body")
	o.showSecrets, _ = f.GetBool("show-secrets")

	n := 0
	for _, set := range []bool{o.dataSet, o.dataFile != "", o.jsonSet, len(o.forms) > 0} {
		if set {
			n++
		}
	}
	if n > 1 {
		return nil, errors.New("--data·--data-file·--json-body·--form 중 하나만 줄 수 있습니다")
	}
	if o.timeout <= 0 {
		return nil, errors.New("--timeout은 0보다 커야 합니다")
	}
	if o.maxBody < 0 {
		return nil, errors.New("--max-body는 0 이상이어야 합니다")
	}
	for _, h := range o.headers {
		if k, _, ok := strings.Cut(h, ":"); !ok || strings.TrimSpace(k) == "" {
			return nil, fmt.Errorf("헤더 %q는 'Key: Value' 모양이어야 합니다", h)
		}
	}
	for _, fv := range o.forms {
		if k, _, ok := strings.Cut(fv, "="); !ok || k == "" {
			return nil, fmt.Errorf("--form %q는 key=value 또는 key=@경로 모양이어야 합니다", fv)
		}
	}
	return o, nil
}

func isMethod(m string) bool {
	for _, x := range Methods {
		if x == m {
			return true
		}
	}
	return false
}

// Do sends the request described by o and returns the result and the
// captured body bytes (nil with --output).
func Do(ctx context.Context, o *options, stdin io.Reader) (*Result, []byte, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	body, contentType, err := requestBody(o, stdin)
	if err != nil {
		return nil, nil, err
	}

	// Create the output file before sending, so a request with side effects
	// is never sent only to find the file cannot be written.
	var out *os.File
	if o.outPath != "" {
		out, err = os.OpenFile(o.outPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if errors.Is(err, os.ErrExist) {
			return nil, nil, &cliutil.FileError{Msg: fmt.Sprintf("%s가 이미 있습니다 — 덮어쓰지 않습니다. 다른 경로를 주세요", o.outPath)}
		}
		if err != nil {
			return nil, nil, &cliutil.FileError{Msg: "--output 파일을 만들지 못했습니다", Err: err}
		}
	}
	keep := false
	defer func() {
		if out != nil {
			_ = out.Close()
			if !keep {
				_ = os.Remove(o.outPath) // the empty file this call just created
			}
		}
	}()

	ctx, cancel := context.WithTimeout(ctx, o.timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, o.method, o.rawURL, bytes.NewReader(body))
	if err != nil {
		return nil, nil, fmt.Errorf("요청을 만들지 못했습니다: %w", err)
	}
	if body == nil {
		req.Body = http.NoBody
		req.ContentLength = 0
	}
	req.Header.Set("User-Agent", "client-cli")
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if o.jsonSet {
		req.Header.Set("Accept", "application/json")
	}
	for _, h := range o.headers {
		k, v, _ := strings.Cut(h, ":")
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		if strings.EqualFold(k, "Host") {
			req.Host = v
			continue
		}
		if _, set := req.Header[http.CanonicalHeaderKey(k)]; set && isDefaultHeader(k) {
			req.Header.Set(k, v)
		} else {
			req.Header.Add(k, v)
		}
	}

	res := &Result{
		Request: Request{
			Method:    o.method,
			URL:       cliutil.URL(req.URL),
			Headers:   cliutil.Headers(req.Header, o.showSecrets),
			BodyBytes: len(body),
		},
	}
	if req.Host != "" {
		res.Request.Headers["Host"] = []string{req.Host}
	}

	var (
		start                           = time.Now()
		dnsStart, connStart, tlsStart   time.Time
		dnsDone, connDone, tlsDone, ttf time.Duration
	)
	trace := &httptrace.ClientTrace{
		DNSStart:          func(httptrace.DNSStartInfo) { dnsStart = time.Now() },
		DNSDone:           func(httptrace.DNSDoneInfo) { dnsDone = time.Since(dnsStart) },
		ConnectStart:      func(string, string) { connStart = time.Now() },
		ConnectDone:       func(string, string, error) { connDone = time.Since(connStart) },
		TLSHandshakeStart: func() { tlsStart = time.Now() },
		TLSHandshakeDone:  func(tls.ConnectionState, error) { tlsDone = time.Since(tlsStart) },
		GotFirstResponseByte: func() {
			ttf = time.Since(start)
		},
	}
	req = req.WithContext(httptrace.WithClientTrace(ctx, trace))

	client := &http.Client{
		Transport: &http.Transport{
			Proxy:             http.ProxyFromEnvironment,
			DialContext:       (&net.Dialer{Timeout: o.timeout, KeepAlive: -1}).DialContext,
			TLSClientConfig:   &tls.Config{InsecureSkipVerify: o.insecure}, //nolint:gosec // --insecure, warned
			ForceAttemptHTTP2: true,
		},
		CheckRedirect: func(next *http.Request, via []*http.Request) error {
			if !o.follow {
				return http.ErrUseLastResponse
			}
			if len(via) > o.maxRedirect {
				return fmt.Errorf("리다이렉트가 --max-redirects %d번을 넘었습니다", o.maxRedirect)
			}
			prev := via[len(via)-1]
			status := 0
			if next.Response != nil {
				status = next.Response.StatusCode
			}
			res.Redirects = append(res.Redirects, Redirect{Status: status, From: cliutil.URL(prev.URL), Location: cliutil.URL(next.URL)})
			// A new hop restarts the phases; keep only the last hop's.
			dnsDone, connDone, tlsDone = 0, 0, 0
			return nil
		},
	}
	defer client.CloseIdleConnections()

	resp, err := client.Do(req)
	if err != nil {
		return nil, nil, wrapDo(err, o)
	}
	defer resp.Body.Close()

	res.Status = resp.StatusCode
	res.StatusText = strings.TrimSpace(strings.TrimPrefix(resp.Status, fmt.Sprint(resp.StatusCode)))
	if res.StatusText == "" {
		res.StatusText = http.StatusText(resp.StatusCode)
	}
	res.Proto = resp.Proto
	res.URL = cliutil.URL(resp.Request.URL)
	res.Headers = cliutil.Headers(resp.Header, o.showSecrets)
	if resp.ContentLength >= 0 {
		cl := resp.ContentLength
		res.ContentLength = &cl
	}
	if resp.TLS != nil {
		res.TLS = cliutil.NewTLSInfo(resp.TLS, !o.insecure, false, time.Now())
	}
	if o.insecure {
		res.Warnings = append(res.Warnings, "insecure: TLS 인증서를 검증하지 않았습니다")
	}

	var captured []byte
	if out != nil {
		h := sha256.New()
		n, err := io.Copy(io.MultiWriter(out, h), resp.Body)
		if err != nil {
			return nil, nil, cliutil.Wrap("본문을 받는 중 끊겼습니다", err)
		}
		if err := out.Close(); err != nil {
			return nil, nil, &cliutil.FileError{Msg: "--output 파일을 쓰지 못했습니다", Err: err}
		}
		keep = true
		abs, _ := filepath.Abs(o.outPath)
		res.Saved = &Saved{Path: abs, Bytes: n, SHA256: hex.EncodeToString(h.Sum(nil))}
	} else {
		b, truncated, err := cliutil.ReadLimited(resp.Body, o.maxBody)
		if err != nil {
			return nil, nil, cliutil.Wrap("본문을 받는 중 끊겼습니다", err)
		}
		p := cliutil.NewPayload(b, truncated)
		res.Body = &p
		captured = b
		if truncated {
			res.Warnings = append(res.Warnings, fmt.Sprintf("truncated: 본문이 --max-body %d바이트를 넘어 앞부분만 담았습니다", o.maxBody))
		}
	}

	res.Timing = Timing{
		DNSMs:     cliutil.Ms(dnsDone),
		ConnectMs: cliutil.Ms(connDone),
		TLSMs:     cliutil.Ms(tlsDone),
		TTFBMs:    cliutil.Ms(ttf),
		TotalMs:   cliutil.Ms(time.Since(start)),
	}
	return res, captured, nil
}

// isDefaultHeader names headers this command fills itself; -H replaces them
// instead of adding a second value.
func isDefaultHeader(k string) bool {
	switch http.CanonicalHeaderKey(k) {
	case "User-Agent", "Content-Type", "Accept":
		return true
	}
	return false
}

func wrapDo(err error, o *options) error {
	if errors.Is(err, context.DeadlineExceeded) {
		return &cliutil.NetworkError{Msg: fmt.Sprintf("요청이 제한 시간 %s를 넘었습니다", o.timeout), Err: context.DeadlineExceeded}
	}
	return cliutil.Wrap(fmt.Sprintf("%s %s 요청 실패", o.method, cliutil.RedactURLString(o.rawURL)), err)
}

func requestBody(o *options, stdin io.Reader) ([]byte, string, error) {
	switch {
	case o.dataSet:
		return []byte(o.data), "", nil
	case o.dataFile != "":
		b, err := cliutil.LoadArg("@"+o.dataFile, stdin)
		return b, "", err
	case o.jsonSet:
		return []byte(o.jsonBody), "application/json", nil
	case len(o.forms) > 0:
		return formBody(o.forms)
	}
	return nil, "", nil
}

func formBody(fields []string) ([]byte, string, error) {
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for _, fv := range fields {
		k, v, _ := strings.Cut(fv, "=")
		if !strings.HasPrefix(v, "@") {
			if err := mw.WriteField(k, v); err != nil {
				return nil, "", err
			}
			continue
		}
		path := v[1:]
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, "", &cliutil.FileError{Msg: fmt.Sprintf("--form %s의 파일을 읽지 못했습니다", k), Err: err}
		}
		part, err := mw.CreateFormFile(k, filepath.Base(path))
		if err != nil {
			return nil, "", err
		}
		if _, err := part.Write(data); err != nil {
			return nil, "", err
		}
	}
	if err := mw.Close(); err != nil {
		return nil, "", err
	}
	return buf.Bytes(), mw.FormDataContentType(), nil
}

func writeHuman(cmd *cobra.Command, res *Result, body []byte) error {
	w := cmd.OutOrStdout()
	errw := cmd.ErrOrStderr()
	if inc, _ := cmd.Flags().GetBool("include"); inc {
		fmt.Fprintf(w, "%s %d %s\n", res.Proto, res.Status, res.StatusText)
		for _, l := range cliutil.HeaderLines(res.Headers) {
			fmt.Fprintln(w, l)
		}
		fmt.Fprintln(w)
	}
	if res.Saved != nil {
		_, err := fmt.Fprintf(w, "저장함: %s (%d바이트, sha256 %s)\n", res.Saved.Path, res.Saved.Bytes, res.Saved.SHA256)
		return err
	}
	if res.Body != nil && res.Body.Encoding == cliutil.EncodingBase64 {
		fmt.Fprintf(errw, "바이너리 본문 %d바이트는 터미널에 쓰지 않습니다 — --output으로 저장하거나 --agent로 base64를 받으세요\n", res.Body.Bytes)
	} else if _, err := w.Write(body); err != nil {
		return err
	}
	if res.Body != nil && res.Body.Truncated {
		fmt.Fprintf(errw, "\n경고: 본문이 --max-body를 넘어 앞 %d바이트만 썼습니다 — 전체는 --output으로 받으세요\n", res.Body.Bytes)
	}
	return nil
}
