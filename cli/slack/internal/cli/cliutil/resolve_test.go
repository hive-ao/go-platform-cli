// @author Seok Kyun. Choi.
// @since 2026-11-05
package cliutil

import (
	"errors"
	"strings"
	"testing"
	"time"

	api "github.com/hive-ao/go-integrations-sdk/pkg/slack"
)

type fakeClient struct {
	channels []api.Channel
	users    map[string]api.User
	calls    int
}

func (f *fakeClient) ListChannels([]string) ([]api.Channel, error) { return f.channels, nil }
func (f *fakeClient) GetUser(id string) (*api.User, error) {
	f.calls++
	u, ok := f.users[id]
	if !ok {
		return nil, errors.New("user_not_found")
	}
	return &u, nil
}

func TestResolveChannel(t *testing.T) {
	c := &fakeClient{channels: []api.Channel{{ID: "C111111111", Name: "dev-team"}, {ID: "C222222222", Name: "dev"}}}
	for _, tc := range []struct{ arg, want string }{
		{"C0ABCDEFGH", "C0ABCDEFGH"}, {"dev", "C222222222"}, {"#dev-team", "C111111111"},
	} {
		got, err := ResolveChannel(c, tc.arg)
		if err != nil || got != tc.want {
			t.Errorf("%s: got %q, %v", tc.arg, got, err)
		}
	}
	_, err := ResolveChannel(c, "#tea")
	if !errors.Is(err, api.ErrChannelNotFound) || !strings.Contains(err.Error(), "dev-team") {
		t.Errorf("want not-found with candidate, got %v", err)
	}
}

func TestHintNotInChannel(t *testing.T) {
	if got := HintNotInChannel(errors.New("not_in_channel")); !strings.Contains(got.Error(), "초대") {
		t.Errorf("got %v", got)
	}
	e := errors.New("other")
	if HintNotInChannel(e) != e {
		t.Error("other errors must pass through")
	}
}

func TestNameCache(t *testing.T) {
	c := &fakeClient{users: map[string]api.User{"U1": {ID: "U1", Name: "a", RealName: "Alice"}}}
	n := NewNameCache(c)
	got := n.ReplaceMentions("hi <@U1> and <@U1|a> and <@U9>")
	if got != "hi @Alice and @Alice and @U9" {
		t.Errorf("got %q", got)
	}
	if c.calls != 2 { // U1 once, U9 once
		t.Errorf("calls = %d", c.calls)
	}
}

func TestParseTimeSpec(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	for in, want := range map[string]string{
		"": "", "1699999999.000100": "1699999999.000100", "2h": "1699992800.000000",
		"2023-11-14T22:13:20Z": "1700000000.000000",
	} {
		got, err := ParseTimeSpec(in, now)
		if err != nil || got != want {
			t.Errorf("%q: got %q, %v", in, got, err)
		}
	}
	if _, err := ParseTimeSpec("yesterday", now); err == nil {
		t.Error("want error")
	}
}

func TestTruncate(t *testing.T) {
	if s, cut := Truncate("가나다라마", 3); s != "가나다…" || !cut {
		t.Errorf("got %q %v", s, cut)
	}
	if s, cut := Truncate("abc", 0); s != "abc" || cut {
		t.Errorf("got %q %v", s, cut)
	}
}
