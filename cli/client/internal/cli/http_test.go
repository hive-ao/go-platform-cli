// @author Seok Kyun. Choi.
// @since 2026-11-04
package cli

import (
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

// echoServer answers with the method, a few request headers and the body.
func echoServer(t *testing.T) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var hits atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc("/echo", func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		b, _ := io.ReadAll(r.Body)
		w.Header().Set("X-Method", r.Method)
		w.Header().Set("X-Got-Test", r.Header.Get("X-Test"))
		w.Header().Set("X-Got-Content-Type", r.Header.Get("Content-Type"))
		w.Header().Set("Set-Cookie", "sid=topsecret")
		if r.Method == http.MethodHead {
			return
		}
		fmt.Fprintf(w, "%s:%s", r.Method, b)
	})
	mux.HandleFunc("/form", func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		f, fh, err := r.FormFile("file")
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		b, _ := io.ReadAll(f)
		fmt.Fprintf(w, "name=%s file=%s:%s", r.FormValue("name"), fh.Filename, b)
	})
	mux.HandleFunc("/redirect", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/echo", http.StatusFound)
	})
	mux.HandleFunc("/loop", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/loop", http.StatusFound)
	})
	mux.HandleFunc("/big", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(strings.Repeat("가", 100))) // 300 bytes
	})
	mux.HandleFunc("/bin", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte{0x00, 0xff, 0x10, 0x80})
	})
	mux.HandleFunc("/missing", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "없음", http.StatusNotFound)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv, &hits
}

func TestHTTPMethods(t *testing.T) {
	srv, _ := echoServer(t)
	for _, m := range []string{"GET", "HEAD", "OPTIONS", "POST", "PUT", "PATCH", "get"} {
		t.Run(m, func(t *testing.T) {
			env, code, _ := agentRun(t, "http", m, srv.URL+"/echo", "--data", "x")
			wantSuccess(t, env, code)
			up := strings.ToUpper(m)
			if got := get(env.Data, "headers", "X-Method", 0); got != up {
				t.Errorf("method seen by server = %v", got)
			}
			if get(env.Data, "status") != float64(200) {
				t.Errorf("status = %v", get(env.Data, "status"))
			}
			wantBody := up + ":x"
			if up == "HEAD" {
				wantBody = ""
			}
			if got := get(env.Data, "body", "data"); got != wantBody {
				t.Errorf("body = %v, want %q", got, wantBody)
			}
			if get(env.Data, "timing", "total_ms") == nil {
				t.Error("timing.total_ms missing")
			}
		})
	}
}

func TestHTTPHeadersAndRedaction(t *testing.T) {
	srv, _ := echoServer(t)
	env, code, out := agentRun(t, "http", "GET", srv.URL+"/echo", "-H", "X-Test: 1", "-H", "Authorization: Bearer hunter2")
	wantSuccess(t, env, code)
	if got := get(env.Data, "headers", "X-Got-Test", 0); got != "1" {
		t.Errorf("X-Test not sent: %v", got)
	}
	if got := get(env.Data, "request", "headers", "Authorization", 0); got != "<redacted>" {
		t.Errorf("request Authorization = %v", got)
	}
	if got := get(env.Data, "headers", "Set-Cookie", 0); got != "<redacted>" {
		t.Errorf("response Set-Cookie = %v", got)
	}
	if strings.Contains(out, "hunter2") || strings.Contains(out, "topsecret") {
		t.Errorf("secret leaked: %s", out)
	}

	env, code, _ = agentRun(t, "http", "GET", srv.URL+"/echo", "-H", "Authorization: Bearer hunter2", "--show-secrets")
	wantSuccess(t, env, code)
	if got := get(env.Data, "headers", "Set-Cookie", 0); got != "sid=topsecret" {
		t.Errorf("--show-secrets Set-Cookie = %v", got)
	}

	// Human --include shows headers redacted too.
	stdout, _, code := runCLI(t, "", "http", "GET", srv.URL+"/echo", "--include")
	if code != 0 || !strings.Contains(stdout, "Set-Cookie: <redacted>") || !strings.HasSuffix(stdout, "GET:") {
		t.Errorf("human --include = %d %q", code, stdout)
	}

	// Password in the URL is hidden.
	u := strings.Replace(srv.URL, "http://", "http://user:pw123@", 1) + "/echo"
	_, _, out = agentRun(t, "http", "GET", u)
	if strings.Contains(out, "pw123") {
		t.Errorf("URL password leaked: %s", out)
	}
}

