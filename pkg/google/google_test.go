package google

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// rec은 마지막 요청을 기록하는 가짜 서버다. 모든 API 주소가 서버 아래 /<api>로 간다.
type rec struct {
	method, path, rawQuery, auth, ctype string
	body                                []byte
}

func newTest(t *testing.T, status int, resp string) (*Client, *rec) {
	t.Helper()
	r := &rec{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		r.method, r.path, r.rawQuery = req.Method, req.URL.Path, req.URL.RawQuery
		r.auth, r.ctype = req.Header.Get("Authorization"), req.Header.Get("Content-Type")
		r.body, _ = io.ReadAll(req.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		io.WriteString(w, resp)
	}))
	t.Cleanup(srv.Close)
	base := map[API]string{}
	for a := range defaultBase {
		base[a] = srv.URL + "/" + string(a)
	}
	c, err := NewClient(Options{Tokens: StaticSource("tok"), BaseURL: base})
	if err != nil {
		t.Fatal(err)
	}
	return c, r
}

func mustJSON(t *testing.T, b []byte) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("본문이 JSON이 아니다: %v: %s", err, b)
	}
	return m
}

func TestRawAuthAndError(t *testing.T) {
	c, r := newTest(t, 200, `{"ok":true}`)
	resp, err := c.Raw(t.Context(), Gmail, "get", "/users/me/profile", nil, nil)
	if err != nil || r.auth != "Bearer tok" || r.path != "/gmail/users/me/profile" || r.method != "GET" || !strings.Contains(string(resp.Body), "ok") {
		t.Fatalf("raw: %v %+v", err, r)
	}

	c, _ = newTest(t, 403, `{"error":{"code":403,"message":"nope","status":"PERMISSION_DENIED","errors":[{"reason":"forbidden"}]}}`)
	_, err = c.GmailProfile(t.Context())
	var ae *APIError
	if !errors.As(err, &ae) || ae.Status != "PERMISSION_DENIED" || ae.Reason != "forbidden" || KindOf(err) != KindForbidden {
		t.Fatalf("api error: %v", err)
	}
	if WorkspaceOnly(err) {
		t.Fatal("gmail 오류를 워크스페이스 전용으로 보면 안 된다")
	}
}

func TestKindOf(t *testing.T) {
	cases := []struct {
		err  error
		want Kind
	}{
		{&APIError{StatusCode: 401}, KindAuth},
		{&TokenError{Status: 400, Code: "invalid_grant"}, KindAuth},
		{&APIError{StatusCode: 403, Reason: "rateLimitExceeded"}, KindQuota},
		{&APIError{StatusCode: 403, Reason: "userRateLimitExceeded"}, KindQuota},
		{&APIError{StatusCode: 429}, KindQuota},
		{&APIError{StatusCode: 403}, KindForbidden},
		{&APIError{StatusCode: 404}, KindNotFound},
		{&APIError{StatusCode: 400}, KindInvalidArgument},
		{&APIError{StatusCode: 409}, KindConflict},
		{errors.New("x"), KindOther},
	}
	for _, c := range cases {
		if got := KindOf(c.err); got != c.want {
			t.Errorf("%v: %v, want %v", c.err, got, c.want)
		}
	}
}

func TestWorkspaceOnly(t *testing.T) {
	if !WorkspaceOnly(&APIError{API: Chat, StatusCode: 403, Status: "PERMISSION_DENIED"}) ||
		!WorkspaceOnly(&APIError{API: Keep, StatusCode: 400, Status: "FAILED_PRECONDITION"}) {
		t.Fatal("챗·킵의 403/FAILED_PRECONDITION은 계정 종류 안내 대상이다")
	}
	if WorkspaceOnly(&APIError{API: Chat, StatusCode: 404}) || WorkspaceOnly(&APIError{API: Drive, StatusCode: 403}) {
		t.Fatal("404나 다른 API는 아니다")
	}
}

