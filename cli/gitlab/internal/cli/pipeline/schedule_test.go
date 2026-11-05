// @author Seok Kyun. Choi.
// @since 2026-10-24
package pipeline

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/hive-ao/go-platform-cli/pkg/guard"

	"github.com/spf13/cobra"
)

type recordedReq struct {
	Method, Path string
	Body         map[string]any
}

// runSchedule runs `pipeline schedule ...` against a fake GitLab that records
// every request and answers with scheduleJSON.
func runSchedule(t *testing.T, args ...string) ([]recordedReq, string, error) {
	t.Helper()
	var mu sync.Mutex
	var reqs []recordedReq
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		rec := recordedReq{Method: r.Method, Path: r.URL.EscapedPath()}
		if len(raw) > 0 {
			_ = json.Unmarshal(raw, &rec.Body)
		}
		mu.Lock()
		reqs = append(reqs, rec)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(rec.Path, "/pipeline_schedules") && r.Method == "GET":
			fmt.Fprintf(w, "[%s]", scheduleJSON)
		case strings.HasSuffix(rec.Path, "/play"):
			fmt.Fprint(w, `{"message":"201 Created"}`)
		default:
			fmt.Fprint(w, scheduleJSON)
		}
	}))
	defer srv.Close()

	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(fmt.Sprintf("default:\n  host: %s\n  token: T\n", srv.URL)), 0o600); err != nil {
		t.Fatal(err)
	}

	root := &cobra.Command{Use: "gitlab-cli", SilenceUsage: true, SilenceErrors: true}
	root.PersistentFlags().String("config", "", "")
	root.PersistentFlags().String("profile", "", "")
	root.PersistentFlags().String("project", "", "")
	root.PersistentFlags().Bool("json", false, "")
	root.PersistentFlags().Bool("yaml", false, "")
	root.PersistentFlags().Bool("agent", false, "")
	root.AddCommand(NewCommand())

	var out bytes.Buffer
	root.SetOut(&out)
	root.SetArgs(append([]string{"pipeline", "schedule"}, append(args, "--project", "my-org/my-service", "--agent", "--json", "--config", path)...))
	err := root.Execute()
	return reqs, out.String(), err
}

const scheduleJSON = `{"id":7,"description":"expire","ref":"main","cron":"0 3 * * *","cron_timezone":"Asia/Seoul","next_run_at":"2026-10-25T03:00:00Z","active":true,"owner":{"username":"sk"},"inputs":[{"name":"job","value":"expire","type":"string"}],"variables":[{"key":"A","value":"1","variable_type":"env_var"}]}`

func TestScheduleCreateSendsInputsAndVariables(t *testing.T) {
	reqs, out, err := runSchedule(t, "create", "--ref", "main", "--cron", "0 3 * * *", "--description", "expire", "--input", "job=expire", "--var", "A=1")
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if len(reqs) < 3 {
		t.Fatalf("요청 %d개: %+v", len(reqs), reqs)
	}
	c := reqs[0]
	if c.Method != "POST" || c.Path != "/api/v4/projects/my-org%2Fmy-service/pipeline_schedules" {
		t.Errorf("create 요청 = %s %s", c.Method, c.Path)
	}
	inputs, _ := c.Body["inputs"].([]any)
	if len(inputs) != 1 {
		t.Fatalf("inputs = %v", c.Body["inputs"])
	}
	if in, _ := inputs[0].(map[string]any); in["name"] != "job" || in["value"] != "expire" {
		t.Errorf("inputs[0] = %v, want {name:job value:expire}", inputs[0])
	}
	v := reqs[1]
	if v.Method != "POST" || !strings.HasSuffix(v.Path, "/pipeline_schedules/7/variables") || v.Body["key"] != "A" || v.Body["value"] != "1" {
		t.Errorf("변수 요청 = %+v", v)
	}
	if !strings.Contains(out, `"id": 7`) || !strings.Contains(out, `"job": "expire"`) {
		t.Errorf("결과 = %s", out)
	}
}

func TestScheduleUpdateEditsExistingVariableAndInput(t *testing.T) {
	reqs, _, err := runSchedule(t, "update", "7", "--input", "job=expire", "--var", "A=2", "--var", "B=3", "--active=false")
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	var put recordedReq
	for _, r := range reqs {
		if r.Method == "PUT" && strings.HasSuffix(r.Path, "/pipeline_schedules/7") {
			put = r
		}
	}
	if put.Method != "PUT" || !strings.HasSuffix(put.Path, "/pipeline_schedules/7") || put.Body["active"] != false {
		t.Errorf("update 요청 = %+v", put)
	}
	if _, ok := put.Body["description"]; ok {
		t.Errorf("주지 않은 description이 실렸다: %v", put.Body)
	}
	if inputs, _ := put.Body["inputs"].([]any); len(inputs) != 1 {
		t.Errorf("inputs = %v", put.Body["inputs"])
	}
	var gotEdit, gotCreate bool
	for _, r := range reqs {
		if r.Method == "PUT" && strings.HasSuffix(r.Path, "/variables/A") && r.Body["value"] == "2" {
			gotEdit = true
		}
		if r.Method == "POST" && strings.HasSuffix(r.Path, "/variables") && r.Body["key"] == "B" {
			gotCreate = true
		}
	}
	if !gotEdit || !gotCreate {
		t.Errorf("A 수정=%t, B 생성=%t, 요청=%+v", gotEdit, gotCreate, reqs)
	}
}

