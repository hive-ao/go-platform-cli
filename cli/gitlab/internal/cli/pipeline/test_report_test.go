// @author Seok Kyun. Choi.
// @since 2026-10-17
package pipeline

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/output"
	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
)

func TestNewTestReportResult(t *testing.T) {
	t.Run("요약의 합계와 스위트별 개수를 옮긴다", func(t *testing.T) {
		r := &api.PipelineTestReportSummary{
			Total: api.PipelineTestReportSummaryTotal{Time: 1.5, Count: 5, Success: 3, Failed: 1, Skipped: 1},
			TestSuites: []api.PipelineTestReportSummarySuite{
				{Name: "unit", TotalTime: 1, TotalCount: 4, SuccessCount: 3, FailedCount: 1, BuildIDs: []int{7}},
				{Name: "e2e", TotalTime: 0.5, TotalCount: 1, SkippedCount: 1, ErrorCount: 0},
			},
		}
		got := newTestReportResult(r)
		if got.TotalTime != 1.5 || got.TotalCount != 5 || got.SuccessCount != 3 || got.FailedCount != 1 || got.SkippedCount != 1 || got.ErrorCount != 0 {
			t.Errorf("합계 = %+v", got.testCounts)
		}
		if len(got.TestSuites) != 2 {
			t.Fatalf("스위트 수 = %d, want 2", len(got.TestSuites))
		}
		if s := got.TestSuites[0]; s.Name != "unit" || s.TotalCount != 4 || s.FailedCount != 1 {
			t.Errorf("unit 스위트 = %+v", s)
		}
		if s := got.TestSuites[1]; s.Name != "e2e" || s.SkippedCount != 1 {
			t.Errorf("e2e 스위트 = %+v", s)
		}
	})

	t.Run("리포트가 없으면 0건이고 test_suites는 빈 배열", func(t *testing.T) {
		for _, r := range []*api.PipelineTestReportSummary{nil, {}} {
			got := newTestReportResult(r)
			if got.TotalCount != 0 || got.TestSuites == nil || len(got.TestSuites) != 0 {
				t.Errorf("빈 리포트 = %+v", got)
			}
		}
	})
}

func TestTestReportResult_Keys(t *testing.T) {
	b, err := json.Marshal(newTestReportResult(&api.PipelineTestReportSummary{
		TestSuites: []api.PipelineTestReportSummarySuite{{Name: "unit"}},
	}))
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	counts := []string{"total_time", "total_count", "success_count", "failed_count", "skipped_count", "error_count"}
	if got, want := sortedKeys(m), sorted(append([]string{"test_suites"}, counts...)); !slices.Equal(got, want) {
		t.Errorf("최상위 키 = %v, want %v", got, want)
	}
	suite := m["test_suites"].([]any)[0].(map[string]any)
	if got, want := sortedKeys(suite), sorted(append([]string{"name"}, counts...)); !slices.Equal(got, want) {
		t.Errorf("스위트 키 = %v, want %v", got, want)
	}
}

func sortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return sorted(keys)
}

func sorted(s []string) []string {
	s = slices.Clone(s)
	slices.Sort(s)
	return s
}

func TestTestReportResult_Output(t *testing.T) {
	r := newTestReportResult(&api.PipelineTestReportSummary{
		Total:      api.PipelineTestReportSummaryTotal{Count: 2, Success: 1, Failed: 1},
		TestSuites: []api.PipelineTestReportSummarySuite{{Name: "unit", TotalCount: 2, SuccessCount: 1, FailedCount: 1}},
	})

	t.Run("JSON은 GitLab 필드 이름을 평평하게 쓴다", func(t *testing.T) {
		b, err := json.Marshal(r)
		if err != nil {
			t.Fatal(err)
		}
		var m map[string]any
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatal(err)
		}
		for _, k := range []string{"total_time", "total_count", "success_count", "failed_count", "skipped_count", "error_count", "test_suites"} {
			if _, ok := m[k]; !ok {
				t.Errorf("JSON에 %q 없음: %s", k, b)
			}
		}
		suite := m["test_suites"].([]any)[0].(map[string]any)
		if suite["name"] != "unit" || suite["failed_count"] != float64(1) {
			t.Errorf("스위트 JSON = %v", suite)
		}
	})

	t.Run("빈 리포트의 test_suites는 null이 아니다", func(t *testing.T) {
		b, _ := json.Marshal(newTestReportResult(nil))
		if !strings.Contains(string(b), `"test_suites":[]`) {
			t.Errorf("JSON = %s", b)
		}
	})

	t.Run("YAML도 평평하다", func(t *testing.T) {
		b, err := yaml.Marshal(r)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(b), "total_count: 2") || !strings.Contains(string(b), "failed_count: 1") {
			t.Errorf("YAML = %s", b)
		}
	})

	t.Run("human은 합계 먼저, 스위트별 한 줄", func(t *testing.T) {
		var buf bytes.Buffer
		if err := output.Write(&buf, output.Format("human"), r); err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
		if len(lines) != 2 || !strings.HasPrefix(lines[0], "Total:   2 (success 1, failed 1") || !strings.HasPrefix(lines[1], "- unit: 2") {
			t.Errorf("human =\n%s", buf.String())
		}
	})
}
