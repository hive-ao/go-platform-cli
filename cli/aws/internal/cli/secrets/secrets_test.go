// @author Seok Kyun. Choi.
// @since 2026-10-27
package secrets

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/hive-ao/go-platform-cli/cli/aws/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/aws/internal/output"
	awscli "github.com/hive-ao/go-integrations-sdk/pkg/aws"
)

func TestListRows(t *testing.T) {
	r := listResult{[]awscli.Secret{
		{Name: "abfi/dev/application", Description: "d", LastChanged: time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)},
		{Name: "x"},
	}}
	rows := r.Rows()
	if len(rows) != 2 || len(rows[0]) != len(r.Header()) {
		t.Fatalf("Rows() = %v", rows)
	}
	if rows[0][2] == "" || rows[1][2] != "" {
		t.Errorf("rows = %v", rows)
	}
}

func TestBuildValue(t *testing.T) {
	const doc = `{"A":"plain","N":12,"O":{"x": 1},"B":true}`
	cases := []struct {
		name, key, want string
	}{
		{"전체", "", doc},
		{"문자열 키", "A", "plain"},
		{"숫자 키", "N", "12"},
		{"객체 키", "O", `{"x":1}`},
		{"불리언 키", "B", "true"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res, err := buildValue(awscli.SecretValue{Name: "n", VersionID: "v", SecretString: doc}, tc.key)
			if err != nil {
				t.Fatal(err)
			}
			if res.Value != tc.want || res.Key != tc.key {
				t.Errorf("res = %+v", res)
			}
		})
	}
}

func TestBuildValueErrorsHideValue(t *testing.T) {
	const secret = "TOP-SECRET-VALUE"
	cases := []struct {
		name string
		v    awscli.SecretValue
		key  string
	}{
		{"JSON 아님", awscli.SecretValue{SecretString: secret}, "A"},
		{"키 없음", awscli.SecretValue{SecretString: `{"A":"` + secret + `"}`}, "Z"},
		{"바이너리", awscli.SecretValue{Binary: true}, ""},
		{"빈 값", awscli.SecretValue{}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := buildValue(tc.v, tc.key)
			var ae *cliutil.ArgError
			if !errors.As(err, &ae) {
				t.Fatalf("err = %v, want ArgError", err)
			}
			if cliutil.ExitCode(err) != 3 {
				t.Errorf("exit = %d", cliutil.ExitCode(err))
			}
			if strings.Contains(err.Error(), secret) {
				t.Errorf("error leaks value: %v", err)
			}
		})
	}
}

func TestValueHumanOutputIsBare(t *testing.T) {
	var buf bytes.Buffer
	if err := output.Write(&buf, output.FormatHuman, valueResult{Name: "n", Value: "abc"}); err != nil {
		t.Fatal(err)
	}
	if buf.String() != "abc\n" {
		t.Errorf("out = %q", buf.String())
	}
}