func TestGmail(t *testing.T) {
	c, r := newTest(t, 200, `{"messages":[{"id":"m1","threadId":"t1"}],"nextPageToken":"n"}`)
	l, err := c.ListMessages(t.Context(), ListOpts{Query: "is:unread", LabelIDs: []string{"INBOX", "X"}, MaxResults: 5})
	if err != nil || len(l.Messages) != 1 || l.NextPageToken != "n" {
		t.Fatalf("list: %v %+v", err, l)
	}
	if r.path != "/gmail/users/me/messages" || !strings.Contains(r.rawQuery, "q=is%3Aunread") || strings.Count(r.rawQuery, "labelIds=") != 2 || !strings.Contains(r.rawQuery, "maxResults=5") {
		t.Fatalf("list 요청: %+v", r)
	}

	body := base64.RawURLEncoding.EncodeToString([]byte("안녕 본문"))
	c, r = newTest(t, 200, `{"id":"m1","payload":{"mimeType":"multipart/mixed","headers":[{"name":"Subject","value":"제목"}],"parts":[
		{"mimeType":"text/plain","body":{"data":"`+body+`"}},
		{"mimeType":"application/pdf","filename":"a.pdf","body":{"attachmentId":"att1","size":3}}]}}`)
	m, err := c.GetMessage(t.Context(), "m1", "full", nil)
	if err != nil || m.Header("subject") != "제목" || m.Text() != "안녕 본문" || len(m.Attachments()) != 1 || m.Attachments()[0].AttachmentID != "att1" {
		t.Fatalf("get: %v %+v", err, m)
	}
	if r.path != "/gmail/users/me/messages/m1" || r.rawQuery != "format=full" {
		t.Fatalf("get 요청: %+v", r)
	}

	c, r = newTest(t, 200, `{"id":"m1"}`)
	if _, err := c.ModifyMessage(t.Context(), "m1", nil, []string{"UNREAD"}); err != nil {
		t.Fatal(err)
	}
	b := mustJSON(t, r.body)
	if r.method != "POST" || r.path != "/gmail/users/me/messages/m1/modify" || len(b["addLabelIds"].([]any)) != 0 || b["removeLabelIds"].([]any)[0] != "UNREAD" {
		t.Fatalf("modify: %+v %s", r, r.body)
	}

	c, r = newTest(t, 200, `{"data":"`+base64.RawURLEncoding.EncodeToString([]byte("PDF"))+`"}`)
	data, err := c.GetAttachment(t.Context(), "m1", "att1")
	if err != nil || string(data) != "PDF" || r.path != "/gmail/users/me/messages/m1/attachments/att1" {
		t.Fatalf("attachment: %v %q %+v", err, data, r)
	}

	c, r = newTest(t, 200, `{"id":"s1","threadId":"t1"}`)
	if _, err := c.SendMessage(t.Context(), []byte("raw mail"), "t1"); err != nil {
		t.Fatal(err)
	}
	b = mustJSON(t, r.body)
	got, _ := base64.RawURLEncoding.DecodeString(b["raw"].(string))
	if r.path != "/gmail/users/me/messages/send" || string(got) != "raw mail" || b["threadId"] != "t1" {
		t.Fatalf("send: %+v %s", r, r.body)
	}
}

func TestGmailLabelsThreadsDrafts(t *testing.T) {
	c, r := newTest(t, 200, `{"labels":[{"id":"L1","name":"a"}]}`)
	ls, err := c.ListLabels(t.Context())
	if err != nil || len(ls) != 1 || r.path != "/gmail/users/me/labels" {
		t.Fatalf("labels: %v %+v", err, r)
	}
	if _, err := c.CreateLabel(t.Context(), Label{ID: "ignored", Name: "새 라벨"}); err != nil {
		t.Fatal(err)
	}
	if b := mustJSON(t, r.body); r.method != "POST" || b["name"] != "새 라벨" || b["id"] != nil {
		t.Fatalf("create label: %s", r.body)
	}
	if _, err := c.UpdateLabel(t.Context(), "L1", Label{Name: "b"}); err != nil || r.method != "PATCH" || r.path != "/gmail/users/me/labels/L1" {
		t.Fatalf("update label: %v %+v", err, r)
	}

	if _, err := c.ListThreads(t.Context(), ListOpts{Query: "from:a"}); err != nil || r.path != "/gmail/users/me/threads" {
		t.Fatalf("threads: %v %+v", err, r)
	}
	if _, err := c.GetThread(t.Context(), "t1", "metadata"); err != nil || r.path != "/gmail/users/me/threads/t1" || r.rawQuery != "format=metadata" {
		t.Fatalf("thread: %v %+v", err, r)
	}
	if _, err := c.ModifyThread(t.Context(), "t1", []string{"STARRED"}, nil); err != nil || r.path != "/gmail/users/me/threads/t1/modify" {
		t.Fatalf("thread modify: %v %+v", err, r)
	}

	if _, err := c.CreateDraft(t.Context(), []byte("d"), ""); err != nil || r.path != "/gmail/users/me/drafts" {
		t.Fatalf("draft create: %v %+v", err, r)
	}
	if b := mustJSON(t, r.body); b["message"].(map[string]any)["raw"] == nil {
		t.Fatalf("draft body: %s", r.body)
	}
	if _, err := c.UpdateDraft(t.Context(), "d1", []byte("d"), ""); err != nil || r.method != "PUT" || r.path != "/gmail/users/me/drafts/d1" {
		t.Fatalf("draft update: %v %+v", err, r)
	}
	if _, err := c.SendDraft(t.Context(), "d1"); err != nil || r.path != "/gmail/users/me/drafts/send" || mustJSON(t, r.body)["id"] != "d1" {
		t.Fatalf("draft send: %v %+v", err, r)
	}
	if _, err := c.ListDrafts(t.Context(), ListOpts{}); err != nil || r.path != "/gmail/users/me/drafts" {
		t.Fatalf("drafts: %v %+v", err, r)
	}
	if _, err := c.TrashMessage(t.Context(), "m1"); err != nil || r.path != "/gmail/users/me/messages/m1/trash" {
		t.Fatalf("trash: %v %+v", err, r)
	}
}

