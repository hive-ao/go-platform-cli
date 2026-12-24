// @author Seok Kyun. Choi.
// @since 2026-12-24
package cliutil

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEnableHTTPDebug_MasksSecretsInResponse(t *testing.T) {
	const secret = "dummy-s3cret"
	variable := `{"key":"DUMMY_KEY","value":"` + secret + `","variable_type":"env_var","protected":true}`
	trigger := `{"id":7,"token":"` + secret + `","owner":{"runners_token":"` + secret + `"}}`
	tests := []struct {
		name, path, body string
		want             []string
	}{
		{"변수 목록", "/api/v4/projects/g%2Fp/variables", "[" + variable + "]", []string{"DUMMY_KEY"}},
		{"변수 한 건·수정", "/api/v4/groups/g/variables/DUMMY_KEY", variable, []string{"DUMMY_KEY"}},
		{"인스턴스 변수", "/api/v4/admin/ci/variables", "[" + variable + "]", []string{"DUMMY_KEY"}},
		{"값만 있는 변수 응답", "/api/v4/projects/1/variables/K", `{"value":"` + secret + `"}`, nil},
		{"트리거", "/api/v4/projects/1/triggers", "[" + trigger + "]", []string{`"id":7`}},
		{"예약 파이프라인", "/api/v4/projects/1/pipeline_schedules/3", `{"id":3,"variables":[` + variable + `]}`, []string{"DUMMY_KEY", `"id":3`}},
		{"JSON이 아닌 변수 응답", "/api/v4/projects/1/variables", "value=" + secret, []string{"본문을 생략"}},
		{"잘린 트리거 응답", "/api/v4/projects/1/triggers", `[{"token":"` + secret, []string{"본문을 생략"}},
		{"JSON 뒤에 덧붙은 응답", "/api/v4/projects/1/variables", `{} ` + variable, []string{"본문을 생략"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				_, _ = io.WriteString(w, tt.body)
			}))
			defer server.Close()
			var buf bytes.Buffer
			t.Cleanup(EnableHTTPDebug(&buf))

			resp, err := http.Get(server.URL + tt.path)
			if err != nil {
				t.Fatalf("Get: %v", err)
			}
			got, err := io.ReadAll(resp.Body)
			_ = resp.Body.Close()
			if err != nil || string(got) != tt.body {
				t.Errorf("받은 본문이 바뀜: %v %q", err, got)
			}
			out := buf.String()
			if strings.Contains(out, secret) {
				t.Errorf("값이 보임:\n%s", out)
			}
			for _, want := range append(tt.want, "200 OK") {
				if !strings.Contains(out, want) {
					t.Errorf("%q 없음:\n%s", want, out)
				}
			}
		})
	}
}

func TestMaskBody_LeavesOtherResponsesAsIs(t *testing.T) {
	for _, body := range []string{
		`{"value":"<v>","count":10000000000000001}`,
		`plain trace text`,
	} {
		if got := maskBody("/api/v4/projects/1/issues", []byte(body)); got != body {
			t.Errorf("maskBody = %q, want %q", got, body)
		}
	}
}
