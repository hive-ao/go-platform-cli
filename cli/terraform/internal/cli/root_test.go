// @author Seok Kyun. Choi.
// @since 2026-11-04
package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/hive-ao/go-platform-cli/pkg/guard"
)

// fakeScript는 가짜 terraform이다. 부를 때마다 인자를 \x1f로 이어 한 줄씩 $FAKE_TF_LOG에 남기고,
// 첫 위치 인자(state·workspace는 둘째까지 _로 이음)를 키로 $FAKE_TF_DIR/<키>.out·.err·.code를 돌려준다.
const fakeScript = `#!/bin/sh
first=1
for a in "$@"; do
  if [ $first = 1 ]; then first=0; else printf '\037' >> "$FAKE_TF_LOG"; fi
  printf '%s' "$a" >> "$FAKE_TF_LOG"
done
printf '\n' >> "$FAKE_TF_LOG"
key=""
for a in "$@"; do
  case "$a" in
    -*) ;;
    *) if [ -z "$key" ]; then key="$a"; case "$a" in state|workspace) ;; *) break ;; esac
       else key="${key}_$a"; break; fi ;;
  esac
done
d="$FAKE_TF_DIR"
[ -f "$d/$key.out" ] && cat "$d/$key.out"
[ -f "$d/$key.err" ] && cat "$d/$key.err" >&2
code=0
[ -f "$d/$key.code" ] && code=$(cat "$d/$key.code")
exit $code
`

type fake struct {
	t         *testing.T
	dir       string
	log       string
	allowFile string
}

// newFake는 가짜 terraform을 TERRAFORM_CLI_BIN에 두고, 허용 목록을 빈 임시 경로로 돌린다(전부 막힘).
func newFake(t *testing.T) *fake {
	t.Helper()
	base := t.TempDir()
	f := &fake{t: t, dir: filepath.Join(base, "canned"), log: filepath.Join(base, "argv.log")}
	if err := os.MkdirAll(f.dir, 0o755); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(base, "terraform")
	if err := os.WriteFile(bin, []byte(fakeScript), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TERRAFORM_CLI_BIN", bin)
	t.Setenv("FAKE_TF_DIR", f.dir)
	t.Setenv("FAKE_TF_LOG", f.log)
	f.allowFile = filepath.Join(base, "allow.yaml")
	t.Cleanup(guard.SetPathForTest(f.allowFile))
	return f
}

// allow는 허용 목록에 terraform-cli 명령 경로를 넣는다.
func (f *fake) allow(ops ...string) {
	f.t.Helper()
	body := "terraform-cli:\n"
	for _, op := range ops {
		body += "  - " + op + "\n"
	}
	if err := os.WriteFile(f.allowFile, []byte(body), 0o600); err != nil {
		f.t.Fatal(err)
	}
}

// can은 키에 맞는 stdout·종료 코드를 둔다.
func (f *fake) can(key, stdout string, code int) {
	f.t.Helper()
	if err := os.WriteFile(filepath.Join(f.dir, key+".out"), []byte(stdout), 0o644); err != nil {
		f.t.Fatal(err)
	}
	if code != 0 {
		if err := os.WriteFile(filepath.Join(f.dir, key+".code"), []byte(strconv.Itoa(code)), 0o644); err != nil {
			f.t.Fatal(err)
		}
	}
}

func (f *fake) canFile(key, testdata string, code int) {
	f.t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "tfjson", "testdata", testdata))
	if err != nil {
		f.t.Fatal(err)
	}
	f.can(key, string(raw), code)
}

// calls는 지금까지 terraform이 받은 인자 목록이다.
func (f *fake) calls() [][]string {
	f.t.Helper()
	raw, err := os.ReadFile(f.log)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		f.t.Fatal(err)
	}
	var out [][]string
	for _, line := range strings.Split(strings.TrimRight(string(raw), "\n"), "\n") {
		out = append(out, strings.Split(line, "\x1f"))
	}
	return out
}

type result struct {
	exit           int
	stdout, stderr string
}