func TestMailBytes(t *testing.T) {
	raw, err := Mail{
		From: []string{"a@x.com"}, To: []string{"b@x.com"}, Subject: "안녕", Text: "본문", HTML: "<b>본문</b>",
		Attachments: []Attachment{{Filename: "a.txt", ContentType: "text/plain", Data: []byte("hello")}},
		InReplyTo:   "<id@x>",
	}.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	for _, want := range []string{"To: b@x.com", "Subject: =?UTF-8?q?", "In-Reply-To: <id@x>", "multipart/mixed", "multipart/alternative", `filename=a.txt`, base64.StdEncoding.EncodeToString([]byte("hello"))} {
		if !strings.Contains(s, want) {
			t.Errorf("%q 없음:\n%s", want, s)
		}
	}

	if _, err := (Mail{To: []string{"b@x.com"}, Subject: "a\r\nBcc: evil@x.com", Text: "x"}).Bytes(); err == nil {
		t.Error("제목의 줄바꿈(헤더 삽입)을 막아야 한다")
	}
	if _, err := (Mail{To: []string{"b@x.com\r\nBcc: e@x.com"}, Text: "x"}).Bytes(); err == nil {
		t.Error("받는 사람의 줄바꿈을 막아야 한다")
	}
	if _, err := (Mail{Text: "x"}).Bytes(); err == nil {
		t.Error("받는 사람이 없으면 오류")
	}
	if _, err := (Mail{To: []string{"b@x.com"}}).Bytes(); err == nil {
		t.Error("본문이 없으면 오류")
	}
	plain, err := Mail{To: []string{"b@x.com"}, Text: "t"}.Bytes()
	if err != nil || !strings.Contains(string(plain), "Content-Type: text/plain; charset=UTF-8\r\nContent-Transfer-Encoding: base64\r\n\r\n") {
		t.Fatalf("plain: %v\n%s", err, plain)
	}
}

