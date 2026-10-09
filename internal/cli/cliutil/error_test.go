// @author Seok Kyun. Choi.
// @since 2026-10-09
package cliutil

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"golang.org/x/oauth2"

	"github.com/hive-ao/go-integrations-sdk/pkg/youtube"
)

func TestClassify(t *testing.T) {
	cases := []struct {
		name string
		err  error
		code string
		exit int
	}{
		{"no token", &AuthError{Err: youtube.ErrNoToken}, CodeAuth, 2},
		{"no token raw", fmt.Errorf("wrap: %w", youtube.ErrNoToken), CodeAuth, 2},
		{"revoked", &youtube.APIError{StatusCode: 401, Reason: "invalid_grant"}, CodeAuth, 2},
		{"oauth retrieve", &oauth2.RetrieveError{ErrorCode: "invalid_grant"}, CodeAuth, 2},
		{"quota 403", &youtube.APIError{StatusCode: 403, Reason: "quotaExceeded"}, CodeQuota, 5},
		{"forbidden", &youtube.APIError{StatusCode: 403, Reason: "forbidden"}, CodeForbidden, 7},
		{"not found", &youtube.APIError{StatusCode: 404, Reason: "videoNotFound"}, CodeNotFound, 4},
		{"bad request", &youtube.APIError{StatusCode: 400}, CodeInvalidArgument, 3},
		{"arg", &ArgError{Err: errors.New("x")}, CodeInvalidArgument, 3},
		{"deadline", context.DeadlineExceeded, CodeTimeout, 6},
		{"other", errors.New("boom"), CodeError, 1},
	}
	for _, c := range cases {
		code, exit := classify(c.err)
		if code != c.code || exit != c.exit {
			t.Errorf("%s: got %s/%d, want %s/%d", c.name, code, exit, c.code, c.exit)
		}
	}
}

func TestPrintAgentErrorAddsLoginHintOnlyForAuth(t *testing.T) {
	var buf bytes.Buffer
	PrintAgentError(&buf, &AuthError{Err: youtube.ErrNoToken})
	var env struct {
		Status string
		Error  struct{ Code, Message string }
	}
	if err := json.Unmarshal(buf.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if env.Status != "error" || env.Error.Code != "auth" || !strings.Contains(env.Error.Message, "youtube-cli auth login") {
		t.Fatalf("auth envelope: %+v", env)
	}

	buf.Reset()
	PrintAgentError(&buf, errors.New("boom"))
	if strings.Contains(buf.String(), "auth login") {
		t.Fatalf("hint leaked into non-auth error: %s", buf.String())
	}
}
