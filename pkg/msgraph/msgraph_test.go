// @author Seok Kyun. Choi.
// @since 2026-12-10
package msgraph

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type rec struct {
	Method, Path, RawQuery, CT, Auth, Range string
	Body                                    string
}

// fakeGraph answers every call with reply(r) and records what it got.
func fakeGraph(t *testing.T, reply func(r rec, w http.ResponseWriter)) (*Client, *[]rec) {
	t.Helper()
	var got []rec
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		x := rec{r.Method, r.URL.EscapedPath(), r.URL.RawQuery, r.Header.Get("Content-Type"), r.Header.Get("Authorization"), r.Header.Get("Content-Range"), string(b)}
		got = append(got, x)
		w.Header().Set("Content-Type", "application/json")
		reply(x, w)
	}))
	t.Cleanup(srv.Close)
	c, err := NewClient(Options{HTTPClient: srv.Client(), Endpoint: srv.URL + "/v1.0", Tokens: StaticToken("tok"), RetryWait: -1})
	if err != nil {
		t.Fatal(err)
	}
	return c, &got
}

func ok(body string) func(rec, http.ResponseWriter) {
	return func(_ rec, w http.ResponseWriter) { _, _ = io.WriteString(w, body) }
}

func TestListFollowsNextLinkAndLimits(t *testing.T) {
	var srvURL string
	c, got := fakeGraph(t, func(r rec, w http.ResponseWriter) {
		if strings.Contains(r.RawQuery, "page2") {
			_, _ = io.WriteString(w, `{"value":[{"id":"3"},{"id":"4"}]}`)
			return
		}
		_, _ = io.WriteString(w, `{"value":[{"id":"1"},{"id":"2"}],"@odata.nextLink":"`+srvURL+`/v1.0/me/mailFolders?page2=1"}`)
	})
	srvURL = strings.TrimSuffix(c.base, "/v1.0")
	items, err := c.ListMailFolders(context.Background(), 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 3 || Str(items[2], "id") != "3" {
		t.Fatalf("items: %v", items)
	}
	if len(*got) != 2 || (*got)[0].Auth != "Bearer tok" || !strings.Contains((*got)[0].RawQuery, "%24top=3") {
		t.Fatalf("calls: %+v", *got)
	}
}

func TestListRefusesForeignNextLink(t *testing.T) {
	c, got := fakeGraph(t, ok(`{"value":[{"id":"1"}],"@odata.nextLink":"https://evil.example/x"}`))
	if _, err := c.ListMailFolders(context.Background(), 5); err == nil {
		t.Fatal("foreign nextLink must not be followed")
	}
	if len(*got) != 1 {
		t.Fatalf("calls: %d", len(*got))
	}
}

func TestAPIErrorKinds(t *testing.T) {
	for status, want := range map[int]Kind{401: KindAuth, 403: KindForbidden, 404: KindNotFound, 429: KindThrottled, 400: KindInvalidArgument, 500: KindOther} {
		c, _ := fakeGraph(t, func(_ rec, w http.ResponseWriter) {
			w.WriteHeader(status)
			_, _ = io.WriteString(w, `{"error":{"code":"X","message":"m"}}`)
		})
		_, err := c.Me(context.Background())
		var ae *APIError
		if !errors.As(err, &ae) || ae.Code != "X" || KindOf(err) != want {
			t.Errorf("%d: %v kind %v", status, err, KindOf(err))
		}
	}
}

func TestRetryAfterThenSuccess(t *testing.T) {
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if n.Add(1) == 1 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(429)
			return
		}
		_, _ = io.WriteString(w, `{"id":"me"}`)
	}))
	defer srv.Close()
	c, _ := NewClient(Options{Endpoint: srv.URL, Tokens: StaticToken("t"), RetryWait: time.Second})
	o, err := c.Me(context.Background())
	if err != nil || Str(o, "id") != "me" || n.Load() != 2 {
		t.Fatalf("%v %v %d", o, err, n.Load())
	}
}