func TestCalendar(t *testing.T) {
	c, r := newTest(t, 200, `{"items":[{"id":"primary","summary":"나","primary":true}]}`)
	cals, err := c.ListCalendars(t.Context())
	if err != nil || len(cals) != 1 || !cals[0].Primary || r.path != "/calendar/users/me/calendarList" {
		t.Fatalf("calendars: %v %+v", err, r)
	}

	c, r = newTest(t, 200, `{"items":[{"id":"e1","summary":"회의","start":{"dateTime":"2026-12-11T10:00:00+09:00"}}]}`)
	min := time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC)
	el, err := c.ListEvents(t.Context(), "me@x.com", EventListOpts{TimeMin: min, TimeMax: min.Add(24 * time.Hour), SingleEvents: true, OrderBy: "startTime"})
	if err != nil || len(el.Items) != 1 || r.path != "/calendar/calendars/me@x.com/events" {
		t.Fatalf("events: %v %+v", err, r)
	}
	for _, want := range []string{"singleEvents=true", "orderBy=startTime", "timeMin=2026-12-11T00%3A00%3A00Z"} {
		if !strings.Contains(r.rawQuery, want) {
			t.Errorf("%s 없음: %s", want, r.rawQuery)
		}
	}

	c, r = newTest(t, 200, `{"id":"e2"}`)
	_, err = c.CreateEvent(t.Context(), "", Event{Summary: "점심", Start: &EventTime{DateTime: "2026-12-11T12:00:00+09:00"}, End: &EventTime{DateTime: "2026-12-11T13:00:00+09:00"}}, EventWriteOpts{CreateMeet: true})
	if err != nil || r.method != "POST" || r.path != "/calendar/calendars/primary/events" {
		t.Fatalf("create: %v %+v", err, r)
	}
	if !strings.Contains(r.rawQuery, "sendUpdates=none") || !strings.Contains(r.rawQuery, "conferenceDataVersion=1") {
		t.Errorf("기본은 메일을 보내지 않는다: %s", r.rawQuery)
	}
	if b := mustJSON(t, r.body); b["conferenceData"] == nil || b["summary"] != "점심" {
		t.Errorf("body: %s", r.body)
	}

	if _, err := c.QuickAddEvent(t.Context(), "primary", "내일 3시 회의", ""); err != nil || r.path != "/calendar/calendars/primary/events/quickAdd" || !strings.Contains(r.rawQuery, "text=") {
		t.Fatalf("quickadd: %v %+v", err, r)
	}
	if _, err := c.FreeBusy(t.Context(), min, min.Add(time.Hour), []string{"a@x.com"}); err != nil || r.path != "/calendar/freeBusy" {
		t.Fatalf("freebusy: %v %+v", err, r)
	}
}

func TestRespondEvent(t *testing.T) {
	var methods []string
	var patched map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		methods = append(methods, req.Method)
		if req.Method == "PATCH" {
			b, _ := io.ReadAll(req.Body)
			json.Unmarshal(b, &patched)
			if req.URL.Query().Get("sendUpdates") != "all" {
				t.Errorf("sendUpdates: %s", req.URL.RawQuery)
			}
		}
		io.WriteString(w, `{"id":"e1","attendees":[{"email":"o@x.com","organizer":true,"responseStatus":"accepted"},{"email":"me@x.com","self":true,"responseStatus":"needsAction"}]}`)
	}))
	defer srv.Close()
	c, _ := NewClient(Options{Tokens: StaticSource("t"), BaseURL: map[API]string{Calendar: srv.URL}})
	if _, err := c.RespondEvent(t.Context(), "primary", "e1", "", "declined", "못 가요", "all"); err != nil {
		t.Fatal(err)
	}
	if strings.Join(methods, ",") != "GET,PATCH" {
		t.Fatalf("methods: %v", methods)
	}
	att := patched["attendees"].([]any)
	if att[0].(map[string]any)["responseStatus"] != "accepted" || att[1].(map[string]any)["responseStatus"] != "declined" || att[1].(map[string]any)["comment"] != "못 가요" {
		t.Fatalf("내 칸만 바뀌어야 한다: %v", att)
	}
	if _, err := c.RespondEvent(t.Context(), "primary", "e1", "", "maybe", "", ""); err == nil {
		t.Fatal("잘못된 응답 값은 오류")
	}
}