func run(t *testing.T, stdin string, args ...string) result {
	t.Helper()
	var stdout, stderr bytes.Buffer
	exit := Run(args, strings.NewReader(stdin), &stdout, &stderr)
	return result{exit, stdout.String(), stderr.String()}
}

type envelope struct {
	Status string          `json:"status"`
	Data   json.RawMessage `json:"data"`
	Meta   *struct {
		Total int `json:"total"`
	} `json:"meta"`
	Error struct {
		Code        string `json:"code"`
		Message     string `json:"message"`
		ExitCode    *int   `json:"exit_code"`
		Output      string `json:"output"`
		Diagnostics []struct {
			Severity string `json:"severity"`
			Summary  string `json:"summary"`
		} `json:"diagnostics"`
	} `json:"error"`
}

func runAgent(t *testing.T, args ...string) (envelope, result) {
	t.Helper()
	r := run(t, "", append(args, "--agent")...)
	var env envelope
	if err := json.Unmarshal([]byte(r.stdout), &env); err != nil {
		t.Fatalf("stdout이 JSON이 아니다: %q (stderr %q)", r.stdout, r.stderr)
	}
	return env, r
}

func joinArgv(argv []string) string { return strings.Join(argv, " ") }

// 하위 명령마다 terraform에 넘기는 인자: -chdir, -no-color, 받는 명령만 -input=false, -json(구조화 출력).
func TestArgv(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want []string
	}{
		{"version 사람", []string{"version"}, []string{"version -no-color"}},
		{"version 에이전트", []string{"version", "--agent"}, []string{"version -no-color -json"}},
		{"init", []string{"--dir", "infra", "init", "--backend-config", "b.hcl", "--backend-config", "key=x", "--upgrade", "--reconfigure"},
			[]string{"-chdir=infra init -no-color -input=false -backend-config=b.hcl -backend-config=key=x -upgrade -reconfigure"}},
		{"validate 에이전트", []string{"--dir=d", "validate", "--agent"}, []string{"-chdir=d validate -no-color -json"}},
		{"fmt 검사", []string{"fmt", "--recursive", "a.tf"}, []string{"fmt -no-color -check -diff -recursive a.tf"}},
		{"fmt 쓰기", []string{"fmt", "--write"}, []string{"fmt -no-color -write=true -list=true"}},
		{"plan", []string{"--dir", "x", "plan", "--out", "p.tfplan", "--var", "a=1", "--var-file", "v.tfvars", "--target", "aws_s3_bucket.b", "--replace", "r.x", "--agent"},
			[]string{"-chdir=x plan -no-color -input=false -json -detailed-exitcode -out=p.tfplan -var=a=1 -var-file=v.tfvars -target=aws_s3_bucket.b -replace=r.x"}},
		{"plan destroy 사람", []string{"plan", "--destroy"}, []string{"plan -no-color -input=false -detailed-exitcode -destroy"}},
		{"plan refresh-only", []string{"plan", "--refresh-only"}, []string{"plan -no-color -input=false -detailed-exitcode -refresh-only"}},
		{"show 파일", []string{"show", "p.tfplan"}, []string{"show -no-color p.tfplan"}},
		{"show 에이전트", []string{"show", "--agent"}, []string{"show -no-color -json"}},
		{"output", []string{"output"}, []string{"output -no-color -json"}},
		{"state list", []string{"state", "list", "--id", "i-1", "module.a"}, []string{"state list -no-color -id=i-1 module.a"}},
		{"state show 사람", []string{"state", "show", "aws_instance.a"}, []string{"state show -no-color aws_instance.a"}},
		{"state show 에이전트", []string{"state", "show", "terraform_data.b", "--agent"}, []string{"show -no-color -json"}},
		{"state rm dry-run", []string{"state", "rm", "--dry-run", "a.b", "c.d"}, []string{"state rm -no-color -dry-run a.b c.d"}},
		{"state mv dry-run", []string{"state", "mv", "--dry-run", "a.b", "a.c"}, []string{"state mv -no-color -dry-run a.b a.c"}},
		{"providers", []string{"providers"}, []string{"providers -no-color"}},
		{"graph", []string{"graph", "--type", "plan"}, []string{"graph -no-color -type=plan"}},
		{"workspace list", []string{"workspace", "list", "--agent"}, []string{"workspace list -no-color"}},
		{"workspace show", []string{"workspace", "show"}, []string{"workspace show -no-color"}},
		{"workspace new", []string{"workspace", "new", "dev"}, []string{"workspace new -no-color dev"}},
		{"workspace select", []string{"workspace", "select", "dev"}, []string{"workspace select -no-color dev"}},
		{"untaint", []string{"untaint", "a.b"}, []string{"untaint -no-color a.b"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFake(t)
			f.canFile("show", "show-state.json", 0)
			f.canFile("output", "output.json", 0)
			f.canFile("validate", "validate-valid.json", 0)
			f.canFile("version", "version.json", 0)
			f.can("plan", "", 0)
			r := run(t, "", c.args...)
			if r.exit != 0 {
				t.Fatalf("exit=%d stdout=%q stderr=%q", r.exit, r.stdout, r.stderr)
			}
			calls := f.calls()
			if len(calls) != len(c.want) {
				t.Fatalf("호출 = %v, want %v", calls, c.want)
			}
			for i, w := range c.want {
				if got := joinArgv(calls[i]); got != w {
					t.Errorf("argv[%d]\n got  %s\n want %s", i, got, w)
				}
			}
		})
	}
}