func TestHTTPBodies(t *testing.T) {
	srv, _ := echoServer(t)

	env, code, _ := agentRun(t, "http", "POST", srv.URL+"/echo", "--json-body", `{"a":1}`)
	wantSuccess(t, env, code)
	if get(env.Data, "headers", "X-Got-Content-Type", 0) != "application/json" || get(env.Data, "body", "data") != `POST:{"a":1}` {
		t.Errorf("json body: %v %v", get(env.Data, "headers", "X-Got-Content-Type"), get(env.Data, "body"))
	}

	dir := t.TempDir()
	file := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(file, []byte("filedata"), 0o600); err != nil {
		t.Fatal(err)
	}
	env, code, _ = agentRun(t, "http", "PUT", srv.URL+"/echo", "--data-file", file)
	wantSuccess(t, env, code)
	if get(env.Data, "body", "data") != "PUT:filedata" || get(env.Data, "request", "body_bytes") != float64(8) {
		t.Errorf("data-file: %v", env.Data)
	}

	env, code, _ = agentRun(t, "http", "POST", srv.URL+"/form", "--form", "name=a", "--form", "file=@"+file)
	wantSuccess(t, env, code)
	if got := get(env.Data, "body", "data"); got != "name=a file=a.txt:filedata" {
		t.Errorf("form: %v", got)
	}

	env, code, _ = agentRun(t, "http", "POST", srv.URL+"/echo", "--data", "a", "--json-body", "{}")
	wantError(t, env, code, "usage", 1)

	env, code, _ = agentRun(t, "http", "POST", srv.URL+"/echo", "--data-file", filepath.Join(dir, "none"))
	wantError(t, env, code, "file", 1)
}

func TestHTTPRedirects(t *testing.T) {
	srv, _ := echoServer(t)
	env, code, _ := agentRun(t, "http", "GET", srv.URL+"/redirect")
	wantSuccess(t, env, code)
	if get(env.Data, "status") != float64(302) || get(env.Data, "headers", "Location", 0) != "/echo" {
		t.Errorf("default must not follow: %v", env.Data)
	}

	env, code, _ = agentRun(t, "http", "GET", srv.URL+"/redirect", "--follow")
	wantSuccess(t, env, code)
	if get(env.Data, "status") != float64(200) || get(env.Data, "url") != srv.URL+"/echo" || get(env.Data, "redirects", 0, "status") != float64(302) {
		t.Errorf("--follow: %v", env.Data)
	}

	env, code, _ = agentRun(t, "http", "GET", srv.URL+"/loop", "--follow", "--max-redirects", "2")
	wantError(t, env, code, "protocol", 1)
}

func TestHTTPTruncateAndBinary(t *testing.T) {
	srv, _ := echoServer(t)
	env, code, _ := agentRun(t, "http", "GET", srv.URL+"/big", "--max-body", "10")
	wantSuccess(t, env, code)
	if get(env.Data, "body", "truncated") != true || get(env.Data, "body", "bytes") != float64(10) || get(env.Data, "body", "encoding") != "text" {
		t.Errorf("truncate: %v", get(env.Data, "body"))
	}
	if get(env.Data, "content_length") != float64(300) {
		t.Errorf("content_length = %v", get(env.Data, "content_length"))
	}

	env, code, _ = agentRun(t, "http", "GET", srv.URL+"/bin")
	wantSuccess(t, env, code)
	if get(env.Data, "body", "encoding") != "base64" || get(env.Data, "body", "data") != base64.StdEncoding.EncodeToString([]byte{0x00, 0xff, 0x10, 0x80}) {
		t.Errorf("binary: %v", get(env.Data, "body"))
	}

	stdout, stderr, code := runCLI(t, "", "http", "GET", srv.URL+"/bin")
	if code != 0 || stdout != "" || !strings.Contains(stderr, "바이너리") {
		t.Errorf("human binary: %d %q %q", code, stdout, stderr)
	}
}

func TestHTTPFail(t *testing.T) {
	srv, _ := echoServer(t)
	env, code, _ := agentRun(t, "http", "GET", srv.URL+"/missing")
	wantSuccess(t, env, code)
	if get(env.Data, "status") != float64(404) {
		t.Errorf("404 without --fail: %v", env.Data)
	}
	env, code, _ = agentRun(t, "http", "GET", srv.URL+"/missing", "--fail")
	wantError(t, env, code, "http", 22)
}

