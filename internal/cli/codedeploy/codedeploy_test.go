// @author Seok Kyun. Choi.
// @since 2026-10-18
package codedeploy

import (
	"testing"
	"time"

	awscli "github.com/hive-ao/go-integrations-sdk/pkg/aws"
)

func TestDeploymentsRows(t *testing.T) {
	created := time.Date(2026, 10, 18, 9, 0, 0, 0, time.UTC)
	r := deploymentsResult{[]awscli.CodeDeployDeployment{
		{ID: "d-1", Status: "Failed", CreateTime: &created, Creator: "user", Revision: "S3 b/k", ErrorCode: "SCRIPT_FAILED", ErrorMessage: "boom"},
		{ID: "d-2", Status: "InProgress"},
	}}
	rows := r.Rows()
	if len(rows) != 2 || len(rows[0]) != len(r.Header()) {
		t.Fatalf("Rows() = %v", rows)
	}
	if rows[0][2] == "" || rows[0][3] != "" || rows[0][6] != "SCRIPT_FAILED: boom" {
		t.Errorf("rows[0] = %v", rows[0])
	}
	if rows[1][2] != "" || rows[1][6] != "" {
		t.Errorf("rows[1] = %v", rows[1])
	}
}