func TestPlanAgentSummary(t *testing.T) {
	f := newFake(t)
	f.canFile("plan", "plan-stream.jsonl", 2)
	env, r := runAgent(t, "plan", "--out", "p.tfplan")
	if r.exit != 0 || env.Status != "success" {
		t.Fatalf("exit=%d env=%+v", r.exit, env)
	}
	var data struct {
		Operation       string `json:"operation"`
		Add             int    `json:"add"`
		Change          int    `json:"change"`
		Destroy         int    `json:"destroy"`
		HasChanges      bool   `json:"has_changes"`
		PlanFile        string `json:"plan_file"`
		ResourceChanges []struct {
			Address string `json:"address"`
			Action  string `json:"action"`
		} `json:"resource_changes"`
		Diagnostics []any `json:"diagnostics"`
	}
	if err := json.Unmarshal(env.Data, &data); err != nil {
		t.Fatal(err)
	}
	if data.Operation != "plan" || data.Add != 1 || data.Change != 1 || data.Destroy != 1 || !data.HasChanges || data.PlanFile != "p.tfplan" || len(data.ResourceChanges) != 3 || data.Diagnostics == nil {
		t.Errorf("data = %+v", data)
	}
}

func TestPlanNoChanges(t *testing.T) {
	f := newFake(t)
	f.can("plan", `{"type":"change_summary","changes":{"add":0,"change":0,"import":0,"remove":0,"operation":"plan"}}`+"\n", 0)
	env, _ := runAgent(t, "plan")
	if !strings.Contains(string(env.Data), `"has_changes": false`) {
		t.Errorf("data = %s", env.Data)
	}
}

func TestPlanError(t *testing.T) {
	f := newFake(t)
	f.canFile("plan", "plan-error.jsonl", 1)
	env, r := runAgent(t, "plan")
	if r.exit != 1 || env.Error.Code != "terraform" || env.Error.ExitCode == nil || *env.Error.ExitCode != 1 {
		t.Fatalf("exit=%d env=%+v", r.exit, env)
	}
	if len(env.Error.Diagnostics) != 1 || env.Error.Diagnostics[0].Summary != "Reference to undeclared input variable" {
		t.Errorf("diagnostics = %+v", env.Error.Diagnostics)
	}
	if !strings.Contains(env.Error.Message, "undeclared input variable") || !strings.Contains(env.Error.Message, "main.tf:2") {
		t.Errorf("message = %q", env.Error.Message)
	}

	// 사람 모드: terraform 출력은 그대로 흘리고, 한 줄 오류·종료 코드 1.
	r = run(t, "", "plan")
	if r.exit != 1 || !strings.Contains(r.stderr, "terraform plan가 종료 코드 1로 끝났습니다") {
		t.Errorf("사람 모드 exit=%d stderr=%q", r.exit, r.stderr)
	}
}

