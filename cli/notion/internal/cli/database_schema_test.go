// @author Seok Kyun. Choi.
// @since 2026-12-10
package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/hive-ao/go-platform-cli/cli/notion/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/pkg/guard"
)

// 지금 스키마: select(a·b)·multi_select(a·b)·status(Todo·Done)와 제목.
const dbSchema = `{"object":"database","id":"` + id1 + `","properties":{
 "Name":{"id":"title","name":"Name","type":"title","title":{}},
 "Tag":{"id":"%3Ab%5B","name":"Tag","type":"select","select":{"options":[{"id":"o1","name":"a","color":"red"},{"id":"o2","name":"b","color":"blue"}]}},
 "Labels":{"id":"l1","name":"Labels","type":"multi_select","multi_select":{"options":[{"id":"m1","name":"a"},{"id":"m2","name":"b"}]}},
 "State":{"id":"s1","name":"State","type":"status","status":{"options":[{"id":"t1","name":"Todo"},{"id":"t2","name":"Done"}],"groups":[]}}
}}`

// fakeDB는 GET에 getStatus와 schema를, 그 밖의 요청에 200과 {}를 주는 가짜 서버다.
func fakeDB(t *testing.T, getStatus int, schema string) (*httptest.Server, *[]req) {
	t.Helper()
	var got []req
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		rq := req{Method: r.Method, Path: r.URL.Path, Query: r.URL.RawQuery, Auth: r.Header.Get("Authorization"), Version: r.Header.Get("Notion-Version")}
		if len(b) > 0 {
			_ = json.Unmarshal(b, &rq.Body)
		}
		got = append(got, rq)
		if r.Method == http.MethodGet {
			w.WriteHeader(getStatus)
			_, _ = w.Write([]byte(schema))
			return
		}
		_, _ = w.Write([]byte(`{}`))
	}))
	t.Cleanup(srv.Close)
	return srv, &got
}

func methods(got []req) string {
	var m []string
	for _, r := range got {
		m = append(m, r.Method)
	}
	return strings.Join(m, ",")
}

func TestDatabaseUpdateChangeTypeBlockedByDefault(t *testing.T) {
	for _, props := range []string{
		`{"Tag":{"number":{}}}`,
		`{"Tag":{"type":"number","number":{}}}`,
		`{"%3Ab%5B":{"number":{}}}`, // 속성 ID로 가리켜도 같다
		`{"Name":{"number":{}},"Tag":{"select":{}}}`,
	} {
		noEnv(t)
		srv, got := fakeDB(t, 200, dbSchema)
		_, err := run(t, srv.URL, "database", "update", id1, "--properties", props)
		if err == nil || !guard.IsNotAllowed(err) || cliutil.ExitCode(err) != 7 {
			t.Fatalf("%s: err=%v exit=%d", props, err, cliutil.ExitCode(err))
		}
		if !strings.Contains(err.Error(), "database update --change-type") {
			t.Errorf("%s: message = %v", props, err)
		}
		if m := methods(*got); m != "GET" {
			t.Errorf("%s: requests = %s", props, m)
		}
	}
}

func TestDatabaseUpdateRemoveOptionBlockedByDefault(t *testing.T) {
	for _, props := range []string{
		`{"Tag":{"select":{"options":[{"name":"c"}]}}}`,
		`{"Labels":{"multi_select":{"options":[{"name":"c"}]}}}`,
		`{"State":{"status":{"options":[{"name":"Todo"}]}}}`,
		`{"Tag":{"select":{"options":[]}}}`,
		`{"Tag":{"select":{"options":[{"name":"a"}]}}}`,
		`{"%3Ab%5B":{"select":{"options":[{"id":"o1"}]}}}`, // ID로 가리킨 속성, id로 대조
	} {
		noEnv(t)
		srv, got := fakeDB(t, 200, dbSchema)
		_, err := run(t, srv.URL, "database", "update", id1, "--properties", props)
		if err == nil || !guard.IsNotAllowed(err) || cliutil.ExitCode(err) != 7 {
			t.Fatalf("%s: err=%v exit=%d", props, err, cliutil.ExitCode(err))
		}
		if !strings.Contains(err.Error(), "database update --remove-option") {
			t.Errorf("%s: message = %v", props, err)
		}
		if m := methods(*got); m != "GET" {
			t.Errorf("%s: requests = %s", props, m)
		}
	}
}

