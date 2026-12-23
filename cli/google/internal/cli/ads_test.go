package cli

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/hive-ao/go-platform-cli/cli/google/internal/cli/cliutil"
)

func TestAdsCommands(t *testing.T) {
	resp := ""
	e := setup(t, func(w http.ResponseWriter, c call) { io.WriteString(w, resp) })
	check := func(want []string, args ...string) {
		t.Helper()
		out, err := run(t, append([]string{"--agent", "ads"}, args...)...)
		if err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		compact := strings.NewReplacer("\n", "", " ", "").Replace(out)
		for _, w := range want {
			if !strings.Contains(compact, w) {
				t.Fatalf("%v: 출력에 %s 없음\n%s", args, w, out)
			}
		}
	}

	resp = `{"resourceNames":["customers/111","customers/222"]}`
	check([]string{`"id":"111"`, `"id":"222"`}, "accounts")
	if c := e.last(); c.Method != "GET" || c.Path != "/ads/customers:listAccessibleCustomers" {
		t.Fatalf("계정 요청: %v", c)
	}
	resp = `{}`
	check([]string{`"accounts":[]`}, "accounts")

	resp = `{"results":[{"customerClient":{"id":"333","descriptiveName":"하위","level":"1","currencyCode":"KRW"}}],"nextPageToken":"n2"}`
	check([]string{`"id":"333"`, `"level":1`, `"nextPageToken":"n2"`, `"truncated":true`}, "accounts", "--under", "111-000", "--page-token", "p1")
	if c := e.last(); c.Method != "POST" || c.Path != "/ads/customers/111000/googleAds:search" || !strings.Contains(string(c.Body), `"pageToken":"p1"`) {
		t.Fatalf("하위 계정 요청: %v %s", c, c.Body)
	}

	resp = `{"results":[{"campaign":{"id":"7","name":"봄","status":"ENABLED"},"campaignBudget":{"amountMicros":"10000000000"},"customer":{"currencyCode":"KRW"}}]}`
	check([]string{`"budget":10000`, `"currencyCode":"KRW"`}, "campaigns", "333")

	resp = `{"results":[{"campaign":{"id":"7","name":"봄"},"customer":{"currencyCode":"USD"},"metrics":{"impressions":"100","clicks":"3","costMicros":"1234567","conversions":1.5}},{"campaign":{"id":"8"},"metrics":{}}]}`
	check([]string{`"cost":1.234567`, `"costMicros":1234567`, `"clicks":3`, `"conversions":1.5`, `"cost":0`}, "report", "333", "--from", "2026-12-01", "--to", "2026-12-20")
	if c := e.last(); !strings.Contains(string(c.Body), "BETWEEN '2026-12-01' AND '2026-12-20'") {
		t.Fatalf("실적 요청: %s", c.Body)
	}
	resp = `{}`
	check([]string{`"rows":[]`}, "report", "333", "--from", "2026-12-01", "--to", "2026-12-20", "--by", "date")

	resp = `{"results":[{"metrics":{"costMicros":"2500000"}}],"fieldMask":"metrics.costMicros"}`
	check([]string{`"cost":2.5`, `"costMicros":"2500000"`}, "query", "333", "SELECT metrics.cost_micros FROM campaign")
	out, err := run(t, "ads", "query", "333", "SELECT metrics.cost_micros FROM campaign")
	if err != nil || !strings.Contains(out, "metrics.cost") || !strings.Contains(out, "2.5") {
		t.Fatalf("사람용 표: %v\n%s", err, out)
	}

	before := len(e.calls)
	for _, args := range [][]string{
		{"ads", "campaigns", "abc"},
		{"ads", "campaigns", "1/../2"},
		{"ads", "report", "333", "--from", "2026-12-01' OR", "--to", "2026-12-20"},
		{"ads", "report", "333", "--from", "2026-12-01", "--to", "2026-12-20", "--by", "x"},
	} {
		if _, err := run(t, args...); cliutil.ExitCode(err) != 3 {
			t.Fatalf("%v: %v", args, err)
		}
	}
	if len(e.calls) != before {
		t.Fatalf("잘못된 입력이 요청을 보냈다: %v", e.calls[before:])
	}
}

// 고치기 호출은 허용 목록을 다 열어도 나가지 않는다.
func TestAdsNeverWrites(t *testing.T) {
	e := setup(t, nil)
	e.open(t, "api POST", "api PUT", "api PATCH", "api DELETE")
	for _, args := range [][]string{
		{"api", "--api", "ads", "customers/1/campaigns:mutate", "-X", "POST"},
		{"api", "--api", "ads", "customers/1/googleAds:mutate", "-X", "POST"},
		{"api", "--api", "ads", "customers/1/googleAds:search", "-X", "POST"},
		{"api", "--api", "ads", "customers/1", "-X", "PUT"},
		{"api", "--api", "ads", "customers/1", "-X", "PATCH"},
		{"api", "--api", "ads", "customers/1", "-X", "DELETE"},
		{"api", "--api", "ads", "customers/1/campaigns:mutate", "-f", "$httpMethod=POST"},
	} {
		_, err := run(t, args...)
		mustBlocked(t, err)
	}
	if len(e.calls) != 0 {
		t.Fatalf("광고 고치기가 요청을 보냈다: %v", e.calls)
	}
}

func TestAdsErrors(t *testing.T) {
	status, body := 0, ""
	setup(t, func(w http.ResponseWriter, c call) {
		w.WriteHeader(status)
		io.WriteString(w, body)
	})
	failure := func(code, grpc string, key, value string) string {
		return `{"error":{"code":` + code + `,"message":"The caller does not have permission","status":"` + grpc +
			`","details":[{"@type":"type.googleapis.com/google.ads.googleads.v26.errors.GoogleAdsFailure","errors":[{"errorCode":{"` + key + `":"` + value + `"},"message":"detail"}]}]}}`
	}
	for _, c := range []struct {
		name, body string
		status     int
		exit       int
		code, hint string
	}{
		{"권한 없음", failure("403", "PERMISSION_DENIED", "authorizationError", "USER_PERMISSION_DENIED"), 403, 7, `"forbidden"`, "--login-customer-id"},
		{"등급 모자람", failure("403", "PERMISSION_DENIED", "authorizationError", "CLOUD_PROJECT_NOT_APPROVED_FOR_PRODUCTION"), 403, 7, `"project_not_approved"`, "로그인 문제가 아니며"},
		{"하루 한도", failure("429", "RESOURCE_EXHAUSTED", "quotaError", "RESOURCE_EXHAUSTED"), 429, 5, `"quota"`, "로그인 문제가 아닙니다"},
		{"동의 없음", `{"error":{"code":403,"message":"Request had insufficient authentication scopes.","status":"PERMISSION_DENIED"}}`, 403, 7, `"forbidden"`, "auth login --services ads"},
	} {
		status, body = c.status, c.body
		_, err := run(t, "--agent", "ads", "campaigns", "1")
		var buf strings.Builder
		cliutil.PrintAgentError(&buf, err)
		if cliutil.ExitCode(err) != c.exit || !strings.Contains(buf.String(), c.code) || !strings.Contains(buf.String(), c.hint) {
			t.Fatalf("%s: %d %s", c.name, cliutil.ExitCode(err), buf.String())
		}
		if strings.Contains(buf.String(), cliutil.AuthHint) {
			t.Fatalf("%s: 로그인 안내가 붙었다: %s", c.name, buf.String())
		}
	}
}
