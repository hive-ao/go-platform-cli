// @author Seok Kyun. Choi.
// @since 2026-10-10
package cliutil

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
)

func TestPrintAgentError(t *testing.T) {
	cases := []struct {
		err  error
		code string
		exit int
	}{
		{&ArgError{Err: errors.New("x")}, "invalid_argument", 3},
		{fmt.Errorf("wrap: %w", &NotFoundError{Err: errors.New("x")}), "not_found", 4},
		{errors.New("x"), "error", 1},
	}
	for _, c := range cases {
		var buf bytes.Buffer
		PrintAgentError(&buf, c.err)
		var got struct {
			Status string `json:"status"`
			Error  struct{ Code, Message string }
		}
		if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if got.Status != "error" || got.Error.Code != c.code || ExitCode(c.err) != c.exit {
			t.Errorf("%v: got %+v exit %d", c.err, got, ExitCode(c.err))
		}
	}
}

func TestResolveAgent(t *testing.T) {
	if !ResolveAgent([]string{"--agent", "--json", "coverage"}) || ResolveAgent([]string{"coverage"}) {
		t.Error("ResolveAgent")
	}
}