func TestValidate(t *testing.T) {
	f := newFake(t)
	f.canFile("validate", "validate-invalid.json", 1)
	env, r := runAgent(t, "validate")
	if r.exit != 1 || env.Error.Code != "terraform" || len(env.Error.Diagnostics) != 2 {
		t.Fatalf("exit=%d env=%+v", r.exit, env)
	}
	if !strings.Contains(env.Error.Message, "Unclosed configuration block") {
		t.Errorf("message = %q", env.Error.Message)
	}

	f.canFile("validate", "validate-valid.json", 0)
	_ = os.Remove(filepath.Join(f.dir, "validate.code"))
	env, r = runAgent(t, "validate")
	if r.exit != 0 || !strings.Contains(string(env.Data), `"valid": true`) {
		t.Errorf("exit=%d data=%s", r.exit, env.Data)
	}

	// JSON이 아닌 출력(플래그 오류 등)은 terraform 오류로, stderr를 메시지에.
	f.can("validate", "", 1)
	_ = os.WriteFile(filepath.Join(f.dir, "validate.err"), []byte("Error: boom"), 0o644)
	env, _ = runAgent(t, "validate")
	if env.Error.Code != "terraform" || !strings.Contains(env.Error.Message, "boom") {
		t.Errorf("env = %+v", env)
	}
}

func TestFmtCheck(t *testing.T) {
	f := newFake(t)
	f.can("fmt", "bad.tf\n--- old/bad.tf\n+++ new/bad.tf\n@@ -1,3 +1,3 @@\n-input=\"a\"\n+  input = \"a\"\n", 3)
	env, r := runAgent(t, "fmt")
	if r.exit != 1 || env.Error.Code != "terraform" || !strings.Contains(env.Error.Message, "bad.tf") || !strings.Contains(env.Error.Output, "+++ new/bad.tf") {
		t.Errorf("exit=%d env=%+v", r.exit, env)
	}
	r = run(t, "", "fmt")
	if r.exit != 1 || !strings.Contains(r.stderr, "--write") {
		t.Errorf("사람 모드 exit=%d stderr=%q", r.exit, r.stderr)
	}

	f.can("fmt", "a.tf\nb.tf\n", 0)
	_ = os.Remove(filepath.Join(f.dir, "fmt.code"))
	env, _ = runAgent(t, "fmt", "--write")
	if !strings.Contains(string(env.Data), `"written": true`) || !strings.Contains(string(env.Data), `"b.tf"`) {
		t.Errorf("data = %s", env.Data)
	}
}

func TestOutputRedaction(t *testing.T) {
	f := newFake(t)
	f.canFile("output", "output.json", 0)
	env, _ := runAgent(t, "output")
	if strings.Contains(string(env.Data), "hunter2") || !strings.Contains(string(env.Data), `"redacted": true`) || env.Meta == nil || env.Meta.Total != 2 {
		t.Errorf("data = %s", env.Data)
	}
	env, _ = runAgent(t, "output", "--show-sensitive")
	if !strings.Contains(string(env.Data), "hunter2") {
		t.Errorf("--show-sensitive data = %s", env.Data)
	}
	r := run(t, "", "output", "name")
	if r.stdout != "hello\n" {
		t.Errorf("이름 하나 = %q", r.stdout)
	}
	r = run(t, "", "output", "pw")
	if strings.Contains(r.stdout, "hunter2") {
		t.Errorf("사람 모드 민감 값 = %q", r.stdout)
	}
	env, r = runAgent(t, "output", "nope")
	if r.exit != 1 || env.Error.Code != "terraform" {
		t.Errorf("없는 출력 exit=%d env=%+v", r.exit, env)
	}
}

