package cliutil

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/hive-ao/go-platform-cli/cli/google/internal/config"
	"github.com/hive-ao/go-platform-cli/pkg/google"
	"github.com/hive-ao/go-platform-cli/pkg/guard"
)

func TestClassify(t *testing.T) {
	cases := []struct {
		name string
		err  error
		code string
		exit int
	}{
		{"auth", &AuthError{Err: errors.New("x")}, CodeAuth, 2},
		{"no token", google.ErrNoToken, CodeAuth, 2},
		{"invalid_grant", &google.TokenError{Status: 400, Code: "invalid_grant"}, CodeAuth, 2},
		{"401", &google.APIError{StatusCode: 401}, CodeAuth, 2},
		{"quota", &google.APIError{StatusCode: 429}, CodeQuota, 5},
		{"forbidden", &google.APIError{API: google.Drive, StatusCode: 403}, CodeForbidden, 7},
		{"not found", &google.APIError{StatusCode: 404}, CodeNotFound, 4},
		{"bad request", &google.APIError{StatusCode: 400}, CodeInvalidArgument, 3},
		{"arg", Args("x"), CodeInvalidArgument, 3},
		{"account", &AccountError{Err: &google.APIError{API: google.Keep, StatusCode: 403}}, CodeAccount, 7},
		{"guard", &guard.NotAllowedError{Bin: BinName, Op: "gmail send"}, CodeNotAllowed, 8},
		{"guard unreadable", &NotAllowedError{Err: errors.New("allow.yaml")}, CodeNotAllowed, 8},
		{"deadline", context.DeadlineExceeded, CodeTimeout, 6},
		{"other", errors.New("boom"), CodeError, 1},
	}
	for _, c := range cases {
		code, exit := classify(c.err)
		if code != c.code || exit != c.exit {
			t.Errorf("%s: %s/%d, want %s/%d", c.name, code, exit, c.code, c.exit)
		}
	}
}

func TestWrapAPIOnlyForWorkspaceAPIs(t *testing.T) {
	chat := &google.APIError{API: google.Chat, StatusCode: 403, Status: "PERMISSION_DENIED", Message: "denied"}
	w := WrapAPI(chat)
	var ae *AccountError
	if !errors.As(w, &ae) || !strings.Contains(w.Error(), "워크스페이스") || !errors.As(w, new(*google.APIError)) {
		t.Fatalf("챗 403은 계정 종류 안내를 달고 원 오류를 보존해야 한다: %v", w)
	}
	drive := &google.APIError{API: google.Drive, StatusCode: 403}
	if WrapAPI(drive) != error(drive) {
		t.Fatal("드라이브 오류는 그대로여야 한다")
	}
}

func TestAgentErrorEnvelope(t *testing.T) {
	var buf bytes.Buffer
	PrintAgentError(&buf, &AuthError{Err: errors.New("no login")})
	var env struct {
		Status string
		Error  struct{ Code, Message string }
	}
	if err := json.Unmarshal(buf.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if env.Status != "error" || env.Error.Code != "auth" || !strings.Contains(env.Error.Message, "google-cli auth login") {
		t.Fatalf("auth: %+v", env)
	}
	buf.Reset()
	PrintAgentError(&buf, errors.New("boom"))
	if strings.Contains(buf.String(), "auth login") {
		t.Fatalf("로그인 안내가 인증 오류가 아닌 곳에 샜다: %s", buf.String())
	}
}

func TestWriteResultShapes(t *testing.T) {
	list := List("files", []map[string]string{{"id": "a"}}, []string{"ID"}, [][]string{{"a"}})
	var buf bytes.Buffer
	if err := WriteResult(&buf, &config.Config{Agent: config.Agent{Enabled: true}}, list, &Meta{Total: 1}); err != nil {
		t.Fatal(err)
	}
	var env struct {
		Status string
		Data   map[string][]map[string]string
		Meta   Meta
	}
	if err := json.Unmarshal(buf.Bytes(), &env); err != nil || env.Status != "success" || env.Data["files"][0]["id"] != "a" || env.Meta.Total != 1 {
		t.Fatalf("agent: %v %s", err, buf.String())
	}
	buf.Reset()
	_ = WriteResult(&buf, &config.Config{Output: config.Output{Format: "human"}}, list, nil)
	if !strings.HasPrefix(buf.String(), "ID") {
		t.Fatalf("human: %q", buf.String())
	}
	if got := Cell("가나다라마바사", 4); got != "가나다…" {
		t.Fatalf("cell: %q", got)
	}
}
