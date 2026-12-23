package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/hive-ao/go-platform-cli/cli/google/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/pkg/google"
)

// serviceCase는 새 서비스의 명령 하나와 그때 나가야 하는 요청·출력이다.
type serviceCase struct {
	args   []string
	method string
	path   string
	// query·body는 마지막 요청에 들어 있어야 하는 조각이다.
	query, body []string
	resp        string
	// out은 --agent 출력에 있어야 하는 조각이다.
	out []string
}

func TestNewServiceCommands(t *testing.T) {
	cases := map[string]serviceCase{
		"docs view": {args: []string{"docs", "view", "d1"}, method: "GET", path: "/docs/documents/d1", query: []string{"includeTabsContent=true"},
			resp: `{"documentId":"d1","title":"회의록","tabs":[{"documentTab":{"body":{"content":[{"paragraph":{"elements":[{"textRun":{"content":"첫 줄\n"}}]}},{"table":{"tableRows":[{"tableCells":[{"content":[{"paragraph":{"elements":[{"textRun":{"content":"가\n"}}]}}]},{"content":[{"paragraph":{"elements":[{"textRun":{"content":"나\n"}}]}}]}]}]}}]}},"childTabs":[{"documentTab":{"body":{"content":[{"paragraph":{"elements":[{"textRun":{"content":"둘째 탭\n"}}]}}]}}}]}]}`,
			out:  []string{`"text":"첫 줄\n가\t나\n둘째 탭\n"`}},
		"docs append": {args: []string{"docs", "append", "d1", "--text", "덧붙임"}, method: "POST", path: "/docs/documents/d1:batchUpdate",
			body: []string{`"endOfSegmentLocation":{}`, `"text":"덧붙임"`}},
		"docs insert at index": {args: []string{"docs", "append", "d1", "--text", "x", "--index", "1", "--tab", "t2"}, method: "POST", path: "/docs/documents/d1:batchUpdate",
			body: []string{`"location":{"index":1,"tabId":"t2"}`}},
		"docs create": {args: []string{"docs", "create", "--title", "새 문서"}, method: "POST", path: "/docs/documents",
			body: []string{`"title":"새 문서"`}, resp: `{"documentId":"d2","title":"새 문서"}`, out: []string{`"documentId":"d2"`}},

		"sheets view": {args: []string{"sheets", "view", "s1"}, method: "GET", path: "/sheets/spreadsheets/s1",
			resp: `{"spreadsheetId":"s1","properties":{"title":"표"},"sheets":[{"properties":{"title":"시트1"}}]}`, out: []string{`"시트1"`}},
		"sheets read": {args: []string{"sheets", "read", "s1", "시트1!A1:B2"}, method: "GET", path: "/sheets/spreadsheets/s1/values/%EC%8B%9C%ED%8A%B81%21A1:B2",
			resp: `{"range":"시트1!A1:B2","values":[["a",1],["b"]]}`, out: []string{`"values":[["a",1],["b"]]`}},
		"sheets read empty": {args: []string{"sheets", "read", "s1", "A1"}, method: "GET", path: "/sheets/spreadsheets/s1/values/A1",
			resp: `{"range":"A1"}`, out: []string{`"values":[]`}},
		"sheets write": {args: []string{"sheets", "write", "s1", "A1", "--row", `"a,b",2`}, method: "PUT", path: "/sheets/spreadsheets/s1/values/A1",
			query: []string{"valueInputOption=RAW"}, body: []string{`"values":[["a,b","2"]]`}, resp: `{"updatedCells":2}`, out: []string{`"updatedCells":2`}},
		"sheets append parsed": {args: []string{"sheets", "append", "s1", "A1", "--row", "=1+1", "--parse"}, method: "POST", path: "/sheets/spreadsheets/s1/values/A1:append",
			query: []string{"valueInputOption=USER_ENTERED", "insertDataOption=INSERT_ROWS"}, resp: `{"updates":{"updatedRows":1}}`, out: []string{`"updatedRows":1`}},
		"sheets create": {args: []string{"sheets", "create", "--title", "t", "--sheet", "a"}, method: "POST", path: "/sheets/spreadsheets",
			body: []string{`"sheets":[{"properties":{"title":"a"}}]`}, resp: `{"spreadsheetId":"s2"}`, out: []string{`"spreadsheetId":"s2"`}},

		"slides view": {args: []string{"slides", "view", "p1"}, method: "GET", path: "/slides/presentations/p1",
			resp: `{"presentationId":"p1","slides":[{"objectId":"g1","pageElements":[{"shape":{"text":{"textElements":[{"textRun":{"content":"제목"}}]}}}]}]}`, out: []string{`"text":"제목"`}},
		"slides create": {args: []string{"slides", "create", "--title", "발표"}, method: "POST", path: "/slides/presentations",
			resp: `{"presentationId":"p2","title":"발표"}`, out: []string{`"presentationId":"p2"`}},
		"slides replace": {args: []string{"slides", "replace", "p1", "--find", "{{이름}}", "--replace", "가"}, method: "POST", path: "/slides/presentations/p1:batchUpdate",
			body: []string{`"replaceAllText"`}, resp: `{"replies":[{"replaceAllText":{"occurrencesChanged":3}}]}`, out: []string{`"occurrencesChanged":3`}},

		"tasks lists": {args: []string{"tasks", "lists"}, method: "GET", path: "/tasks/users/@me/lists", resp: `{}`, out: []string{`"taskLists":[]`}},
		"tasks list page": {args: []string{"tasks", "list", "--page-token", "p1"}, method: "GET", path: "/tasks/lists/@default/tasks",
			query: []string{"pageToken=p1", "showCompleted=false"}, resp: `{"items":[{"id":"k1","title":"a"}],"nextPageToken":"p2"}`, out: []string{`"nextPageToken":"p2"`, `"truncated":true`}},
		"tasks add": {args: []string{"tasks", "add", "--title", "장보기", "--due", "2026-12-24"}, method: "POST", path: "/tasks/lists/@default/tasks",
			body: []string{`"due":"2026-12-24T00:00:00.000Z"`}, resp: `{"id":"k2"}`, out: []string{`"id":"k2"`}},
		"tasks done": {args: []string{"tasks", "done", "k1", "--list", "L"}, method: "PATCH", path: "/tasks/lists/L/tasks/k1",
			body: []string{`{"status":"completed"}`}},

		"contacts list": {args: []string{"contacts", "list"}, method: "GET", path: "/contacts/people/me/connections", resp: `{}`, out: []string{`"contacts":[]`}},
		"contacts search": {args: []string{"contacts", "search", "가"}, method: "GET", path: "/contacts/people:searchContacts",
			query: []string{"query=%EA%B0%80"}, resp: `{"results":[{"person":{"resourceName":"people/c1"}}]}`, out: []string{`"people/c1"`}},
		"contacts view": {args: []string{"contacts", "view", "people/c1"}, method: "GET", path: "/contacts/people/c1",
			resp: `{"resourceName":"people/c1"}`, out: []string{`"people/c1"`}},
		"contacts create": {args: []string{"contacts", "create", "--given-name", "길동", "--email", "a@x.com"}, method: "POST", path: "/contacts/people:createContact",
			body: []string{`"givenName":"길동"`, `"a@x.com"`}},
		"contacts update": {args: []string{"contacts", "update", "c1", "--family-name", "홍"}, method: "PATCH", path: "/contacts/people/c1:updateContact",
			query: []string{"updatePersonFields=names"}, body: []string{`"etag":"E"`, `"givenName":"길동"`, `"familyName":"홍"`},
			resp: `{"resourceName":"people/c1","etag":"E","names":[{"givenName":"길동"}]}`},

		"forms view": {args: []string{"forms", "view", "f1"}, method: "GET", path: "/forms/forms/f1",
			resp: `{"formId":"f1","info":{"title":"설문"}}`, out: []string{`"설문"`}},
		"forms responses": {args: []string{"forms", "responses", "f1"}, method: "GET", path: "/forms/forms/f1/responses", resp: `{}`, out: []string{`"responses":[]`}},
		"forms create": {args: []string{"forms", "create", "--title", "설문", "--description", "설명"}, method: "POST", path: "/forms/forms/f2:batchUpdate",
			body: []string{`"updateMask":"description"`}, resp: `{"formId":"f2"}`, out: []string{`"formId":"f2"`}},

		"meet create": {args: []string{"meet", "create"}, method: "POST", path: "/meet/spaces",
			resp: `{"name":"spaces/x","meetingUri":"https://meet.google.com/abc"}`, out: []string{`"spaces/x"`}},
		"meet view": {args: []string{"meet", "view", "abc-mnop-xyz"}, method: "GET", path: "/meet/spaces/abc-mnop-xyz"},
		"meet record list": {args: []string{"meet", "record", "list", "--page-token", "n"}, method: "GET", path: "/meet/conferenceRecords",
			query: []string{"pageToken=n"}, resp: `{}`, out: []string{`"conferenceRecords":[]`}},
		"meet record view": {args: []string{"meet", "record", "view", "conferenceRecords/r1"}, method: "GET", path: "/meet/conferenceRecords/r1"},
		"meet participants": {args: []string{"meet", "record", "participants", "r1"}, method: "GET", path: "/meet/conferenceRecords/r1/participants",
			resp: `{"participants":[{"anonymousUser":{"displayName":"손님"}}]}`, out: []string{`"손님"`}},

		"searchconsole sites": {args: []string{"searchconsole", "sites"}, method: "GET", path: "/searchconsole/sites",
			resp: `{"siteEntry":[{"siteUrl":"sc-domain:x.com"}]}`, out: []string{`"sc-domain:x.com"`}},
		"searchconsole query": {args: []string{"searchconsole", "query", "https://x.com/", "--from", "2026-12-01", "--to", "2026-12-20", "--max", "1", "--page-token", "1"},
			method: "POST", path: "/searchconsole/sites/https:%2F%2Fx.com%2F/searchAnalytics/query", body: []string{`"startRow":1`, `"dimensions":["query"]`},
			resp: `{"rows":[{"keys":["a"],"clicks":1}]}`, out: []string{`"nextPageToken":"2"`}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			e := setup(t, func(w http.ResponseWriter, c call) {
				if tc.resp == "" {
					io.WriteString(w, `{}`)
					return
				}
				io.WriteString(w, tc.resp)
			})
			out, err := run(t, append([]string{"--agent"}, tc.args...)...)
			if err != nil {
				t.Fatal(err)
			}
			got := e.last()
			if got.Method != tc.method || got.Path != tc.path {
				t.Fatalf("요청 %s %s, 원함 %s %s", got.Method, got.Path, tc.method, tc.path)
			}
			for _, want := range tc.query {
				if !strings.Contains(got.Query, want) {
					t.Errorf("쿼리에 %s 없음: %s", want, got.Query)
				}
			}
			for _, want := range tc.body {
				if !strings.Contains(string(got.Body), want) {
					t.Errorf("본문에 %s 없음: %s", want, got.Body)
				}
			}
			var flat bytes.Buffer
			if err := json.Compact(&flat, []byte(out)); err != nil {
				t.Fatal(err)
			}
			for _, want := range tc.out {
				if !strings.Contains(flat.String(), want) {
					t.Errorf("출력에 %s 없음: %s", want, out)
				}
			}
			// 사람용 출력도 깨지지 않는다.
			if _, err := run(t, tc.args...); err != nil {
				t.Errorf("사람용 출력: %v", err)
			}
		})
	}
}

