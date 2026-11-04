// @author Seok Kyun. Choi.
// @since 2026-10-09
package report

import (
	"fmt"
	"strings"

	"github.com/hive-ao/go-platform-cli/cli/ga4/internal/cli/cliutil"
	"github.com/hive-ao/go-integrations-sdk/pkg/ga4"
)

// filterOps are the supported --filter operators; the leftmost one in the
// expression splits dimension from value.
var filterOps = []struct {
	token string
	op    string
}{
	{"==", ga4.OpEquals},
	{"=~", ga4.OpContains},
	{"=^", ga4.OpBeginsWith},
}

// parseFilters parses `<dimension>==<value>`, `<dimension>=~<substring>` and
// `<dimension>=^<prefix>` expressions. Several filters are ANDed.
func parseFilters(exprs []string) ([]ga4.Filter, error) {
	var out []ga4.Filter
	for _, e := range exprs {
		best, bestIdx := -1, -1
		for i, o := range filterOps {
			if idx := strings.Index(e, o.token); idx > 0 && (bestIdx < 0 || idx < bestIdx) {
				best, bestIdx = i, idx
			}
		}
		if best < 0 {
			return nil, &cliutil.ArgError{Err: fmt.Errorf("--filter %q: <차원>==<값> | <차원>=~<부분문자열> | <차원>=^<접두> 형식이어야 합니다", e)}
		}
		o := filterOps[best]
		dim := strings.TrimSpace(e[:bestIdx])
		if dim == "" {
			return nil, &cliutil.ArgError{Err: fmt.Errorf("--filter %q: 차원 이름이 비어 있습니다", e)}
		}
		out = append(out, ga4.Filter{Dimension: dim, Op: o.op, Value: e[bestIdx+len(o.token):]})
	}
	return out, nil
}

// parseOrderBy parses `<field>[:desc]` (also `:asc`).
func parseOrderBy(exprs []string) ([]ga4.OrderBy, error) {
	var out []ga4.OrderBy
	for _, e := range exprs {
		field, dir, _ := strings.Cut(strings.TrimSpace(e), ":")
		if field == "" {
			return nil, &cliutil.ArgError{Err: fmt.Errorf("--order-by %q: 필드 이름이 비어 있습니다", e)}
		}
		switch strings.ToLower(dir) {
		case "", "asc":
			out = append(out, ga4.OrderBy{Field: field})
		case "desc":
			out = append(out, ga4.OrderBy{Field: field, Desc: true})
		default:
			return nil, &cliutil.ArgError{Err: fmt.Errorf("--order-by %q: 방향은 :desc 또는 :asc입니다", e)}
		}
	}
	return out, nil
}
