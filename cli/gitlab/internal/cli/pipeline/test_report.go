// @author Seok Kyun. Choi.
// @since 2026-10-17
package pipeline

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
)

func newTestReportCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "test-report <id>",
		Short: "파이프라인 테스트 리포트(JUnit) 개수를 조회한다",
		Long: "파이프라인의 JUnit 테스트 리포트(artifacts:reports:junit) 합계와 스위트별 개수를 조회한다.\n" +
			"GitLab이 DB에 저장한 요약을 읽으므로 JUnit 아티팩트가 만료돼도 개수가 나온다.\n" +
			"리포트를 올리지 않은 파이프라인은 모든 개수가 0으로 나온다.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			project, err := cliutil.ProjectPath(cmd.Flags())
			if err != nil {
				return err
			}
			id, err := parseID("파이프라인 ID", args[0])
			if err != nil {
				return err
			}

			client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
			if err != nil {
				return err
			}

			r, err := api.GetPipelineTestReportSummary(cmd.Context(), client, project, id)
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newTestReportResult(r), nil)
		},
	}
}

// testCounts holds the count fields shared by a report and each of its
// suites; field names follow the GitLab API response.
type testCounts struct {
	TotalTime    float64 `json:"total_time" yaml:"total_time"`
	TotalCount   int     `json:"total_count" yaml:"total_count"`
	SuccessCount int     `json:"success_count" yaml:"success_count"`
	FailedCount  int     `json:"failed_count" yaml:"failed_count"`
	SkippedCount int     `json:"skipped_count" yaml:"skipped_count"`
	ErrorCount   int     `json:"error_count" yaml:"error_count"`
}

// testSuiteResult is the per-suite counts of a test report (test cases are
// left out).
type testSuiteResult struct {
	Name       string `json:"name" yaml:"name"`
	testCounts `yaml:",inline"`
}

// testReportResult is the human/JSON/YAML view of a pipeline test report:
// the totals first, then the per-suite counts. TestSuites is never nil so
// JSON renders an empty report as [] rather than null.
type testReportResult struct {
	testCounts `yaml:",inline"`
	TestSuites []testSuiteResult `json:"test_suites" yaml:"test_suites"`
}

// newTestReportResult maps the test_report_summary response onto the
// output keys, which keep the /test_report field names (total_count, …).
func newTestReportResult(r *api.PipelineTestReportSummary) testReportResult {
	result := testReportResult{TestSuites: []testSuiteResult{}}
	if r == nil {
		return result
	}
	result.testCounts = testCounts{
		TotalTime:    r.Total.Time,
		TotalCount:   r.Total.Count,
		SuccessCount: r.Total.Success,
		FailedCount:  r.Total.Failed,
		SkippedCount: r.Total.Skipped,
		ErrorCount:   r.Total.Error,
	}
	for _, s := range r.TestSuites {
		result.TestSuites = append(result.TestSuites, testSuiteResult{
			Name: s.Name,
			testCounts: testCounts{
				TotalTime:    s.TotalTime,
				TotalCount:   s.TotalCount,
				SuccessCount: s.SuccessCount,
				FailedCount:  s.FailedCount,
				SkippedCount: s.SkippedCount,
				ErrorCount:   s.ErrorCount,
			},
		})
	}
	return result
}

// String renders testReportResult for human-mode output (used via fmt's %v):
// a totals line, then one line per suite.
func (r testReportResult) String() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Total:   %s", r.testCounts.summary())
	for _, s := range r.TestSuites {
		fmt.Fprintf(&b, "\n- %s: %s", s.Name, s.testCounts.summary())
	}
	return b.String()
}

func (c testCounts) summary() string {
	return fmt.Sprintf("%d (success %d, failed %d, skipped %d, error %d) %.2fs",
		c.TotalCount, c.SuccessCount, c.FailedCount, c.SkippedCount, c.ErrorCount, c.TotalTime)
}
