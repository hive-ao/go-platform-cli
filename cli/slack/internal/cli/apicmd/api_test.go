package apicmd

import (
	"testing"

	"github.com/hive-ao/go-platform-cli/pkg/guard"
	"github.com/hive-ao/go-platform-cli/pkg/rawapi"
)

func TestIsRead(t *testing.T) {
	for _, n := range []string{"auth.test", "conversations.history", "conversations.replies", "conversations.list", "users.info", "users.lookupByEmail", "users.profile.get", "search.messages", "conversations.members"} {
		if !IsRead(n) {
			t.Errorf("%s should be read", n)
		}
	}
	for _, n := range []string{"chat.postMessage", "chat.update", "chat.delete", "conversations.create", "conversations.invite", "list", "files.upload", "users.setPresence"} {
		if IsRead(n) {
			t.Errorf("%s should not be read", n)
		}
	}
}

func TestValidName(t *testing.T) {
	for _, n := range []string{"chat.postMessage/../x", "conversations.list?x", "auth", "a..b", "users.list ", " users.list", ".list", "users.list.", "users/list"} {
		if ValidName(n) || IsRead(n) {
			t.Errorf("%q should be rejected", n)
		}
	}
	for _, n := range []string{"conversations.history", "users.profile.get", "admin.users_x.list"} {
		if !ValidName(n) {
			t.Errorf("%q should be valid", n)
		}
	}
}

func TestGate(t *testing.T) {
	defer guard.SetPathForTest(t.TempDir() + "/none.yaml")()
	if err := policy.CheckName("conversations.history", IsRead); err != nil {
		t.Errorf("read: %v", err)
	}
	if err := policy.CheckName("chat.postMessage", IsRead); err == nil || !rawapi.IsBlocked(err) {
		t.Errorf("write should be blocked: %v", err)
	}
}

func TestParseFields(t *testing.T) {
	v, err := parseFields([]string{"channel=C1", "limit=5"})
	if err != nil || v.Get("channel") != "C1" || v.Get("limit") != "5" {
		t.Fatalf("%v %v", v, err)
	}
	if _, err := parseFields([]string{"bad"}); err == nil {
		t.Error("want error")
	}
}