func TestHTTPDeleteGuard(t *testing.T) {
	srv, hits := echoServer(t)

	closedAllow(t)
	env, code, _ := agentRun(t, "http", "DELETE", srv.URL+"/echo")
	wantError(t, env, code, "not_allowed", 2)
	if !strings.Contains(env.Error.Message, "http DELETE") || hits.Load() != 0 {
		t.Errorf("message %q, hits %d", env.Error.Message, hits.Load())
	}
	env, code, _ = agentRun(t, "http", "delete", srv.URL+"/echo")
	wantError(t, env, code, "not_allowed", 2)

	openAllow(t, "http DELETE")
	// Human mode asks first; "n" cancels before sending.
	_, stderr, code := runCLI(t, "n\n", "http", "DELETE", srv.URL+"/echo")
	if code == 0 || hits.Load() != 0 || !strings.Contains(stderr, "되돌릴 수 없습니다") {
		t.Errorf("declined: code %d hits %d stderr %q", code, hits.Load(), stderr)
	}
	env, code, _ = agentRun(t, "http", "DELETE", srv.URL+"/echo")
	wantSuccess(t, env, code)
	if get(env.Data, "headers", "X-Method", 0) != "DELETE" || hits.Load() != 1 {
		t.Errorf("opened DELETE: %v", env.Data)
	}
	stdout, _, code := runCLI(t, "", "http", "DELETE", srv.URL+"/echo", "--yes")
	if code != 0 || stdout != "DELETE:" {
		t.Errorf("--yes: %d %q", code, stdout)
	}
}

func TestHTTPOutput(t *testing.T) {
	srv, hits := echoServer(t)
	path := filepath.Join(t.TempDir(), "body.txt")
	env, code, _ := agentRun(t, "http", "POST", srv.URL+"/echo", "--data", "z", "--output", path)
	wantSuccess(t, env, code)
	b, _ := os.ReadFile(path)
	if string(b) != "POST:z" || get(env.Data, "saved", "bytes") != float64(6) || get(env.Data, "body") != nil {
		t.Errorf("saved %q, data %v", b, env.Data)
	}

	before := hits.Load()
	env, code, _ = agentRun(t, "http", "POST", srv.URL+"/echo", "--data", "y", "--output", path)
	wantError(t, env, code, "file", 1)
	b, _ = os.ReadFile(path)
	if string(b) != "POST:z" || hits.Load() != before {
		t.Errorf("existing file must stay and nothing be sent: %q hits %d→%d", b, before, hits.Load())
	}

	// A failed request leaves no empty file behind.
	path2 := filepath.Join(t.TempDir(), "none.txt")
	env, code, _ = agentRun(t, "http", "GET", "http://127.0.0.1:1/", "--output", path2)
	wantError(t, env, code, "network", 6)
	if _, err := os.Stat(path2); !os.IsNotExist(err) {
		t.Errorf("empty output file left: %v", err)
	}
}

func TestHTTPTLS(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "secure")
	}))
	t.Cleanup(srv.Close)

	env, code, _ := agentRun(t, "http", "GET", srv.URL)
	wantError(t, env, code, "tls", 35)

	env, code, _ = agentRun(t, "http", "GET", srv.URL, "--insecure")
	wantSuccess(t, env, code)
	if get(env.Data, "tls", "verified") != false || get(env.Data, "tls", "version") == nil || get(env.Data, "warnings", 0) == nil {
		t.Errorf("tls info: %v", get(env.Data, "tls"))
	}
	if get(env.Data, "tls", "certificate", "not_after") == nil {
		t.Errorf("certificate missing: %v", get(env.Data, "tls"))
	}

	stdout, stderr, code := runCLI(t, "", "http", "GET", srv.URL, "--insecure")
	if code != 0 || stdout != "secure" || !strings.Contains(stderr, "경고: --insecure") {
		t.Errorf("human insecure: %d %q %q", code, stdout, stderr)
	}
}

func TestHTTPUsageAndNetwork(t *testing.T) {
	env, code, _ := agentRun(t, "http", "TRACE", "http://127.0.0.1/")
	wantError(t, env, code, "usage", 1)
	env, code, _ = agentRun(t, "http", "GET", "ftp://x/")
	wantError(t, env, code, "usage", 1)
	env, code, _ = agentRun(t, "http", "GET")
	wantError(t, env, code, "usage", 1)
	env, code, _ = agentRun(t, "http", "GET", "http://127.0.0.1:1/")
	wantError(t, env, code, "network", 6)
}