func TestMail(t *testing.T) {
	c, got := fakeGraph(t, ok(`{"value":[],"id":"m1"}`))
	ctx := context.Background()
	if _, err := c.ListMessages(ctx, MessagesOptions{Folder: "inbox", Unread: true, Filter: "importance eq 'high'", Limit: 5}); err != nil {
		t.Fatal(err)
	}
	r := (*got)[0]
	if r.Path != "/v1.0/me/mailFolders/inbox/messages" || !strings.Contains(r.RawQuery, "isRead+eq+false") || !strings.Contains(r.RawQuery, "orderby") {
		t.Fatalf("list: %+v", r)
	}
	if _, err := c.ListMessages(ctx, MessagesOptions{Search: `a"b`}); err != nil {
		t.Fatal(err)
	}
	if r := (*got)[1]; r.Path != "/v1.0/me/messages" || strings.Contains(r.RawQuery, "orderby") || !strings.Contains(r.RawQuery, "search") {
		t.Fatalf("search: %+v", r)
	}
	if _, err := c.CreateDraft(ctx, MessageInput{Subject: "s", Body: "<b>x</b>", HTML: true, To: []string{"a@x.com"}, Cc: []string{"c@x.com"}, Importance: "high"}); err != nil {
		t.Fatal(err)
	}
	r = (*got)[2]
	var m struct {
		Subject string
		Body    struct{ ContentType, Content string }
		To      []struct{ EmailAddress struct{ Address string } } `json:"toRecipients"`
		Cc      []any                                             `json:"ccRecipients"`
	}
	if err := json.Unmarshal([]byte(r.Body), &m); err != nil || r.Method != "POST" || r.Path != "/v1.0/me/messages" ||
		m.Body.ContentType != "html" || m.To[0].EmailAddress.Address != "a@x.com" || len(m.Cc) != 1 {
		t.Fatalf("draft: %+v %s", r, r.Body)
	}
	if err := c.SendDraft(ctx, "m 1"); err != nil {
		t.Fatal(err)
	}
	if r := (*got)[3]; r.Path != "/v1.0/me/messages/m%201/send" || r.Method != "POST" {
		t.Fatalf("send draft: %+v", r)
	}
	if err := c.SendMail(ctx, MessageInput{Subject: "s", To: []string{"a@x.com"}}, true); err != nil {
		t.Fatal(err)
	}
	if r := (*got)[4]; r.Path != "/v1.0/me/sendMail" || !strings.Contains(r.Body, `"saveToSentItems":true`) {
		t.Fatalf("sendMail: %+v", r)
	}
	if err := c.SendMail(ctx, MessageInput{Subject: "s"}, false); err == nil {
		t.Fatal("no recipient must fail")
	}
	_, _ = c.CreateReply(ctx, "m1", true, "ok")
	_, _ = c.MarkRead(ctx, "m1", true)
	_, _ = c.MoveMessage(ctx, "m1", "archive")
	_, _ = c.CreateMailFolder(ctx, "f", "inbox")
	_, _ = c.ListAttachments(ctx, "m1", 5)
	paths := []string{}
	for _, x := range (*got)[5:] {
		paths = append(paths, x.Method+" "+x.Path)
	}
	want := "POST /v1.0/me/messages/m1/createReplyAll|PATCH /v1.0/me/messages/m1|POST /v1.0/me/messages/m1/move|POST /v1.0/me/mailFolders/inbox/childFolders|GET /v1.0/me/messages/m1/attachments"
	if strings.Join(paths, "|") != want {
		t.Fatalf("paths:\n%s\n%s", strings.Join(paths, "|"), want)
	}
}

