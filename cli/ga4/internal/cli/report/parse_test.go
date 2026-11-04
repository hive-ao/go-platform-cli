// @author Seok Kyun. Choi.
// @since 2026-10-09
package report

import (
	"reflect"
	"testing"

	"github.com/hive-ao/go-integrations-sdk/pkg/ga4"
)

func TestParseFilters(t *testing.T) {
	got, err := parseFilters([]string{"country==KR", "pagePath=~/blog", "eventName=^page_", "pageTitle==a=b"})
	if err != nil {
		t.Fatal(err)
	}
	want := []ga4.Filter{
		{Dimension: "country", Op: ga4.OpEquals, Value: "KR"},
		{Dimension: "pagePath", Op: ga4.OpContains, Value: "/blog"},
		{Dimension: "eventName", Op: ga4.OpBeginsWith, Value: "page_"},
		{Dimension: "pageTitle", Op: ga4.OpEquals, Value: "a=b"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	for _, bad := range []string{"country", "==KR", "country=KR"} {
		if _, err := parseFilters([]string{bad}); err == nil {
			t.Errorf("parseFilters(%q) expected error", bad)
		}
	}
}

func TestParseOrderBy(t *testing.T) {
	got, err := parseOrderBy([]string{"sessions:desc", "country", "date:asc"})
	if err != nil {
		t.Fatal(err)
	}
	want := []ga4.OrderBy{{Field: "sessions", Desc: true}, {Field: "country"}, {Field: "date"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	for _, bad := range []string{":desc", "sessions:up"} {
		if _, err := parseOrderBy([]string{bad}); err == nil {
			t.Errorf("parseOrderBy(%q) expected error", bad)
		}
	}
}
