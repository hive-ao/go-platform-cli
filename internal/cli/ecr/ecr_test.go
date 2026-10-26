// @author Seok Kyun. Choi.
// @since 2026-10-26
package ecr

import (
	"testing"
	"time"

	awscli "github.com/hive-ao/go-integrations-sdk/pkg/aws"
)

func TestReposRows(t *testing.T) {
	created := time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)
	r := reposResult{[]awscli.ECRRepository{
		{Name: "a/b", URI: "x/a/b", CreatedAt: &created, TagMutability: "MUTABLE", ScanOnPush: true, Found: true},
		{Name: "gone"},
	}}
	rows := r.Rows()
	if len(rows) != 2 || len(rows[0]) != len(r.Header()) {
		t.Fatalf("Rows() = %v", rows)
	}
	if rows[0][1] != "true" || rows[0][3] == "" || rows[0][5] != "true" {
		t.Errorf("rows[0] = %v", rows[0])
	}
	if rows[1][1] != "false" || rows[1][2] != "" || rows[1][3] != "" {
		t.Errorf("rows[1] = %v", rows[1])
	}
}

func TestImagesRows(t *testing.T) {
	pushed := time.Date(2026, 10, 2, 0, 0, 0, 0, time.UTC)
	r := imagesResult{[]awscli.ECRImage{
		{Digest: "sha256:aa", Tags: []string{"v1", "latest"}, PushedAt: &pushed, SizeBytes: 10},
		{Digest: "sha256:bb"},
	}}
	rows := r.Rows()
	if len(rows) != 2 || len(rows[0]) != len(r.Header()) {
		t.Fatalf("Rows() = %v", rows)
	}
	if rows[0][1] != "v1,latest" || rows[0][0] == "" || rows[0][3] != "10" {
		t.Errorf("rows[0] = %v", rows[0])
	}
	if rows[1][0] != "" || rows[1][1] != "" {
		t.Errorf("rows[1] = %v", rows[1])
	}
}