func TestNewServiceGuards(t *testing.T) {
	e := setup(t, nil)
	for _, args := range [][]string{
		{"tasks", "delete", "k1", "--yes"},
		{"--agent", "tasks", "delete", "k1"},
		{"meet", "create", "--access", "open"},
		{"api", "--api", "sheets", "spreadsheets", "-X", "POST"},
	} {
		_, err := run(t, args...)
		mustBlocked(t, err)
	}
	if len(e.calls) != 0 {
		t.Fatalf("막힌 명령이 요청을 보냈다: %v", e.calls)
	}

	e.open(t, "tasks delete", "meet create --open")
	if _, err := run(t, "--agent", "tasks", "delete", "k1", "--list", "L"); err != nil {
		t.Fatal(err)
	}
	if c := e.last(); c.Method != "DELETE" || c.Path != "/tasks/lists/L/tasks/k1" {
		t.Fatalf("삭제 요청: %v", c)
	}
	if _, err := run(t, "--agent", "meet", "create", "--access", "open"); err != nil {
		t.Fatal(err)
	}
	if c := e.last(); !strings.Contains(string(c.Body), `"accessType":"OPEN"`) {
		t.Fatalf("회의 만들기: %s", c.Body)
	}
	before := len(e.calls)
	if _, err := run(t, "--agent", "tasks", "delete", ".."); err == nil || len(e.calls) != before {
		t.Fatalf(`".." ID가 나갔다: %v`, err)
	}
}

