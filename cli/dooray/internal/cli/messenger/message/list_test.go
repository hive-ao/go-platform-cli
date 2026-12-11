// @author Seok Kyun. Choi.
// @since 2026-12-11
package message

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
)

const body = `{"header":{"isSuccessful":true,"resultCode":0,"resultMessage":""},"hasMore":true,"result":[
{"id":"m2","seq":2,"type":"NORMAL","flags":"MODIFIED","sender":{"type":"member","member":{"organizationMemberId":"u1"}},
 "sentAt":"2026-12-11T10:00:00+09:00","text":"hi [@kim](dooray://1/members/99 \"member\")\nsecond line",
 "thread":{"channelId":"th1","lastUpdatedAt":1,"totalCount":"3"}},
{"id":"m1","seq":1,"type":"NORMAL","flags":"NORMAL","sender":{"type":"member","member":{"organizationMemberId":"u2"}},
 "sentAt":"2026-12-11T09:00:00+09:00","text":"old"}]}`

// newServer records the last request and replies with body.
func newServer(t *testing.T, got *http.Request) *dooray.Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*got = *r
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return dooray.New(srv.URL, "tok")
}

func TestFetchMessagesDefault(t *testing.T) {
	var req http.Request
	client := newServer(t, &req)

	res, hasMore, err := fetchMessages(client, listOptions{ChannelID: "c1", Size: 20})
	if err != nil {
		t.Fatal(err)
	}
	if req.URL.Path != "/messenger/v1/channels/c1/logs" || req.URL.Query().Get("size") != "20" {
		t.Errorf("request = %s", req.URL)
	}
	if req.URL.Query().Get("logId") != "" || req.URL.Query().Get("direction") != "" {
		t.Errorf("unexpected cursor in %s", req.URL)
	}
	if !hasMore || len(res) != 2 {
		t.Fatalf("hasMore=%v len=%d", hasMore, len(res))
	}
	m := res[0]
	if m.ID != "m2" || !m.Edited || m.SenderMemberID != "u1" || m.ThreadChannelID != "th1" || m.ThreadCount != 3 {
		t.Errorf("item = %+v", m)
	}
	if len(m.MentionedIDs) != 1 || m.MentionedIDs[0] != "99" {
		t.Errorf("mentions = %v", m.MentionedIDs)
	}
	if rows := res.Rows(); strings.Contains(rows[0][4], "\n") {
		t.Errorf("table text not folded: %q", rows[0][4])
	}
}

func TestFetchMessagesCursors(t *testing.T) {
	var req http.Request
	client := newServer(t, &req)

	if _, _, err := fetchMessages(client, listOptions{ChannelID: "c1", Size: 5, Before: "m9"}); err != nil {
		t.Fatal(err)
	}
	if q := req.URL.Query(); q.Get("logId") != "m9" || q.Get("direction") != "" {
		t.Errorf("before query = %s", req.URL.RawQuery)
	}

	if _, _, err := fetchMessages(client, listOptions{ChannelID: "c1", Size: 5, After: "m1"}); err != nil {
		t.Fatal(err)
	}
	if q := req.URL.Query(); q.Get("logId") != "m1" || !strings.EqualFold(q.Get("direction"), "next") {
		t.Errorf("after query = %s", req.URL.RawQuery)
	}
}

func TestFetchMessagesSince(t *testing.T) {
	var req http.Request
	client := newServer(t, &req)

	res, _, err := fetchMessages(client, listOptions{ChannelID: "c1", Size: 10, Since: "2026-12-11T09:30:00+09:00"})
	if err != nil {
		t.Fatal(err)
	}
	if len(res) != 1 || res[0].ID != "m2" {
		t.Errorf("since result = %+v", res)
	}
}

func TestFetchMessagesInvalid(t *testing.T) {
	client := dooray.New("http://127.0.0.1:0", "tok")
	for name, o := range map[string]listOptions{
		"no channel":   {Size: 5},
		"both cursors": {ChannelID: "c", Before: "a", After: "b"},
		"since+cursor": {ChannelID: "c", Since: "2026-12-11T09:00:00Z", Before: "a"},
		"bad since":    {ChannelID: "c", Since: "yesterday"},
	} {
		if _, _, err := fetchMessages(client, o); err == nil {
			t.Errorf("%s: want error", name)
		}
	}
}

func TestNewCommandFlags(t *testing.T) {
	cmd := NewCommand()
	list, _, err := cmd.Find([]string{"list"})
	if err != nil || list.Name() != "list" {
		t.Fatalf("list subcommand: %v", err)
	}
	for _, f := range []string{"size", "before", "after", "since"} {
		if list.Flags().Lookup(f) == nil {
			t.Errorf("flag %s missing", f)
		}
	}
}