func TestShowRedaction(t *testing.T) {
	f := newFake(t)
	f.canFile("show", "show-plan.json", 0)
	env, _ := runAgent(t, "show", "p.tfplan")
	if strings.Contains(strings.ReplaceAll(string(env.Data), `"output": "hunter2"`, ""), "hunter2") {
		t.Errorf("민감 값이 남았다: %s", env.Data)
	}
	env, _ = runAgent(t, "show", "p.tfplan", "--show-sensitive")
	if !strings.Contains(string(env.Data), "hunter2") {
		t.Error("--show-sensitive인데 가렸다")
	}
}

func TestStateShowAgent(t *testing.T) {
	f := newFake(t)
	f.canFile("show", "show-state.json", 0)
	env, r := runAgent(t, "state", "show", "terraform_data.a")
	if r.exit != 0 || !strings.Contains(string(env.Data), `"address": "terraform_data.a"`) || !strings.Contains(string(env.Data), `"input": "(sensitive value)"`) {
		t.Errorf("exit=%d data=%s", r.exit, env.Data)
	}
	env, r = runAgent(t, "state", "show", "terraform_data.zz")
	if r.exit != 1 || env.Error.Code != "terraform" {
		t.Errorf("없는 주소 exit=%d env=%+v", r.exit, env)
	}
}

func TestWorkspaceListAgent(t *testing.T) {
	f := newFake(t)
	f.can("workspace_list", "  default\n* dev\n", 0)
	env, _ := runAgent(t, "workspace", "list")
	if !strings.Contains(string(env.Data), `"name": "dev",`+"\n"+`      "current": true`) || env.Meta.Total != 2 {
		t.Errorf("data = %s", env.Data)
	}
}

// 되돌릴 수 없는 명령은 허용 목록이 없으면 terraform을 부르지 않고 not_allowed(종료 3)로 끝난다.
func TestGuardClosed(t *testing.T) {
	cases := []struct {
		op   string
		args []string
	}{
		{"apply", []string{"apply"}},
		{"apply", []string{"apply", "p.tfplan", "--yes"}},
		{"destroy", []string{"destroy", "--yes"}},
		{"import", []string{"import", "a.b", "id-1", "--yes"}},
		{"state rm", []string{"state", "rm", "a.b", "--yes"}},
		{"state mv", []string{"state", "mv", "a.b", "a.c", "--yes"}},
		{"state push", []string{"state", "push", "s.tfstate", "--yes"}},
		{"state replace-provider", []string{"state", "replace-provider", "a/b", "c/d", "--yes"}},
		{"taint", []string{"taint", "a.b", "--yes"}},
		{"force-unlock", []string{"force-unlock", "abc", "--yes"}},
		{"workspace delete", []string{"workspace", "delete", "dev", "--yes"}},
	}
	for _, c := range cases {
		t.Run(c.op, func(t *testing.T) {
			f := newFake(t)
			env, r := runAgent(t, c.args...)
			if r.exit != 3 || env.Error.Code != "not_allowed" || !strings.Contains(env.Error.Message, `"`+c.op+`"`) {
				t.Errorf("exit=%d env=%+v", r.exit, env)
			}
			if calls := f.calls(); len(calls) != 0 {
				t.Errorf("막혔는데 terraform을 불렀다: %v", calls)
			}
			// 사람 모드도 같은 종료 코드
			if r := run(t, "y\n", c.args...); r.exit != 3 {
				t.Errorf("사람 모드 exit=%d", r.exit)
			}
		})
	}
}