func TestDrive(t *testing.T) {
	c, r := newTest(t, 200, `{"files":[{"id":"f1","name":"a.txt","size":"12"}],"nextPageToken":"p"}`)
	fl, err := c.ListFiles(t.Context(), FileListOpts{Q: "name contains 'a'", PageSize: 10, AllDrives: true})
	if err != nil || len(fl.Files) != 1 || fl.NextPageToken != "p" || r.path != "/drive/files" {
		t.Fatalf("list: %v %+v", err, r)
	}
	for _, want := range []string{"q=name+contains", "corpora=allDrives", "supportsAllDrives=true", "pageSize=10"} {
		if !strings.Contains(r.rawQuery, want) {
			t.Errorf("%s 없음: %s", want, r.rawQuery)
		}
	}

	if _, err := c.CreateFolder(t.Context(), "폴더", "root1"); err != nil {
		t.Fatal(err)
	}
	if b := mustJSON(t, r.body); b["mimeType"] != MimeFolder || b["parents"].([]any)[0] != "root1" {
		t.Fatalf("folder: %s", r.body)
	}

	_, err = c.UploadFile(t.Context(), "up.txt", "text/plain", []string{"p1"}, strings.NewReader("내용"))
	if err != nil || r.method != "POST" || r.path != "/drive-upload/files" || !strings.Contains(r.rawQuery, "uploadType=multipart") || !strings.HasPrefix(r.ctype, "multipart/related; boundary=") {
		t.Fatalf("upload: %v %+v", err, r)
	}
	if !strings.Contains(string(r.body), `"name":"up.txt"`) || !strings.Contains(string(r.body), "내용") {
		t.Fatalf("upload body: %s", r.body)
	}

	tr := true
	if _, err := c.UpdateFile(t.Context(), "f1", FileUpdate{Trashed: &tr}, []string{"new"}, []string{"old"}); err != nil {
		t.Fatal(err)
	}
	if r.method != "PATCH" || !strings.Contains(r.rawQuery, "addParents=new") || !strings.Contains(r.rawQuery, "removeParents=old") || mustJSON(t, r.body)["trashed"] != true {
		t.Fatalf("update: %+v %s", r, r.body)
	}
	if _, err := c.UntrashFile(t.Context(), "f1"); err != nil || mustJSON(t, r.body)["trashed"] != false {
		t.Fatalf("untrash: %v %s", err, r.body)
	}
	if _, err := c.CopyFile(t.Context(), "f1", "복사본", ""); err != nil || r.path != "/drive/files/f1/copy" {
		t.Fatalf("copy: %v %+v", err, r)
	}
}

func TestDriveDownloadPermissions(t *testing.T) {
	c, r := newTest(t, 200, `파일 내용`)
	rc, err := c.Download(t.Context(), "f1")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(rc)
	rc.Close()
	if string(b) != "파일 내용" || !strings.Contains(r.rawQuery, "alt=media") || r.path != "/drive/files/f1" {
		t.Fatalf("download: %q %+v", b, r)
	}
	rc, err = c.Export(t.Context(), "doc1", "application/pdf")
	if err != nil || r.path != "/drive/files/doc1/export" || !strings.Contains(r.rawQuery, "mimeType=application%2Fpdf") {
		t.Fatalf("export: %v %+v", err, r)
	}
	rc.Close()

	c, r = newTest(t, 404, `{"error":{"code":404,"message":"File not found","errors":[{"reason":"notFound"}]}}`)
	if _, err := c.Download(t.Context(), "nope"); KindOf(err) != KindNotFound {
		t.Fatalf("download 404: %v", err)
	}

	c, r = newTest(t, 200, `{"id":"perm1","type":"user","role":"reader"}`)
	if _, err := c.CreatePermission(t.Context(), "f1", Permission{Type: "user", Role: "reader", EmailAddress: "x@y.com"}, ShareOpts{}); err != nil {
		t.Fatal(err)
	}
	if r.path != "/drive/files/f1/permissions" || !strings.Contains(r.rawQuery, "sendNotificationEmail=false") {
		t.Fatalf("share: %+v", r)
	}
	if _, err := c.CreatePermission(t.Context(), "f1", Permission{Type: "anyone"}, ShareOpts{}); err == nil {
		t.Fatal("role 없는 공유는 오류")
	}
	if _, err := c.UpdatePermission(t.Context(), "f1", "perm1", "writer"); err != nil || r.method != "PATCH" || r.path != "/drive/files/f1/permissions/perm1" {
		t.Fatalf("perm update: %v %+v", err, r)
	}
	if _, err := c.About(t.Context()); err != nil || r.path != "/drive/about" {
		t.Fatalf("about: %v %+v", err, r)
	}
}