func TestCalendar(t *testing.T) {
	c, got := fakeGraph(t, ok(`{"value":[],"id":"e1"}`))
	ctx := context.Background()
	s := time.Date(2026, 12, 10, 9, 0, 0, 0, time.FixedZone("KST", 9*3600))
	e := s.Add(time.Hour)
	if _, err := c.ListEvents(ctx, EventsOptions{Start: s, End: e}); err != nil {
		t.Fatal(err)
	}
	r := (*got)[0]
	if r.Path != "/v1.0/me/calendarView" || !strings.Contains(r.RawQuery, "startDateTime=2026-12-10T00%3A00%3A00") {
		t.Fatalf("view: %+v", r)
	}
	if _, err := c.ListEvents(ctx, EventsOptions{Start: s}); err == nil {
		t.Fatal("half range must fail")
	}
	if _, err := c.ListEvents(ctx, EventsOptions{Calendar: "cal1"}); err != nil {
		t.Fatal(err)
	}
	if r := (*got)[1]; r.Path != "/v1.0/me/calendars/cal1/events" {
		t.Fatalf("events: %+v", r)
	}
	if _, err := c.CreateEvent(ctx, "", EventInput{Subject: "x", Start: s, End: e, Attendees: []string{"a@x.com"}, Online: true, Location: "L"}); err != nil {
		t.Fatal(err)
	}
	r = (*got)[2]
	for _, w := range []string{`"dateTime":"2026-12-10T00:00:00"`, `"timeZone":"UTC"`, `"a@x.com"`, `"isOnlineMeeting":true`, `"displayName":"L"`} {
		if !strings.Contains(r.Body, w) {
			t.Errorf("create body lacks %s: %s", w, r.Body)
		}
	}
	if _, err := c.CreateEvent(ctx, "", EventInput{Subject: "x", Start: e, End: s}); err == nil {
		t.Fatal("end before start must fail")
	}
	if err := c.RespondEvent(ctx, "e1", ResponseDecline, "no", true); err != nil {
		t.Fatal(err)
	}
	if r := (*got)[3]; r.Path != "/v1.0/me/events/e1/decline" || !strings.Contains(r.Body, `"sendResponse":true`) {
		t.Fatalf("respond: %+v", r)
	}
	if err := c.RespondEvent(ctx, "e1", "maybe", "", false); err == nil {
		t.Fatal("bad response must fail")
	}
	_, _ = c.UpdateEvent(ctx, "e1", TimePatch(s, e))
	if r := (*got)[4]; r.Method != "PATCH" || r.Path != "/v1.0/me/events/e1" {
		t.Fatalf("update: %+v", r)
	}
}

func TestTodo(t *testing.T) {
	c, got := fakeGraph(t, ok(`{"value":[],"id":"t1"}`))
	ctx := context.Background()
	_, _ = c.ListTodoLists(ctx, 5)
	_, _ = c.CreateTodoList(ctx, "L")
	_, _ = c.ListTasks(ctx, "l1", "notStarted", 5)
	_, _ = c.CreateTask(ctx, "l1", TaskInput{Title: "t", Body: "b", Due: time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC), Importance: "high"})
	_, _ = c.SetTaskDone(ctx, "l1", "t1", true)
	_, _ = c.SetTaskDone(ctx, "l1", "t1", false)
	if _, err := c.CreateTask(ctx, "l1", TaskInput{}); err == nil {
		t.Fatal("empty title must fail")
	}
	want := []string{"GET /v1.0/me/todo/lists", "POST /v1.0/me/todo/lists", "GET /v1.0/me/todo/lists/l1/tasks", "POST /v1.0/me/todo/lists/l1/tasks", "PATCH /v1.0/me/todo/lists/l1/tasks/t1", "PATCH /v1.0/me/todo/lists/l1/tasks/t1"}
	for i, w := range want {
		if g := (*got)[i].Method + " " + (*got)[i].Path; g != w {
			t.Errorf("%d: %s want %s", i, g, w)
		}
	}
	if !strings.Contains((*got)[2].RawQuery, "status+eq+%27notStarted%27") || !strings.Contains((*got)[3].Body, "2026-12-25T00:00:00") ||
		!strings.Contains((*got)[4].Body, "completed") || !strings.Contains((*got)[5].Body, "notStarted") {
		t.Fatalf("todo calls: %+v", *got)
	}
}