// 플래그 하나를 더 막는 명령은 "<경로> --<플래그>"도 있어야 열린다.
func TestGuardFlag(t *testing.T) {
	f := newFake(t)
	f.allow("workspace delete", "state push")
	env, r := runAgent(t, "workspace", "delete", "dev", "--force")
	if r.exit != 3 || !strings.Contains(env.Error.Message, `"workspace delete --force"`) {
		t.Errorf("exit=%d env=%+v", r.exit, env)
	}
	if len(f.calls()) != 0 {
		t.Error("막혔는데 terraform을 불렀다")
	}
	f.allow("workspace delete", "workspace delete --force")
	_, r = runAgent(t, "workspace", "delete", "dev", "--force")
	calls := f.calls()
	if r.exit != 0 || len(calls) != 1 || joinArgv(calls[0]) != "workspace delete -no-color -force dev" {
		t.Errorf("exit=%d calls=%v", r.exit, calls)
	}
}

func TestBrokenAllowFile(t *testing.T) {
	f := newFake(t)
	_ = os.WriteFile(f.allowFile, []byte("terraform-cli: [unclosed\n"), 0o600)
	env, r := runAgent(t, "apply")
	if r.exit != 3 || env.Error.Code != "not_allowed" || len(f.calls()) != 0 {
		t.Errorf("exit=%d env=%+v", r.exit, env)
	}
}

// 열린 apply: 계획을 임시 파일에 세우고, 확인한 뒤 그 계획 파일만 적용한다(-auto-approve 없음).
func TestApplyOpen(t *testing.T) {
	f := newFake(t)
	f.allow("apply")
	f.canFile("plan", "plan-stream.jsonl", 2)
	f.canFile("apply", "apply-stream.jsonl", 0)

	// 사람 모드, 답 n: 계획만 하고 적용하지 않는다.
	r := run(t, "n\n", "--dir", "infra", "apply")
	calls := f.calls()
	if r.exit != 0 || len(calls) != 1 || calls[0][1] != "plan" || !strings.Contains(r.stderr, "취소했습니다") {
		t.Fatalf("n: exit=%d calls=%v stderr=%q", r.exit, calls, r.stderr)
	}
	planArg := ""
	for _, a := range calls[0] {
		if strings.HasPrefix(a, "-out=") {
			planArg = strings.TrimPrefix(a, "-out=")
		}
	}
	if !filepath.IsAbs(planArg) {
		t.Errorf("임시 계획 파일이 절대 경로가 아니다(-chdir 기준이 된다): %q", planArg)
	}

	// 입력 없음(EOF)도 취소.
	_ = os.Remove(f.log)
	if r := run(t, "", "apply"); r.exit != 0 || len(f.calls()) != 1 {
		t.Errorf("EOF: exit=%d calls=%v", r.exit, f.calls())
	}

	// 사람 모드, 답 y: plan 다음 apply <그 계획 파일>.
	_ = os.Remove(f.log)
	r = run(t, "y\n", "apply", "--var", "a=1")
	calls = f.calls()
	if r.exit != 0 || len(calls) != 2 {
		t.Fatalf("y: exit=%d calls=%v stderr=%q", r.exit, calls, r.stderr)
	}
	out := ""
	for _, a := range calls[0] {
		if strings.HasPrefix(a, "-out=") {
			out = strings.TrimPrefix(a, "-out=")
		}
	}
	if got, want := joinArgv(calls[1]), "apply -no-color -input=false "+out; got != want {
		t.Errorf("apply argv\n got  %s\n want %s", got, want)
	}
	if !strings.Contains(joinArgv(calls[0]), "-var=a=1") {
		t.Errorf("plan에 --var가 없다: %v", calls[0])
	}
	if _, err := os.Stat(filepath.Dir(out)); !os.IsNotExist(err) {
		t.Errorf("임시 계획 디렉터리가 남았다: %s", out)
	}

	// --yes: 묻지 않는다.
	_ = os.Remove(f.log)
	if r := run(t, "", "apply", "--yes"); r.exit != 0 || len(f.calls()) != 2 {
		t.Errorf("--yes: exit=%d calls=%v", r.exit, f.calls())
	}

	// --json만(에이전트 아님): --yes가 없으면 usage, terraform을 부르지 않는다.
	_ = os.Remove(f.log)
	if r := run(t, "y\n", "apply", "--json"); r.exit != 2 || len(f.calls()) != 0 {
		t.Errorf("--json: exit=%d calls=%v", r.exit, f.calls())
	}

	// --agent: 묻지 않고 계획·적용 요약을 돌려준다.
	_ = os.Remove(f.log)
	env, r := runAgent(t, "apply")
	calls = f.calls()
	if r.exit != 0 || len(calls) != 2 || calls[0][len(calls[0])-1] == "-auto-approve" {
		t.Fatalf("agent: exit=%d calls=%v", r.exit, calls)
	}
	for _, c := range calls {
		for _, a := range c {
			if a == "-auto-approve" {
				t.Errorf("-auto-approve를 넘겼다: %v", c)
			}
		}
	}
	if joinArgv(calls[1])[:len("apply -no-color -input=false -json ")] != "apply -no-color -input=false -json " {
		t.Errorf("agent apply argv = %v", calls[1])
	}
	var data struct {
		Applied bool `json:"applied"`
		Plan    struct {
			HasChanges bool `json:"has_changes"`
		} `json:"plan"`
		Apply struct {
			Operation string `json:"operation"`
			Applied   []any  `json:"applied"`
		} `json:"apply"`
	}
	_ = json.Unmarshal(env.Data, &data)
	if !data.Applied || !data.Plan.HasChanges || data.Apply.Operation != "apply" || len(data.Apply.Applied) != 3 {
		t.Errorf("data = %s", env.Data)
	}
}