func TestChat(t *testing.T) {
	c, r := newTest(t, 200, `{"spaces":[{"name":"spaces/AAA","displayName":"팀","spaceType":"SPACE"}]}`)
	sl, err := c.ListSpaces(t.Context(), ChatListOpts{Filter: `spaceType = "SPACE"`, PageSize: 20})
	if err != nil || len(sl.Spaces) != 1 || r.path != "/chat/spaces" {
		t.Fatalf("spaces: %v %+v", err, r)
	}
	if _, err := c.GetSpace(t.Context(), "AAA"); err != nil || r.path != "/chat/spaces/AAA" {
		t.Fatalf("space: %v %+v", err, r)
	}
	if _, err := c.GetSpace(t.Context(), "spaces/../x"); err == nil {
		t.Fatal("경로를 벗어나는 스페이스 이름은 거부")
	}
	if _, err := c.CreateSpace(t.Context(), "새 방"); err != nil || mustJSON(t, r.body)["spaceType"] != "SPACE" {
		t.Fatalf("create space: %v %s", err, r.body)
	}
	if _, _, err := c.ListMembers(t.Context(), "spaces/AAA", ChatListOpts{}); err != nil || r.path != "/chat/spaces/AAA/members" {
		t.Fatalf("members: %v %+v", err, r)
	}
	if _, err := c.ListChatMessages(t.Context(), "spaces/AAA", ChatListOpts{OrderBy: "createTime desc"}); err != nil || r.path != "/chat/spaces/AAA/messages" {
		t.Fatalf("messages: %v %+v", err, r)
	}
	if _, err := c.GetChatMessage(t.Context(), "spaces/AAA/messages/BBB.CCC"); err != nil || r.path != "/chat/spaces/AAA/messages/BBB.CCC" {
		t.Fatalf("message: %v %+v", err, r)
	}
	if _, err := c.CreateChatMessage(t.Context(), "spaces/AAA", "안녕", "spaces/AAA/threads/T1", ""); err != nil {
		t.Fatal(err)
	}
	if b := mustJSON(t, r.body); r.method != "POST" || b["text"] != "안녕" || b["thread"].(map[string]any)["name"] != "spaces/AAA/threads/T1" || !strings.Contains(r.rawQuery, "messageReplyOption") {
		t.Fatalf("send: %+v %s", r, r.body)
	}
	if _, err := c.CreateChatMessage(t.Context(), "spaces/AAA", "", "", ""); err == nil {
		t.Fatal("빈 본문은 오류")
	}
	if _, err := c.UpdateChatMessage(t.Context(), "spaces/AAA/messages/BBB", "수정"); err != nil || r.method != "PATCH" || r.rawQuery != "updateMask=text" {
		t.Fatalf("update: %v %+v", err, r)
	}
}

func TestKeep(t *testing.T) {
	c, r := newTest(t, 200, `{"notes":[{"name":"notes/N1","title":"장보기"}]}`)
	nl, err := c.ListNotes(t.Context(), "trashed = false", 10, "")
	if err != nil || len(nl.Notes) != 1 || r.path != "/keep/notes" || !strings.Contains(r.rawQuery, "filter=trashed") {
		t.Fatalf("notes: %v %+v", err, r)
	}
	if _, err := c.GetNote(t.Context(), "N1"); err != nil || r.path != "/keep/notes/N1" {
		t.Fatalf("note: %v %+v", err, r)
	}
	if _, err := c.CreateNote(t.Context(), "할 일", "", []string{"우유", "달걀"}); err != nil {
		t.Fatal(err)
	}
	items := mustJSON(t, r.body)["body"].(map[string]any)["list"].(map[string]any)["listItems"].([]any)
	if r.method != "POST" || len(items) != 2 {
		t.Fatalf("create list: %s", r.body)
	}
	if _, err := c.CreateNote(t.Context(), "메모", "내용", nil); err != nil || mustJSON(t, r.body)["body"].(map[string]any)["text"] == nil {
		t.Fatalf("create text: %v %s", err, r.body)
	}
	if _, err := c.CreateNote(t.Context(), "x", "a", []string{"b"}); err == nil {
		t.Fatal("본문과 체크리스트를 함께 쓰면 오류")
	}
	rc, err := c.DownloadAttachment(t.Context(), "notes/N1/attachments/A1", "image/png")
	if err != nil || r.path != "/keep/notes/N1/attachments/A1" || !strings.Contains(r.rawQuery, "alt=media") {
		t.Fatalf("attachment: %v %+v", err, r)
	}
	rc.Close()
	if _, err := c.DownloadAttachment(t.Context(), "notes/N1/../x", ""); err == nil {
		t.Fatal("잘못된 첨부 이름은 거부")
	}
}