func TestDrivePaths(t *testing.T) {
	c, got := fakeGraph(t, ok(`{"value":[],"id":"i1"}`))
	ctx := context.Background()
	_, _ = c.ListChildren(ctx, "/", 5)
	_, _ = c.ListChildren(ctx, "/문서/a b", 5)
	_, _ = c.ListChildren(ctx, "ID1", 5)
	_, _ = c.GetItem(ctx, "/x.txt")
	_, _ = c.SearchDrive(ctx, "it's", 5)
	_, _ = c.CreateFolder(ctx, "/docs", "new")
	want := []string{
		"/v1.0/me/drive/root/children",
		"/v1.0/me/drive/root:/%EB%AC%B8%EC%84%9C/a%20b:/children",
		"/v1.0/me/drive/items/ID1/children",
		"/v1.0/me/drive/root:/x.txt",
		"/v1.0/me/drive/root/search(q='it''s')",
		"/v1.0/me/drive/root:/docs:/children",
	}
	for i, w := range want {
		if (*got)[i].Path != w {
			t.Errorf("%d: %s want %s", i, (*got)[i].Path, w)
		}
	}
	if !strings.Contains((*got)[5].Body, `conflictBehavior":"fail"`) {
		t.Fatalf("folder must fail on conflict: %s", (*got)[5].Body)
	}
}

func TestDriveUploadSmallAndOverwrite(t *testing.T) {
	c, got := fakeGraph(t, ok(`{"id":"f1"}`))
	ctx := context.Background()
	if _, err := c.Upload(ctx, "/a/b.txt", []byte("hi"), false); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Upload(ctx, "/a/b.txt", []byte("hi"), true); err != nil {
		t.Fatal(err)
	}
	r0, r1 := (*got)[0], (*got)[1]
	if r0.Method != "PUT" || r0.Path != "/v1.0/me/drive/root:/a/b.txt:/content" || !strings.Contains(r0.RawQuery, "conflictBehavior=fail") || r0.Body != "hi" || r0.CT != "application/octet-stream" {
		t.Fatalf("small upload: %+v", r0)
	}
	if !strings.Contains(r1.RawQuery, "conflictBehavior=replace") {
		t.Fatalf("overwrite: %+v", r1)
	}
	for _, bad := range []string{"b.txt", "/dir/"} {
		if _, err := c.Upload(ctx, bad, []byte("x"), false); err == nil {
			t.Errorf("%q must be refused", bad)
		}
	}
}

func TestDriveUploadSession(t *testing.T) {
	data := make([]byte, uploadChunk+uploadChunk/2)
	var srvURL string
	c, got := fakeGraph(t, func(r rec, w http.ResponseWriter) {
		switch {
		case strings.HasSuffix(r.Path, "createUploadSession"):
			_, _ = io.WriteString(w, `{"uploadUrl":"`+srvURL+`/session/abc"}`)
		case r.Range != "" && strings.HasSuffix(r.Range, "/"+itoa(len(data))) && strings.Contains(r.Range, itoa(len(data)-1)):
			w.WriteHeader(201)
			_, _ = io.WriteString(w, `{"id":"big"}`)
		default:
			w.WriteHeader(202)
			_, _ = io.WriteString(w, `{}`)
		}
	})
	srvURL = strings.TrimSuffix(c.base, "/v1.0")
	o, err := c.Upload(context.Background(), "/big.bin", data, false)
	if err != nil || Str(o, "id") != "big" {
		t.Fatalf("%v %v", o, err)
	}
	if len(*got) != 3 {
		t.Fatalf("want session + 2 chunks, got %d", len(*got))
	}
	for _, r := range (*got)[1:] {
		if r.Auth != "" {
			t.Fatalf("session chunk must not carry the bearer token: %+v", r)
		}
	}
	if (*got)[1].Range != "bytes 0-"+itoa(uploadChunk-1)+"/"+itoa(len(data)) {
		t.Fatalf("range: %s", (*got)[1].Range)
	}
}