func TestApplyNoChanges(t *testing.T) {
	f := newFake(t)
	f.allow("apply")
	f.can("plan", "", 0)
	env, r := runAgent(t, "apply")
	if r.exit != 0 || len(f.calls()) != 1 || !strings.Contains(string(env.Data), `"applied": false`) {
		t.Errorf("exit=%d calls=%v data=%s", r.exit, f.calls(), env.Data)
	}
	_ = os.Remove(f.log)
	r = run(t, "", "apply")
	if r.exit != 0 || len(f.calls()) != 1 || !strings.Contains(r.stdout, "변경 사항이 없어") {
		t.Errorf("사람 모드 exit=%d stdout=%q", r.exit, r.stdout)
	}
}

func TestApplySavedPlan(t *testing.T) {
	f := newFake(t)
	f.allow("apply")
	f.can("show", "Terraform will perform the following actions:\n", 0)
	f.canFile("apply", "apply-stream.jsonl", 0)

	// 사람 모드: 계획을 보여 주고(show), 답 n이면 적용하지 않는다.
	r := run(t, "n\n", "--dir", "d", "apply", "p.tfplan")
	calls := f.calls()
	if r.exit != 0 || len(calls) != 1 || joinArgv(calls[0]) != "-chdir=d show -no-color p.tfplan" {
		t.Fatalf("n: exit=%d calls=%v", r.exit, calls)
	}
	_ = os.Remove(f.log)
	r = run(t, "y\n", "--dir", "d", "apply", "p.tfplan")
	calls = f.calls()
	if r.exit != 0 || len(calls) != 2 || joinArgv(calls[1]) != "-chdir=d apply -no-color -input=false p.tfplan" {
		t.Errorf("y: exit=%d calls=%v", r.exit, calls)
	}
	// 계획 파일과 --var는 함께 줄 수 없다.
	env, r := runAgent(t, "apply", "p.tfplan", "--var", "a=1")
	if r.exit != 2 || env.Error.Code != "usage" {
		t.Errorf("usage: exit=%d env=%+v", r.exit, env)
	}
}

func TestDestroyOpen(t *testing.T) {
	f := newFake(t)
	f.allow("destroy")
	f.canFile("plan", "plan-stream.jsonl", 2)
	f.canFile("apply", "apply-stream.jsonl", 0)
	_, r := runAgent(t, "destroy", "--target", "a.b")
	calls := f.calls()
	if r.exit != 0 || len(calls) != 2 {
		t.Fatalf("exit=%d calls=%v", r.exit, calls)
	}
	if !strings.Contains(joinArgv(calls[0]), "plan -no-color -input=false -json -detailed-exitcode -out=") ||
		!strings.Contains(joinArgv(calls[0]), " -destroy -target=a.b") || calls[1][0] != "apply" {
		t.Errorf("calls = %v", calls)
	}
}

