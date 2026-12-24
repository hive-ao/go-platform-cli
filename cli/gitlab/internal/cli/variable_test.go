// @author Seok Kyun. Choi.
// @since 2026-12-24
package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const varSecret = "dummy-s3cret"

type fakeVar struct {
	Key       string `json:"key"`
	Value     string `json:"value"`
	Type      string `json:"variable_type"`
	Protected bool   `json:"protected"`
	Masked    bool   `json:"masked"`
	Raw       bool   `json:"raw"`
	Scope     string `json:"environment_scope"`
}

// runStub runs `gitlab-cli <args>` against handler and records the requests.
func runStub(t *testing.T, handler http.HandlerFunc, args ...string) ([]apiHit, string, error) {
	t.Helper()
	var hits []apiHit
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		hits = append(hits, apiHit{r.Method, r.URL.EscapedPath(), r.URL.RawQuery, string(b)})
		w.Header().Set("Content-Type", "application/json")
		handler(w, r)
	}))
	defer srv.Close()

	cfgPath := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(cfgPath, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	cmd := newRootCmd()
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(append([]string{"--agent", "--config", cfgPath, "--host", srv.URL, "--token", "dummy"}, args...))
	err := cmd.Execute()
	return hits, out.String(), err
}

// pages serves items 100 at a time the way GitLab's offset pagination does.
func pages[T any](w http.ResponseWriter, r *http.Request, items []T) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	page = max(page, 1)
	from, to := min((page-1)*100, len(items)), min(page*100, len(items))
	if to < len(items) {
		w.Header().Set("X-Next-Page", strconv.Itoa(page+1))
	}
	_ = json.NewEncoder(w).Encode(items[from:to])
}

// varAPI lists vars and answers a PUT with vars[0] after mutate.
func varAPI(vars []fakeVar, mutate func(*fakeVar)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			pages(w, r, vars)
			return
		}
		v := vars[0]
		v.Protected = !v.Protected
		if mutate != nil {
			mutate(&v)
		}
		_ = json.NewEncoder(w).Encode(v)
	}
}

func dummyVar(key, scope string) fakeVar {
	return fakeVar{Key: key, Value: varSecret, Type: "env_var", Masked: true, Scope: scope}
}

var levels = []struct {
	name, path string
	args       []string // `variable` 앞의 명령과 대상
	target     []string
}{
	{"project", "/api/v4/projects/g%2Fp/variables", []string{"project", "variable"}, []string{"g/p"}},
	{"group", "/api/v4/groups/g/variables", []string{"group", "variable"}, []string{"g"}},
	{"instance", "/api/v4/admin/ci/variables", []string{"instance", "variable"}, nil},
}

func levelArgs(cmd []string, verb string, target []string, rest ...string) []string {
	out := append(append([]string{}, cmd...), verb)
	return append(append(out, target...), rest...)
}

func TestVariableListReadsEveryPageWithoutValues(t *testing.T) {
	var vars []fakeVar
	for i := range 205 {
		vars = append(vars, dummyVar(fmt.Sprintf("K%03d", i), "*"))
	}
	for _, l := range levels {
		hits, out, err := runStub(t, varAPI(vars, nil), levelArgs(l.args, "list", l.target)...)
		if err != nil || len(hits) != 3 || hits[0].Path != l.path {
			t.Fatalf("%s: err=%v hits=%+v", l.name, err, hits)
		}
		if !strings.Contains(out, `"K000"`) || !strings.Contains(out, `"K204"`) || strings.Contains(out, varSecret) {
			t.Errorf("%s: 출력 = %s", l.name, out)
		}
	}
}

func TestVariableProtectSendsOnlyProtected(t *testing.T) {
	for _, l := range levels {
		scope := "*"
		if l.name == "instance" {
			scope = ""
		}
		hits, out, err := runStub(t, varAPI([]fakeVar{dummyVar("K", scope)}, nil), levelArgs(l.args, "protect", l.target, "K")...)
		if err != nil || len(hits) != 2 || hits[1].Method != http.MethodPut || hits[1].Path != l.path+"/K" {
			t.Fatalf("%s: err=%v hits=%+v", l.name, err, hits)
		}
		var body map[string]any
		if err := json.Unmarshal([]byte(hits[1].Body), &body); err != nil {
			t.Fatal(err)
		}
		if body["protected"] != true {
			t.Errorf("%s: 본문 = %v", l.name, body)
		}
		delete(body, "protected")
		switch l.name {
		case "project":
			if f, _ := body["filter"].(map[string]any); f["environment_scope"] != "*" {
				t.Errorf("filter = %v", body)
			}
			delete(body, "filter")
		case "group":
			if hits[1].Query != "filter%5Benvironment_scope%5D=%2A" {
				t.Errorf("query = %q", hits[1].Query)
			}
		}
		if len(body) != 0 {
			t.Errorf("%s: protected 말고 더 보냄: %v", l.name, body)
		}
		if !strings.Contains(out, `"changed": true`) || strings.Contains(out, varSecret) {
			t.Errorf("%s: 출력 = %s", l.name, out)
		}
	}
}

func TestVariableProtectOff(t *testing.T) {
	v := dummyVar("K", "*")
	v.Protected = true
	hits, _, err := runStub(t, varAPI([]fakeVar{v}, nil), "group", "variable", "protect", "g", "K", "--off")
	if err != nil || len(hits) != 2 || !strings.Contains(hits[1].Body, `"protected":false`) {
		t.Errorf("err=%v hits=%+v", err, hits)
	}
}