func TestScopes(t *testing.T) {
	s, err := ScopesFor(map[Service]Level{SvcGmail: LevelReadonly, SvcDrive: LevelFile, SvcChat: LevelWrite})
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(s, " ")
	for _, want := range []string{"gmail.readonly", "drive.file", "chat.messages", "chat.spaces", "chat.memberships"} {
		if !strings.Contains(joined, want) {
			t.Errorf("%s 없음: %v", want, s)
		}
	}
	if strings.Contains(joined, "gmail.modify") || strings.Contains(joined, "auth/drive ") {
		t.Errorf("요청하지 않은 범위가 있다: %v", s)
	}
	if _, err := ScopesFor(map[Service]Level{SvcKeep: LevelCompose}); err == nil {
		t.Error("없는 수준은 오류")
	}
	if _, err := ScopesFor(nil); err == nil {
		t.Error("빈 프로필은 오류")
	}
	full, err := ScopesFor(DefaultProfile())
	if err != nil || len(full) < 5 {
		t.Fatalf("default: %v %v", err, full)
	}
}

func TestOAuthFlow(t *testing.T) {
	var form map[string][]string
	n := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n++
		r.ParseForm()
		form = r.PostForm
		w.Header().Set("Content-Type", "application/json")
		switch r.PostForm.Get("grant_type") {
		case "authorization_code":
			io.WriteString(w, `{"access_token":"a1","refresh_token":"r1","expires_in":3600,"token_type":"Bearer"}`)
		case "refresh_token":
			if r.PostForm.Get("refresh_token") == "bad" {
				w.WriteHeader(400)
				io.WriteString(w, `{"error":"invalid_grant","error_description":"Token has been expired or revoked."}`)
				return
			}
			io.WriteString(w, `{"access_token":"a2","expires_in":3600}`)
		}
	}))
	defer srv.Close()
	cfg := OAuthConfig{ClientID: "cid", ClientSecret: "sec", TokenURL: srv.URL, Scopes: []string{"s1", "s2"}}

	ver, ch, err := NewPKCE()
	if err != nil || len(ver) < 43 || ch == "" || ch == ver {
		t.Fatalf("pkce: %v %q %q", err, ver, ch)
	}
	u := cfg.AuthCodeURL("http://127.0.0.1:1234", "st", ch)
	for _, want := range []string{"client_id=cid", "code_challenge_method=S256", "access_type=offline", "state=st", "scope=s1+s2"} {
		if !strings.Contains(u, want) {
			t.Errorf("%s 없음: %s", want, u)
		}
	}

	tok, err := cfg.Exchange(t.Context(), nil, "http://127.0.0.1:1234", "code", ver)
	if err != nil || tok.RefreshToken != "r1" || tok.AccessToken != "a1" || form["code_verifier"][0] != ver || form["client_secret"][0] != "sec" {
		t.Fatalf("exchange: %v %+v %v", err, tok, form)
	}

	src := &RefreshSource{Config: cfg, RefreshToken: "r1"}
	for i := 0; i < 3; i++ {
		tk, err := src.Token(t.Context())
		if err != nil || tk.AccessToken != "a2" {
			t.Fatalf("refresh: %v %+v", err, tk)
		}
	}
	if n != 2 {
		t.Errorf("액세스 토큰을 캐시해야 한다: 토큰 요청 %d번", n)
	}

	_, err = (&RefreshSource{Config: cfg, RefreshToken: "bad"}).Token(t.Context())
	var te *TokenError
	if !errors.As(err, &te) || te.Code != "invalid_grant" || KindOf(err) != KindAuth {
		t.Fatalf("invalid_grant: %v", err)
	}
	if _, err := (&RefreshSource{Config: cfg}).Token(context.Background()); !errors.Is(err, ErrNoToken) {
		t.Fatalf("no token: %v", err)
	}
}

func TestClientFromJSON(t *testing.T) {
	id, sec, err := ClientFromJSON([]byte(`{"installed":{"client_id":"i","client_secret":"s"}}`))
	if err != nil || id != "i" || sec != "s" {
		t.Fatalf("installed: %v %s %s", err, id, sec)
	}
	if id, _, err := ClientFromJSON([]byte(`{"web":{"client_id":"w"}}`)); err != nil || id != "w" {
		t.Fatalf("web: %v %s", err, id)
	}
	if _, _, err := ClientFromJSON([]byte(`{}`)); err == nil {
		t.Fatal("client_id 없으면 오류")
	}
}