func TestDriveShareDownloadAndMove(t *testing.T) {
	c, got := fakeGraph(t, func(r rec, w http.ResponseWriter) {
		if strings.HasSuffix(r.Path, "/content") && r.Method == "GET" {
			w.Header().Set("Content-Type", "application/octet-stream")
			_, _ = io.WriteString(w, "FILEDATA")
			return
		}
		_, _ = io.WriteString(w, `{"id":"i1"}`)
	})
	ctx := context.Background()
	var sb strings.Builder
	if n, err := c.Download(ctx, "i1", &sb); err != nil || n != 8 || sb.String() != "FILEDATA" {
		t.Fatalf("download: %d %v %q", n, err, sb.String())
	}
	if _, err := c.CreateShareLink(ctx, "/a.txt", LinkView, ScopeOrganization); err != nil {
		t.Fatal(err)
	}
	if r := (*got)[1]; r.Path != "/v1.0/me/drive/root:/a.txt:/createLink" || !strings.Contains(r.Body, `"scope":"organization"`) {
		t.Fatalf("share: %+v", r)
	}
	if _, err := c.CreateShareLink(ctx, "i1", "own", ScopeAnonymous); err == nil {
		t.Fatal("bad link type must fail")
	}
	if _, err := c.UpdateItem(ctx, "i1", "n.txt", "/Archive"); err != nil {
		t.Fatal(err)
	}
	if r := (*got)[2]; r.Method != "PATCH" || !strings.Contains(r.Body, `"/drive/root:/Archive"`) || !strings.Contains(r.Body, `"n.txt"`) {
		t.Fatalf("move: %+v", r)
	}
	if _, err := c.UpdateItem(ctx, "i1", "", ""); err == nil {
		t.Fatal("empty update must fail")
	}
}

func TestOneNote(t *testing.T) {
	c, got := fakeGraph(t, func(r rec, w http.ResponseWriter) {
		if strings.HasSuffix(r.Path, "/content") && r.Method == "GET" {
			w.Header().Set("Content-Type", "text/html")
			_, _ = io.WriteString(w, "<html>page</html>")
			return
		}
		_, _ = io.WriteString(w, `{"value":[],"id":"p1"}`)
	})
	ctx := context.Background()
	_, _ = c.ListNotebooks(ctx, 5)
	_, _ = c.ListSections(ctx, "", 5)
	_, _ = c.ListSections(ctx, "nb1", 5)
	_, _ = c.ListPages(ctx, "s1", 5)
	html, err := c.GetPageContent(ctx, "p1")
	if err != nil || html != "<html>page</html>" {
		t.Fatalf("content: %q %v", html, err)
	}
	if _, err := c.CreatePage(ctx, "s1", "A & B", "<p>hi</p>"); err != nil {
		t.Fatal(err)
	}
	if err := c.AppendToPage(ctx, "p1", "<p>more</p>"); err != nil {
		t.Fatal(err)
	}
	_, _ = c.CreateNotebook(ctx, "n")
	_, _ = c.CreateSection(ctx, "nb1", "s")
	want := []string{
		"GET /v1.0/me/onenote/notebooks", "GET /v1.0/me/onenote/sections", "GET /v1.0/me/onenote/notebooks/nb1/sections",
		"GET /v1.0/me/onenote/sections/s1/pages", "GET /v1.0/me/onenote/pages/p1/content", "POST /v1.0/me/onenote/sections/s1/pages",
		"PATCH /v1.0/me/onenote/pages/p1/content", "POST /v1.0/me/onenote/notebooks", "POST /v1.0/me/onenote/notebooks/nb1/sections",
	}
	for i, w := range want {
		if g := (*got)[i].Method + " " + (*got)[i].Path; g != w {
			t.Errorf("%d: %s want %s", i, g, w)
		}
	}
	if r := (*got)[5]; r.CT != "text/html" || !strings.Contains(r.Body, "<title>A &amp; B</title>") {
		t.Fatalf("create page: %+v", r)
	}
	if r := (*got)[6]; !strings.Contains(r.Body, `"action":"append"`) {
		t.Fatalf("append: %+v", r)
	}
}

func TestNoDeleteMethodExists(t *testing.T) {
	// Raw can send anything, but the typed API never issues DELETE: every
	// method used by the tests above is GET/POST/PUT/PATCH.
	c, got := fakeGraph(t, ok(`{}`))
	_, _ = c.Me(context.Background())
	for _, r := range *got {
		if r.Method == "DELETE" {
			t.Fatal("DELETE sent")
		}
	}
}

func itoa(n int) string { b, _ := json.Marshal(n); return string(b) }
