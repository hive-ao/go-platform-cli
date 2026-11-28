package cli

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// fakePRMerge serves a PR #5 (open, head abc) and records requests. patchStatus
// is the status returned for the base ref update.
func fakePRMerge(t *testing.T, patchStatus int) (*httptest.Server, *[]hit) {
	t.Helper()
	var hits []hit
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := strings.TrimPrefix(r.URL.Path, "/api/v3")
		hits = append(hits, hit{r.Method, p})
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == "GET" && p == "/repos/o/r/pulls/5":
			_, _ = w.Write([]byte(`{"number":5,"state":"open","merged":false,"head":{"sha":"abc","ref":"feat","repo":{"full_name":"o/r"}},"base":{"ref":"main"}}`))
		case r.Method == "GET" && p == "/repos/o/r/pulls/6":
			_, _ = w.Write([]byte(`{"number":6,"state":"open","merged":false,"head":{"sha":"def","ref":"feat","repo":{"full_name":"fork/r"}},"base":{"ref":"main"}}`))
		case r.Method == "DELETE" && p == "/repos/o/r/git/refs/heads/feat":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == "PATCH" && p == "/repos/o/r/git/refs/heads/main":
			w.WriteHeader(patchStatus)
			if patchStatus == http.StatusOK {
				_, _ = w.Write([]byte(`{"ref":"refs/heads/main","object":{"sha":"abc"}}`))
			} else {
				_, _ = w.Write([]byte(`{"message":"Update is not a fast forward"}`))
			}
		case r.Method == "PUT" && p == "/repos/o/r/pulls/5/merge":
			_, _ = w.Write([]byte(`{"merged":true,"sha":"m1","message":"Pull Request successfully merged"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv, &hits
}

func count(hits []hit, method, path string) int {
	n := 0
	for _, h := range hits {
		if h.Method == method && h.Path == path {
			n++
		}
	}
	return n
}

func TestPRMergeDefaultFastForwardsWithoutAllowList(t *testing.T) {
	srv, hits := fakePRMerge(t, http.StatusOK)
	out, err := runRoot(t, srv.URL, "pr", "merge", "5", "--yes")
	if err != nil {
		t.Fatalf("Execute() error = %v\n%s", err, out)
	}
	if count(*hits, "PATCH", "/repos/o/r/git/refs/heads/main") != 1 || count(*hits, "PUT", "/repos/o/r/pulls/5/merge") != 0 {
		t.Errorf("ref 갱신 1회·병합 API 0회를 기대: %+v", *hits)
	}
	if !strings.Contains(out, "abc") {
		t.Errorf("결과에 head SHA가 없다: %s", out)
	}
}

func TestPRMergeNotFastForwardFailsWithHint(t *testing.T) {
	srv, _ := fakePRMerge(t, http.StatusUnprocessableEntity)
	_, err := runRoot(t, srv.URL, "pr", "merge", "5", "--yes")
	if err == nil || !strings.Contains(err.Error(), "리베이스") || !strings.Contains(err.Error(), "--merge-method") {
		t.Fatalf("리베이스 안내와 --merge-method 안내를 기대, got %v", err)
	}
}

func TestPRMergeFastForwardRejectsCommitMessage(t *testing.T) {
	srv, hits := fakePRMerge(t, http.StatusOK)
	_, err := runRoot(t, srv.URL, "pr", "merge", "5", "--yes", "--commit-title", "x")
	if err == nil || !strings.Contains(err.Error(), "--commit-title") {
		t.Fatalf("--commit-title 거부를 기대, got %v", err)
	}
	if len(*hits) != 0 {
		t.Errorf("요청이 나갔다: %+v", *hits)
	}
}

func TestPRMergeSquashStillUsesMergeAPI(t *testing.T) {
	srv, hits := fakePRMerge(t, http.StatusOK)
	if out, err := runRoot(t, srv.URL, "pr", "merge", "5", "--yes", "--merge-method", "squash"); err != nil {
		t.Fatalf("Execute() error = %v\n%s", err, out)
	}
	if count(*hits, "PUT", "/repos/o/r/pulls/5/merge") != 1 || count(*hits, "PATCH", "/repos/o/r/git/refs/heads/main") != 0 {
		t.Errorf("병합 API 1회·ref 갱신 0회를 기대: %+v", *hits)
	}
}

func TestPRMergeFastForwardHeadSHAMismatch(t *testing.T) {
	srv, hits := fakePRMerge(t, http.StatusOK)
	_, err := runRoot(t, srv.URL, "pr", "merge", "5", "--yes", "--sha", "zzz")
	if err == nil {
		t.Fatal("head SHA 불일치는 실패해야 한다")
	}
	if count(*hits, "PATCH", "/repos/o/r/git/refs/heads/main") != 0 {
		t.Errorf("실패했는데 ref가 갱신됐다: %+v", *hits)
	}
}

func TestPRMergeDeleteBranchAfterFastForward(t *testing.T) {
	srv, hits := fakePRMerge(t, http.StatusOK)
	out, err := runRoot(t, srv.URL, "pr", "merge", "5", "--yes", "--delete-branch")
	if err != nil {
		t.Fatalf("Execute() error = %v\n%s", err, out)
	}
	if count(*hits, "PATCH", "/repos/o/r/git/refs/heads/main") != 1 || count(*hits, "DELETE", "/repos/o/r/git/refs/heads/feat") != 1 {
		t.Errorf("ref 갱신 1회·head 브랜치 삭제 1회를 기대: %+v", *hits)
	}
	if !strings.Contains(out, "feat") {
		t.Errorf("결과에 지운 브랜치가 없다: %s", out)
	}
}

func TestPRMergeDeleteBranchAfterSquash(t *testing.T) {
	srv, hits := fakePRMerge(t, http.StatusOK)
	if out, err := runRoot(t, srv.URL, "pr", "merge", "5", "--yes", "--merge-method", "squash", "--delete-branch"); err != nil {
		t.Fatalf("Execute() error = %v\n%s", err, out)
	}
	if count(*hits, "PUT", "/repos/o/r/pulls/5/merge") != 1 || count(*hits, "DELETE", "/repos/o/r/git/refs/heads/feat") != 1 {
		t.Errorf("병합 API 1회·head 브랜치 삭제 1회를 기대: %+v", *hits)
	}
}

func TestPRMergeWithoutDeleteBranchKeepsBranch(t *testing.T) {
	srv, hits := fakePRMerge(t, http.StatusOK)
	if out, err := runRoot(t, srv.URL, "pr", "merge", "5", "--yes"); err != nil {
		t.Fatalf("Execute() error = %v\n%s", err, out)
	}
	if count(*hits, "DELETE", "/repos/o/r/git/refs/heads/feat") != 0 {
		t.Errorf("플래그 없이 브랜치가 지워졌다: %+v", *hits)
	}
}

func TestPRMergeDeleteBranchForkFailsBeforeMerge(t *testing.T) {
	srv, hits := fakePRMerge(t, http.StatusOK)
	_, err := runRoot(t, srv.URL, "pr", "merge", "6", "--yes", "--delete-branch")
	if err == nil || !strings.Contains(err.Error(), "fork/r") {
		t.Fatalf("포크 저장소를 담은 오류를 기대, got %v", err)
	}
	for _, h := range *hits {
		if h.Method != "GET" {
			t.Errorf("실패했는데 바꾸는 요청이 나갔다: %+v", *hits)
		}
	}
}
