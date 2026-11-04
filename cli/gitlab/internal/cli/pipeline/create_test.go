// @author Seok Kyun. Choi.
// @since 2026-10-20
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
	"testing"

	"github.com/spf13/cobra"
)

func TestBuildCreatePipelineOptions(t *testing.T) {
	tests := []struct {
		name     string
		ref      string
		vars     []string
		wantErr  bool
		wantVars map[string]string
	}{
		{name: "ref만", ref: "develop"},
		{name: "ref 누락은 에러", ref: "", wantErr: true},
		{name: "공백 ref는 에러", ref: "  ", wantErr: true},
		{name: "변수 여럿", ref: "main", vars: []string{"A=1", "B=x"}, wantVars: map[string]string{"A": "1", "B": "x"}},
		{name: "값에 = 포함", ref: "main", vars: []string{"URL=a=b,c"}, wantVars: map[string]string{"URL": "a=b,c"}},
		{name: "빈 값 허용", ref: "main", vars: []string{"EMPTY="}, wantVars: map[string]string{"EMPTY": ""}},
		{name: "= 없음은 에러", ref: "main", vars: []string{"NOEQ"}, wantErr: true},
		{name: "빈 키는 에러", ref: "main", vars: []string{"=v"}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts, err := buildCreatePipelineOptions(tt.ref, tt.vars)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("에러를 기대했지만 nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("예기치 않은 에러: %v", err)
			}
			if opts.Ref == nil || *opts.Ref != tt.ref {
				t.Errorf("Ref = %v, want %q", opts.Ref, tt.ref)
			}
			if tt.wantVars == nil {
				if opts.Variables != nil {
					t.Errorf("Variables = %v, want nil", opts.Variables)
				}
				return
			}
			if opts.Variables == nil || len(*opts.Variables) != len(tt.wantVars) {
				t.Fatalf("Variables 개수가 다르다: %v, want %v", opts.Variables, tt.wantVars)
			}
			for _, v := range *opts.Variables {
				if want, ok := tt.wantVars[*v.Key]; !ok || *v.Value != want {
					t.Errorf("변수 %s=%s, want %q", *v.Key, *v.Value, want)
				}
			}
		})
	}
}

func TestBuildCreateInputs(t *testing.T) {
	got, err := buildCreateInputs([]string{"env=prod", "n=3"}, []string{"force=true", "count=3", `tags=["a","b"]`})
	if err != nil {
		t.Fatal(err)
	}
	if got["env"] != "prod" || got["n"] != "3" || got["force"] != true || got["count"] != float64(3) {
		t.Errorf("inputs = %#v", got)
	}
	if arr, _ := got["tags"].([]any); len(arr) != 2 || arr[0] != "a" {
		t.Errorf("tags = %#v", got["tags"])
	}
	for name, c := range map[string][2][]string{
		"두 플래그에 걸친 중복": {{"a=1"}, {"a=2"}},
		"--input 중복":   {{"a=1", "a=2"}, nil},
		"잘못된 JSON":     {nil, {"a={bad"}},
		"= 없음":         {{"NOEQ"}, nil},
	} {
		if _, err := buildCreateInputs(c[0], c[1]); err == nil {
			t.Errorf("%s: 에러를 기대했지만 nil", name)
		}
	}
}

// runCreate runs `pipeline create` against a fake GitLab and returns the
// request body it received and whether any request was made.
func runCreate(t *testing.T, args ...string) (map[string]any, bool, error) {
	t.Helper()
	var body map[string]any
	called := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &body)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"id":9,"status":"created","ref":"main","sha":"abc","web_url":"http://x/p/9"}`)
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
	root.SetArgs(append([]string{"pipeline", "create"}, append(args, "--project", "my-org/my-service", "--agent", "--json", "--yes", "--config", path)...))
	err := root.Execute()
	return body, called, err
}

func TestCreateSendsInputsObjectWithTypes(t *testing.T) {
	body, _, err := runCreate(t, "--ref", "main", "--var", "A=1", "--input", "env=prod", "--input-json", "force=true", "--input-json", `tags=["a","b"]`, "--input-json", "n=3")
	if err != nil {
		t.Fatal(err)
	}
	if body["ref"] != "main" {
		t.Errorf("ref = %v", body["ref"])
	}
	if vars, _ := body["variables"].([]any); len(vars) != 1 {
		t.Errorf("variables = %v", body["variables"])
	}
	in, _ := body["inputs"].(map[string]any)
	if in["env"] != "prod" || in["force"] != true || in["n"] != float64(3) {
		t.Errorf("inputs = %#v", in)
	}
	if arr, _ := in["tags"].([]any); len(arr) != 2 || arr[1] != "b" {
		t.Errorf("tags = %#v", in["tags"])
	}
}

func TestCreateWithoutInputsKeepsOriginalBody(t *testing.T) {
	body, _, err := runCreate(t, "--ref", "main", "--var", "A=1")
	if err != nil {
		t.Fatal(err)
	}
	if _, has := body["inputs"]; has {
		t.Errorf("inputs가 없으면 본문에 inputs 키가 없어야 한다: %v", body)
	}
	if body["ref"] != "main" {
		t.Errorf("body = %v", body)
	}
}

func TestCreateInputErrorsBeforeCall(t *testing.T) {
	for _, args := range [][]string{
		{"--ref", "main", "--input", "a=1", "--input-json", "a=2"},
		{"--ref", "main", "--input-json", "a={bad"},
	} {
		_, called, err := runCreate(t, args...)
		if err == nil || called {
			t.Errorf("%v: err=%v called=%v, 호출 전 오류여야 한다", args, err, called)
		}
	}
}