func TestDatabaseUpdateKeepingSchemaGoesThrough(t *testing.T) {
	for _, props := range []string{
		`{"Tag":{"select":{"options":[{"name":"a"},{"name":"b"},{"name":"c"}]}}}`, // 선택지 더하기 — 지금 것을 모두 담는다
		`{"Tag":{"select":{"options":[{"id":"o1"},{"id":"o2"},{"name":"c"}]}}}`,   // id로 대조
		`{"Tag":{"select":{"options":[{"id":"o1","name":"A"},{"name":"b"}]}}}`,    // 이름 바꾸기(id 유지)
		`{"Labels":{"multi_select":{"options":[{"name":"a"},{"name":"b"},{"name":"c"}]}}}`,
		`{"State":{"status":{"options":[{"name":"Todo"},{"name":"Done"},{"name":"Hold"}]}}}`,
		`{"Tag":{"select":{}}}`,                 // options 없음 — 지금 목록 유지
		`{"Tag":{"type":"select","select":{}}}`, // 같은 형
		`{"New":{"rich_text":{}}}`,              // 새 속성
		`{"Tag":{"name":"Y"}}`,                  // 이름만 바꾸기
		`{"Tag":{"description":"설명"}}`,
		`{"Name":{"title":{}}}`,
	} {
		noEnv(t)
		srv, got := fakeDB(t, 200, dbSchema)
		if _, err := run(t, srv.URL, "database", "update", id1, "--properties", props); err != nil {
			t.Fatalf("%s: %v", props, err)
		}
		if m := methods(*got); m != "GET,PATCH" {
			t.Errorf("%s: requests = %s", props, m)
		}
	}
}

func TestDatabaseUpdateChangeTypeAndRemoveOptionAllowed(t *testing.T) {
	noEnv(t)
	allow(t, "database update --change-type", "database update --remove-option")
	for _, props := range []string{`{"Tag":{"number":{}}}`, `{"Tag":{"select":{"options":[{"name":"c"}]}}}`} {
		srv, got := fakeDB(t, 200, dbSchema)
		if _, err := run(t, srv.URL, "database", "update", id1, "--properties", props); err != nil {
			t.Fatalf("%s: %v", props, err)
		}
		if m := methods(*got); m != "GET,PATCH" {
			t.Errorf("%s: requests = %s", props, m)
		}
	}
}

func TestDatabaseUpdateEachDoorOpensOnlyItself(t *testing.T) {
	noEnv(t)
	allow(t, "database update --change-type")
	srv, got := fakeDB(t, 200, dbSchema)
	// 형은 바꿔도 되지만 선택지 빼기는 따로 열어야 한다.
	_, err := run(t, srv.URL, "database", "update", id1, "--properties", `{"Tag":{"number":{}},"Labels":{"multi_select":{"options":[{"name":"c"}]}}}`)
	if err == nil || !guard.IsNotAllowed(err) || !strings.Contains(err.Error(), "database update --remove-option") {
		t.Fatalf("err = %v", err)
	}
	if m := methods(*got); m != "GET" {
		t.Errorf("requests = %s", m)
	}
}

func TestDatabaseUpdateNullPlusOthersBlockedBeforeLookup(t *testing.T) {
	noEnv(t)
	srv, got := fakeDB(t, 200, dbSchema)
	_, err := run(t, srv.URL, "database", "update", id1, "--properties", `{"Old":null,"Tag":{"number":{}}}`)
	if err == nil || !guard.IsNotAllowed(err) || !strings.Contains(err.Error(), "database update --remove-property") {
		t.Fatalf("err = %v", err)
	}
	if len(*got) != 0 {
		t.Errorf("requests sent while blocked: %s", methods(*got))
	}
}

func TestDatabaseUpdateLookupFailureSendsNothing(t *testing.T) {
	noEnv(t)
	srv, got := fakeDB(t, 500, `{"object":"error","status":500,"code":"internal_server_error","message":"boom"}`)
	if _, err := run(t, srv.URL, "database", "update", id1, "--properties", `{"New":{"rich_text":{}}}`); err == nil {
		t.Fatal("lookup failure ignored")
	}
	if m := methods(*got); m != "GET" {
		t.Errorf("requests = %s", m)
	}
}

func TestDatabaseUpdateSchemaWithoutPropertiesSendsNothing(t *testing.T) {
	noEnv(t)
	srv, got := fakeDB(t, 200, `{"object":"database","id":"x"}`)
	_, err := run(t, srv.URL, "database", "update", id1, "--properties", `{"Tag":{"number":{}}}`)
	if err == nil || !strings.Contains(err.Error(), "properties") {
		t.Fatalf("err = %v", err)
	}
	if m := methods(*got); m != "GET" {
		t.Errorf("requests = %s", m)
	}
}