func TestNewServiceErrors(t *testing.T) {
	status, body := 200, ""
	setup(t, func(w http.ResponseWriter, c call) {
		w.WriteHeader(status)
		io.WriteString(w, body)
	})

	status, body = 404, `{"error":{"code":404,"message":"Requested entity was not found.","status":"NOT_FOUND"}}`
	_, err := run(t, "--agent", "docs", "view", "none")
	if cliutil.ExitCode(err) != 4 {
		t.Fatalf("없는 문서: %v", err)
	}

	status, body = 403, `{"error":{"code":403,"message":"The caller does not have permission","status":"PERMISSION_DENIED"}}`
	_, err = run(t, "--agent", "sheets", "view", "s1")
	if cliutil.ExitCode(err) != 7 || strings.Contains(err.Error(), "auth login") {
		t.Fatalf("권한 없음: %v", err)
	}

	status, body = 403, `{"error":{"code":403,"message":"Request had insufficient authentication scopes.","status":"PERMISSION_DENIED","details":[{"reason":"ACCESS_TOKEN_SCOPE_INSUFFICIENT"}]}}`
	for _, svc := range []google.Service{google.SvcDocs, google.SvcSheets, google.SvcSlides, google.SvcTasks, google.SvcContacts, google.SvcForms, google.SvcMeet, google.SvcSearchConsole} {
		args := map[google.Service][]string{
			google.SvcDocs: {"docs", "view", "x"}, google.SvcSheets: {"sheets", "view", "x"}, google.SvcSlides: {"slides", "view", "x"},
			google.SvcTasks: {"tasks", "lists"}, google.SvcContacts: {"contacts", "list"}, google.SvcForms: {"forms", "view", "x"},
			google.SvcMeet: {"meet", "record", "list"}, google.SvcSearchConsole: {"searchconsole", "sites"},
		}[svc]
		_, err = run(t, args...)
		if cliutil.ExitCode(err) != 7 || !strings.Contains(err.Error(), "auth login --services "+string(svc)) {
			t.Fatalf("%s 동의 없음: %v", svc, err)
		}
	}
}