// allowUnsetVar opens "pipeline schedule update --unset-var" through a
// temporary allow file (pkg/guard).
func allowUnsetVar(t *testing.T) {
	t.Helper()
	p := filepath.Join(t.TempDir(), "allow.yaml")
	if err := os.WriteFile(p, []byte("gitlab-cli:\n  - pipeline schedule update --unset-var\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(guard.SetPathForTest(p))
}

func TestScheduleUnsetVarClosedByDefault(t *testing.T) {
	t.Cleanup(guard.SetPathForTest(filepath.Join(t.TempDir(), "none.yaml")))
	reqs, _, err := runSchedule(t, "update", "7", "--unset-var", "A")
	if !guard.IsNotAllowed(err) {
		t.Fatalf("허용 목록 없이 --unset-var: NotAllowedError를 기대, got %v", err)
	}
	if len(reqs) != 0 {
		t.Errorf("막혔는데 요청이 나갔다: %+v", reqs)
	}
}

func TestScheduleUpdateUnsetVarDeletesVariable(t *testing.T) {
	allowUnsetVar(t)
	reqs, _, err := runSchedule(t, "update", "7", "--unset-var", "A")
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	var del *recordedReq
	for i, r := range reqs {
		if r.Method == "DELETE" {
			del = &reqs[i]
		}
		if r.Method == "PUT" && !strings.Contains(r.Path, "/variables/") {
			t.Errorf("스케줄 본문 PUT이 나갔다: %+v", r)
		}
	}
	if del == nil || !strings.HasSuffix(del.Path, "/pipeline_schedules/7/variables/A") {
		t.Fatalf("DELETE 요청이 없다: %+v", reqs)
	}
	if reqs[len(reqs)-1].Method != "GET" {
		t.Errorf("마지막 요청은 갱신된 스케줄 GET이어야 한다: %+v", reqs)
	}
}

func TestScheduleUnsetVarErrors(t *testing.T) {
	allowUnsetVar(t)
	// 스케줄에 없는 키: 기존 목록 GET까지만, DELETE 없음.
	reqs, _, err := runSchedule(t, "update", "7", "--unset-var", "MISSING")
	if err == nil {
		t.Error("없는 키: 에러를 기대했지만 nil")
	}
	for _, r := range reqs {
		if r.Method != "GET" {
			t.Errorf("없는 키인데 쓰기 요청이 나갔다: %+v", r)
		}
	}
	// --var와 겹침·빈 키: API 호출 전 차단.
	for _, args := range [][]string{
		{"update", "7", "--var", "A=1", "--unset-var", "A"},
		{"update", "7", "--unset-var", " "},
	} {
		reqs, _, err := runSchedule(t, args...)
		if err == nil || len(reqs) != 0 {
			t.Errorf("%v: err=%v reqs=%+v", args, err, reqs)
		}
	}
}

func TestScheduleRunPostsPlay(t *testing.T) {
	reqs, _, err := runSchedule(t, "run", "7")
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if len(reqs) != 1 || reqs[0].Method != "POST" || !strings.HasSuffix(reqs[0].Path, "/pipeline_schedules/7/play") {
		t.Errorf("요청 = %+v", reqs)
	}
}

func TestScheduleListAndView(t *testing.T) {
	for _, args := range [][]string{{"list"}, {"view", "7"}} {
		reqs, out, err := runSchedule(t, args...)
		if err != nil || len(reqs) != 1 || reqs[0].Method != "GET" || !strings.Contains(out, `"cron": "0 3 * * *"`) {
			t.Errorf("%v: err=%v reqs=%+v out=%s", args, err, reqs, out)
		}
	}
}

func TestScheduleInvalidInputNeverCallsAPI(t *testing.T) {
	tests := [][]string{
		{"create", "--cron", "0 3 * * *", "--description", "d"},
		{"create", "--ref", "main", "--cron", "0 3 * * *", "--description", "d", "--var", "BAD"},
		{"create", "--ref", "main", "--cron", "0 3 * * *", "--description", "d", "--input", "=x"},
		{"update", "7"},
		{"update", "7", "--var", "NOEQ"},
		{"update", "abc", "--cron", "* * * * *"},
		{"view", "abc"},
	}
	for _, args := range tests {
		reqs, _, err := runSchedule(t, args...)
		if err == nil {
			t.Errorf("%v: 에러를 기대했지만 nil", args)
		}
		if len(reqs) != 0 {
			t.Errorf("%v: API가 호출됐다: %+v", args, reqs)
		}
	}
}
