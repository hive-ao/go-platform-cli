// @author Seok Kyun. Choi.
// @since 2026-12-11
package comment

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
	"github.com/hive-ao/go-platform-cli/pkg/guard"
)

func TestDeleteGuardedWithoutAllowFile(t *testing.T) {
	defer guard.SetPathForTest(filepath.Join(t.TempDir(), "none.yaml"))()
	called := false
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true }))
	defer srv.Close()

	cmd := newDeleteCmd()
	cmd.SetArgs([]string{"1", "2", "--host", srv.URL})
	cmd.Flags().String("host", "", "")
	err := cmd.Execute()
	if !guard.IsNotAllowed(err) {
		t.Fatalf("가드 거절이어야 한다: %v", err)
	}
	if called {
		t.Fatal("거절됐는데 API를 불렀다")
	}
}

func TestDeleteGuardOpensWithEntry(t *testing.T) {
	path := filepath.Join(t.TempDir(), "allow.yaml")
	os.WriteFile(path, []byte("dooray-cli:\n  - post comment delete\n"), 0o600)
	defer guard.SetPathForTest(path)()
	// 루트 없이 단독 실행하면 CommandPath가 "delete"라 열리지 않는다 — 경로 계산만 확인한다.
	if got := guard.Op("dooray-cli post comment delete"); got != "post comment delete" {
		t.Fatalf("op = %q", got)
	}
	if err := guard.Check("dooray-cli", "post comment delete", "x"); err != nil {
		t.Fatal(err)
	}
}

func TestDeleteComment(t *testing.T) {
	var method, path, auth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method, path, auth = r.Method, r.URL.Path, r.Header.Get("Authorization")
		w.Write([]byte(`{"header":{"isSuccessful":true,"resultCode":0}}`))
	}))
	defer srv.Close()
	if err := deleteComment(srv.URL, "tok", "P", "T", "L"); err != nil {
		t.Fatal(err)
	}
	if method != "DELETE" || path != "/project/v1/projects/P/posts/T/logs/L" || auth != "dooray-api tok" {
		t.Fatalf("%s %s %s", method, path, auth)
	}
}

func TestDeleteCommentAPIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(404)
	}))
	defer srv.Close()
	err := deleteComment(srv.URL, "tok", "P", "T", "L")
	var api *dooray.APIError
	if !errors.As(err, &api) || api.StatusCode != 404 {
		t.Fatalf("err = %v", err)
	}
}

func TestLogIDPattern(t *testing.T) {
	for _, ok := range []string{"4484997260246095613", "1"} {
		if !logIDPattern.MatchString(ok) {
			t.Errorf("%q는 통과해야 한다", ok)
		}
	}
	for _, bad := range []string{"", "abc", "12/34", "../1", "12 3", "1\n2", "-1"} {
		if logIDPattern.MatchString(bad) {
			t.Errorf("%q는 거절돼야 한다", bad)
		}
	}
}