func TestDatabaseUpdateWithoutPropertiesDoesNotLookUp(t *testing.T) {
	noEnv(t)
	srv, got := fakeDB(t, 200, dbSchema)
	if _, err := run(t, srv.URL, "database", "update", id1, "--title", "새 제목"); err != nil {
		t.Fatal(err)
	}
	if m := methods(*got); m != "PATCH" {
		t.Errorf("requests = %s", m)
	}
}

func TestDatabaseUpdateOnlyNullDoesNotLookUp(t *testing.T) {
	noEnv(t)
	allow(t, "database update --remove-property")
	srv, got := fakeDB(t, 200, dbSchema)
	if _, err := run(t, srv.URL, "database", "update", id1, "--properties", `{"Old":null}`); err != nil {
		t.Fatal(err)
	}
	if m := methods(*got); m != "PATCH" {
		t.Errorf("requests = %s", m)
	}
}

// runPrompt는 표준 입력이 터미널인 것처럼 answer를 입력해 명령을 돌리고 stderr(프롬프트)를 돌려준다.
func runPrompt(t *testing.T, url, answer string, args ...string) (string, error) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.WriteString(answer); err != nil {
		t.Fatal(err)
	}
	_ = w.Close()
	t.Cleanup(func() { _ = r.Close() })
	t.Cleanup(cliutil.SetTerminalForTest(true))
	var stderr bytes.Buffer
	cmd := newRootCmd()
	cmd.SetIn(r)
	cmd.SetOut(io.Discard)
	cmd.SetErr(&stderr)
	cmd.SetArgs(append([]string{"--config", cfgFor(t, url)}, args...))
	err = cmd.Execute()
	return stderr.String(), err
}

func TestDatabaseUpdatePromptsSayWhatTheyDo(t *testing.T) {
	cases := []struct {
		name  string
		allow string
		props string
		want  []string
	}{
		{"remove-property", "database update --remove-property", `{"Old":null}`, []string{"속성 Old을(를) 지웁니다", "계속할까요? [y/N]"}},
		{"change-type", "database update --change-type", `{"Tag":{"number":{}}}`, []string{"속성의 형을 바꿉니다: Tag: select → number", "계속할까요? [y/N]"}},
		{"remove-option", "database update --remove-option", `{"Tag":{"select":{"options":[{"name":"c"}]}}}`, []string{"선택지를 뺍니다: Tag: a·b", "계속할까요? [y/N]"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			noEnv(t)
			allow(t, c.allow)
			srv, got := fakeDB(t, 200, dbSchema)
			prompt, err := runPrompt(t, srv.URL, "n\n", "database", "update", id1, "--properties", c.props)
			if err == nil || !strings.Contains(err.Error(), "취소했습니다") {
				t.Fatalf("err = %v", err)
			}
			for _, w := range c.want {
				if !strings.Contains(prompt, w) {
					t.Errorf("prompt lacks %q: %q", w, prompt)
				}
			}
			if strings.Contains(prompt, "보관") {
				t.Errorf("prompt says 보관: %q", prompt)
			}
			if strings.Contains(methods(*got), "PATCH") {
				t.Errorf("PATCH sent after refusal: %s", methods(*got))
			}

			noEnv(t)
			allow(t, c.allow)
			srv, got = fakeDB(t, 200, dbSchema)
			if _, err := runPrompt(t, srv.URL, "y\n", "database", "update", id1, "--properties", c.props); err != nil {
				t.Fatal(err)
			}
			if !strings.HasSuffix(methods(*got), "PATCH") {
				t.Errorf("no PATCH after yes: %s", methods(*got))
			}
		})
	}
}

func TestArchivePromptStillSaysKeep(t *testing.T) {
	noEnv(t)
	allow(t, "page archive")
	srv, _ := fake(t, 200, `{}`)
	prompt, err := runPrompt(t, srv.URL, "n\n", "page", "archive", id1)
	if err == nil || !strings.Contains(err.Error(), "취소했습니다") {
		t.Fatalf("err = %v", err)
	}
	if !strings.Contains(prompt, "페이지 "+id1+"을(를) 보관합니다. 계속할까요? [y/N] ") {
		t.Errorf("prompt = %q", prompt)
	}
}
