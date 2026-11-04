// @author Seok Kyun. Choi.
// @since 2026-11-04
package tfjson

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// testdata는 terraform 1.9.8 실제 출력이다(terraform_data 리소스, sensitive 변수 "hunter2").

func read(t *testing.T, name string) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestParseStream_Plan(t *testing.T) {
	s := ParseStream(read(t, "plan-stream.jsonl"))
	if s.Operation != "plan" || s.Add != 1 || s.Change != 1 || s.Destroy != 1 || s.Import != 0 {
		t.Errorf("요약 = %+v", s)
	}
	if s.TerraformVersion != "1.9.8" {
		t.Errorf("버전 = %q", s.TerraformVersion)
	}
	got := map[string]string{}
	for _, c := range s.ResourceChanges {
		got[c.Address] = c.Action
	}
	want := map[string]string{"terraform_data.b": "update", "terraform_data.c": "delete", "terraform_data.d": "create"}
	if len(got) != len(want) {
		t.Fatalf("resource_changes = %+v", s.ResourceChanges)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s = %q, want %q", k, got[k], v)
		}
	}
	if len(s.Outputs) != 2 || s.Outputs[0].Name != "name" || !s.Outputs[1].Sensitive {
		t.Errorf("outputs = %+v", s.Outputs)
	}
	if len(s.Diagnostics) != 0 || len(s.Other) != 0 {
		t.Errorf("diagnostics = %+v other = %v", s.Diagnostics, s.Other)
	}
}

func TestParseStream_Apply(t *testing.T) {
	s := ParseStream(read(t, "apply-stream.jsonl"))
	if s.Operation != "apply" || s.Add != 1 || s.Change != 1 || s.Destroy != 1 {
		t.Errorf("요약 = %+v", s)
	}
	if len(s.Applied) != 3 {
		t.Fatalf("applied = %+v", s.Applied)
	}
	for _, a := range s.Applied {
		if a.Action == "create" && a.ID == "" {
			t.Errorf("생성된 리소스에 id가 없다: %+v", a)
		}
	}
}

func TestParseStream_Error(t *testing.T) {
	s := ParseStream(read(t, "plan-error.jsonl"))
	errs := Errors(s.Diagnostics)
	if len(errs) != 1 || errs[0].Summary != "Reference to undeclared input variable" || errs[0].Filename != "main.tf" || errs[0].Line != 2 {
		t.Errorf("오류 = %+v", errs)
	}
}

func TestParseStream_EmptyAndGarbage(t *testing.T) {
	s := ParseStream([]byte("Error parsing command-line flags\n\n{not json\n"))
	if s.ResourceChanges == nil || s.Diagnostics == nil {
		t.Error("빈 목록은 null이 아니라 []여야 한다")
	}
	if len(s.Other) != 2 {
		t.Errorf("other = %v", s.Other)
	}
	b, _ := json.Marshal(s)
	if !strings.Contains(string(b), `"resource_changes":[]`) {
		t.Errorf("JSON = %s", b)
	}
}

func TestParseValidate(t *testing.T) {
	v, err := ParseValidate(read(t, "validate-valid.json"))
	if err != nil || !v.Valid || len(v.Diagnostics) != 0 {
		t.Errorf("valid = %+v, %v", v, err)
	}
	v, err = ParseValidate(read(t, "validate-invalid.json"))
	if err != nil {
		t.Fatal(err)
	}
	if v.Valid || v.ErrorCount != 2 || len(v.Diagnostics) != 2 || v.Diagnostics[0].Summary != "Unclosed configuration block" || v.Diagnostics[0].Line != 1 {
		t.Errorf("invalid = %+v", v)
	}
	if _, err := ParseValidate([]byte("nope")); err == nil {
		t.Error("JSON이 아니면 오류여야 한다")
	}
}

func TestParseOutputs(t *testing.T) {
	outs, err := ParseOutputs(read(t, "output.json"), false)
	if err != nil {
		t.Fatal(err)
	}
	if len(outs) != 2 || outs[0].Name != "name" || outs[0].Value != "hello" || outs[0].Redacted {
		t.Errorf("name = %+v", outs)
	}
	if outs[1].Name != "pw" || outs[1].Value != Redacted || !outs[1].Redacted {
		t.Errorf("pw = %+v", outs[1])
	}
	outs, _ = ParseOutputs(read(t, "output.json"), true)
	if outs[1].Value != "hunter2" || outs[1].Redacted {
		t.Errorf("--show-sensitive pw = %+v", outs[1])
	}
}

func TestRedact(t *testing.T) {
	for _, name := range []string{"show-plan.json", "show-state.json"} {
		t.Run(name, func(t *testing.T) {
			raw := read(t, name)
			if !strings.Contains(string(raw), "hunter2") {
				t.Fatal("testdata에 비밀 값이 없어 검사가 의미 없다")
			}
			v, err := Decode(raw)
			if err != nil {
				t.Fatal(err)
			}
			b, _ := json.Marshal(Redact(v))
			out := string(b)
			// terraform_data.a의 output 속성은 terraform이 sensitive로 표시하지 않는다(알려진 한계).
			// 그 속성을 뺀 나머지에 비밀 값이 남으면 안 된다.
			out = strings.ReplaceAll(out, `"output":"hunter2"`, "")
			if strings.Contains(out, "hunter2") {
				t.Errorf("비밀 값이 남았다: %s", out)
			}
			if !strings.Contains(out, Redacted) || !strings.Contains(out, "plain2") {
				t.Errorf("가림·보존이 맞지 않다: %s", out)
			}
		})
	}
}

func TestFindResource(t *testing.T) {
	v, _ := Decode(read(t, "show-state.json"))
	r := FindResource(v, "terraform_data.b")
	if r == nil || r["name"] != "b" {
		t.Errorf("찾기 = %v", r)
	}
	if FindResource(v, "terraform_data.zzz") != nil {
		t.Error("없는 주소가 찾아졌다")
	}
	child := map[string]any{"values": map[string]any{"root_module": map[string]any{
		"child_modules": []any{map[string]any{"resources": []any{map[string]any{"address": "module.m.x.y"}}}},
	}}}
	if FindResource(child, "module.m.x.y") == nil {
		t.Error("자식 모듈 리소스를 못 찾았다")
	}
}

func TestParseWorkspaces(t *testing.T) {
	ws := ParseWorkspaces([]byte("  default\n* dev\n\n"))
	if len(ws) != 2 || ws[0].Name != "default" || ws[0].Current || ws[1].Name != "dev" || !ws[1].Current {
		t.Errorf("workspaces = %+v", ws)
	}
}