func TestVariableProtectWithoutRequest(t *testing.T) {
	two := []fakeVar{dummyVar("K", "prod"), dummyVar("K", "dev")}
	protected := dummyVar("K", "*")
	protected.Protected = true
	tests := []struct {
		name    string
		vars    []fakeVar
		args    []string
		wantErr string // 빈 값이면 성공
	}{
		{"scope 여럿", two, []string{"K"}, `"prod", "dev"`},
		{"없는 scope", two, []string{"K", "--environment-scope", "qa"}, `"prod", "dev"`},
		{"없는 KEY", two, []string{"NONE"}, "없습니다"},
		{"이미 같은 상태", []fakeVar{protected}, []string{"K"}, ""},
	}
	for _, tt := range tests {
		hits, out, err := runStub(t, varAPI(tt.vars, nil), append([]string{"project", "variable", "protect", "g/p"}, tt.args...)...)
		if len(hits) != 1 {
			t.Errorf("%s: 수정 요청이 나감: %+v", tt.name, hits)
		}
		if tt.wantErr == "" {
			if err != nil || !strings.Contains(out, `"changed": false`) {
				t.Errorf("%s: err=%v out=%s", tt.name, err, out)
			}
		} else if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
			t.Errorf("%s: err = %v", tt.name, err)
		}
	}
}

func TestVariableProtectPicksGivenScope(t *testing.T) {
	two := []fakeVar{dummyVar("K", "prod"), dummyVar("K", "dev")}
	hits, _, err := runStub(t, varAPI(two, nil), "group", "variable", "protect", "g", "K", "--environment-scope", "prod")
	if err != nil || len(hits) != 2 || hits[1].Query != "filter%5Benvironment_scope%5D=prod" {
		t.Errorf("err=%v hits=%+v", err, hits)
	}
}

func TestVariableProtectFailsWhenOtherFieldChanges(t *testing.T) {
	mutate := func(v *fakeVar) { v.Value, v.Masked = "dummy-other", false }
	_, out, err := runStub(t, varAPI([]fakeVar{dummyVar("K", "*")}, mutate), "group", "variable", "protect", "g", "K")
	if err == nil || !strings.Contains(err.Error(), "masked, value") {
		t.Fatalf("err = %v", err)
	}
	for _, secret := range []string{varSecret, "dummy-other"} {
		if strings.Contains(err.Error()+out, secret) {
			t.Errorf("값이 보임: %v %s", err, out)
		}
	}
}

func tagAPI(tags ...string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			raw := make([]json.RawMessage, len(tags))
			for i, t := range tags {
				raw[i] = json.RawMessage(t)
			}
			pages(w, r, raw)
			return
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, `{"name":"v*","create_access_levels":[{"access_level":40}]}`)
	}
}

func TestProtectedTagList(t *testing.T) {
	_, out, err := runStub(t, tagAPI(`{"name":"v*","create_access_levels":[{"access_level":40},{"access_level":40,"user_id":5}]}`),
		"project", "protected-tag", "list", "g/p")
	if err != nil || !strings.Contains(out, `"maintainer"`) || !strings.Contains(out, `"user:5"`) {
		t.Errorf("err=%v out=%s", err, out)
	}
}

func TestProtectedTagAdd(t *testing.T) {
	add := []string{"project", "protected-tag", "add", "g/p", "v*", "--create-level", "maintainer"}
	rule := func(levels string) string { return `{"name":"v*","create_access_levels":[` + levels + `]}` }

	hits, out, err := runStub(t, tagAPI(), add...)
	if err != nil || len(hits) != 2 || hits[1].Method != http.MethodPost ||
		!strings.Contains(hits[1].Body, `"create_access_level":40`) || !strings.Contains(out, `"changed": true`) {
		t.Errorf("추가: err=%v hits=%+v out=%s", err, hits, out)
	}

	hits, _, err = runStub(t, tagAPI(), "project", "protected-tag", "add", "g/p", "v*", "--create-level", "no_one")
	if err != nil || len(hits) != 2 || !strings.Contains(hits[1].Body, `"create_access_level":0`) {
		t.Errorf("no_one: err=%v hits=%+v", err, hits)
	}

	hits, out, err = runStub(t, tagAPI(rule(`{"access_level":40}`)), add...)
	if err != nil || len(hits) != 1 || !strings.Contains(out, `"changed": false`) {
		t.Errorf("같은 규칙: err=%v hits=%+v out=%s", err, hits, out)
	}

	for _, other := range []string{`{"access_level":30}`, `{"access_level":40,"group_id":3}`, `{"access_level":40},{"access_level":30}`} {
		hits, _, err = runStub(t, tagAPI(rule(other)), add...)
		if err == nil || len(hits) != 1 {
			t.Errorf("%s: err=%v hits=%+v", other, err, hits)
		}
	}

	for _, args := range [][]string{add[:5], append(append([]string{}, add[:6]...), "owner")} {
		hits, _, err = runStub(t, tagAPI(), args...)
		if err == nil || len(hits) != 0 {
			t.Errorf("%v: err=%v hits=%+v", args, err, hits)
		}
	}
}
