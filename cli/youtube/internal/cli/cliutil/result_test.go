// @author Seok Kyun. Choi.
// @since 2026-10-09
package cliutil

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/hive-ao/go-platform-cli/cli/youtube/internal/config"
)

type item struct {
	ID string `json:"id"`
}

func TestWriteResultShapes(t *testing.T) {
	list := List("videos", []item{{"a"}}, []string{"ID"}, [][]string{{"a"}})

	var buf bytes.Buffer
	if err := WriteResult(&buf, &config.Config{Agent: config.Agent{Enabled: true}, Output: config.Output{Format: "human"}}, list, &Meta{Total: 1}); err != nil {
		t.Fatal(err)
	}
	var env struct {
		Status string
		Data   map[string][]item
		Meta   Meta
	}
	if err := json.Unmarshal(buf.Bytes(), &env); err != nil {
		t.Fatalf("%v: %s", err, buf.String())
	}
	if env.Status != "success" || env.Data["videos"][0].ID != "a" || env.Meta.Total != 1 {
		t.Fatalf("agent list envelope: %+v", env)
	}

	buf.Reset()
	_ = WriteResult(&buf, &config.Config{Output: config.Output{Format: "human"}}, list, nil)
	if !strings.HasPrefix(buf.String(), "ID") || !strings.Contains(buf.String(), "a") {
		t.Fatalf("human table: %q", buf.String())
	}

	buf.Reset()
	_ = WriteResult(&buf, &config.Config{Output: config.Output{Format: "yaml"}}, View(item{"x"}, "ID", "x"), nil)
	if !strings.Contains(buf.String(), "id: x") {
		t.Fatalf("yaml view: %q", buf.String())
	}
}

func TestCellFoldsAndTruncates(t *testing.T) {
	if got := Cell("a\n\nb  c", 20); got != "a b c" {
		t.Fatalf("fold: %q", got)
	}
	if got := Cell("가나다라마바사", 4); got != "가나다…" {
		t.Fatalf("truncate: %q", got)
	}
}