func TestGuardedOpen(t *testing.T) {
	cases := []struct {
		allow string
		args  []string
		want  string
	}{
		{"import", []string{"import", "--var", "a=1", "aws_instance.a", "i-1"}, "import -no-color -input=false -var=a=1 aws_instance.a i-1"},
		{"state rm", []string{"state", "rm", "a.b"}, "state rm -no-color a.b"},
		{"state mv", []string{"state", "mv", "a.b", "a.c"}, "state mv -no-color a.b a.c"},
		{"state push", []string{"state", "push", "s.tfstate"}, "state push -no-color s.tfstate"},
		{"state replace-provider", []string{"state", "replace-provider", "a/b", "c/d"}, "state replace-provider -no-color -auto-approve a/b c/d"},
		{"taint", []string{"taint", "a.b"}, "taint -no-color a.b"},
		{"force-unlock", []string{"force-unlock", "abc"}, "force-unlock -no-color -force abc"},
		{"workspace delete", []string{"workspace", "delete", "dev"}, "workspace delete -no-color dev"},
	}
	for _, c := range cases {
		t.Run(c.allow, func(t *testing.T) {
			f := newFake(t)
			f.allow(c.allow)
			// 사람 모드, 답 n: 부르지 않는다.
			if r := run(t, "n\n", c.args...); r.exit != 0 || len(f.calls()) != 0 {
				t.Fatalf("n: exit=%d calls=%v", r.exit, f.calls())
			}
			// --yes
			if r := run(t, "", append(c.args, "--yes")...); r.exit != 0 || len(f.calls()) != 1 || joinArgv(f.calls()[0]) != c.want {
				t.Errorf("--yes: exit=%d calls=%v", r.exit, f.calls())
			}
			// --agent
			_ = os.Remove(f.log)
			env, r := runAgent(t, c.args...)
			if r.exit != 0 || env.Status != "success" || len(f.calls()) != 1 {
				t.Errorf("agent: exit=%d env=%+v calls=%v", r.exit, env, f.calls())
			}
		})
	}
}

func TestNotFound(t *testing.T) {
	newFake(t)
	t.Setenv("TERRAFORM_CLI_BIN", filepath.Join(t.TempDir(), "nope"))
	env, r := runAgent(t, "version")
	if r.exit != 4 || env.Error.Code != "not_found" {
		t.Errorf("exit=%d env=%+v", r.exit, env)
	}
	// --terraform-bin이 환경변수보다 앞선다.
	env, r = runAgent(t, "--terraform-bin", "/nonexistent/terraform", "plan")
	if r.exit != 4 || !strings.Contains(env.Error.Message, "/nonexistent/terraform") {
		t.Errorf("exit=%d env=%+v", r.exit, env)
	}
}

func TestUsage(t *testing.T) {
	newFake(t)
	env, r := runAgent(t, "state", "show")
	if r.exit != 2 || env.Error.Code != "usage" {
		t.Errorf("인자 없음 exit=%d env=%+v", r.exit, env)
	}
	env, r = runAgent(t, "plan", "--nope")
	if r.exit != 2 || env.Error.Code != "usage" {
		t.Errorf("모르는 플래그 exit=%d env=%+v", r.exit, env)
	}
	r = run(t, "", "plan", "--destroy", "--refresh-only")
	if r.exit != 2 || r.stdout != "" || r.stderr == "" {
		t.Errorf("사람 모드 exit=%d stdout=%q stderr=%q", r.exit, r.stdout, r.stderr)
	}
}

func TestHelp(t *testing.T) {
	r := run(t, "", "--help")
	for _, sub := range []string{"apply", "destroy", "plan", "state", "workspace", "force-unlock"} {
		if !strings.Contains(r.stdout, sub) {
			t.Errorf("--help에 %s가 없다", sub)
		}
	}
}
