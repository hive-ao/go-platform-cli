// @author Seok Kyun. Choi.
// @since 2026-11-04
package runner

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestParseLines(t *testing.T) {
	rows, err := ParseLines([]byte("{\"ID\":\"a\",\"Size\":1}\n\n{\"ID\":\"b\"}\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[0]["ID"] != "a" || rows[0]["Size"] != json.Number("1") || rows[1]["ID"] != "b" {
		t.Errorf("rows = %v", rows)
	}

	// older compose ps --format json: one array
	rows, err = ParseLines([]byte(`[{"Name":"web"},{"Name":"db"}]`))
	if err != nil || len(rows) != 2 || rows[1]["Name"] != "db" {
		t.Errorf("rows = %v err = %v", rows, err)
	}

	rows, err = ParseLines([]byte("  \n"))
	if err != nil || rows == nil || len(rows) != 0 {
		t.Errorf("빈 출력: rows = %#v err = %v", rows, err)
	}

	if _, err := ParseLines([]byte("{\"ID\":\"a\"}\nnot json\n")); err == nil || !strings.Contains(err.Error(), "2번째 줄") {
		t.Errorf("err = %v", err)
	}
}

func TestParseDoc(t *testing.T) {
	v, err := ParseDoc([]byte(`[{"Id":"abc","Size":12345678901234567}]`))
	if err != nil {
		t.Fatal(err)
	}
	out, _ := json.Marshal(v)
	if string(out) != `[{"Id":"abc","Size":12345678901234567}]` {
		t.Errorf("숫자가 바뀌었다: %s", out)
	}
	if _, err := ParseDoc([]byte("{} trailing")); err == nil {
		t.Error("뒤에 붙은 내용을 받았다")
	}
}

func TestParseTop(t *testing.T) {
	in := "UID                 PID                 PPID                C                   STIME               TTY                 TIME                CMD\n" +
		"root                15846               15821               2                   15:44               ?                   00:00:00            sleep 300\n" +
		"root                15900               15846               0                   15:45               ?                   00:00:00            sh -c echo a b\n"
	top := ParseTop([]byte(in))
	if len(top.Titles) != 8 || top.Titles[7] != "CMD" {
		t.Errorf("titles = %q", top.Titles)
	}
	want := [][]string{
		{"root", "15846", "15821", "2", "15:44", "?", "00:00:00", "sleep 300"},
		{"root", "15900", "15846", "0", "15:45", "?", "00:00:00", "sh -c echo a b"},
	}
	if !reflect.DeepEqual(top.Processes, want) {
		t.Errorf("processes = %q", top.Processes)
	}
	if empty := ParseTop(nil); empty.Titles == nil || empty.Processes == nil {
		t.Errorf("빈 출력이 null이 된다: %#v", empty)
	}
}

func TestParsePort(t *testing.T) {
	got := ParsePort([]byte("80/tcp -> 0.0.0.0:8080\n80/tcp -> [::]:8080\n"))
	want := []Port{{"80/tcp", "0.0.0.0", "8080"}, {"80/tcp", "::", "8080"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v", got)
	}
	// docker port <c> 80 prints only the host side
	if got := ParsePort([]byte("0.0.0.0:8080\n")); !reflect.DeepEqual(got, []Port{{"", "0.0.0.0", "8080"}}) {
		t.Errorf("got %+v", got)
	}
	if got := ParsePort(nil); got == nil {
		t.Error("빈 출력이 null이 된다")
	}
}

func TestParseDiff(t *testing.T) {
	got := ParseDiff([]byte("C /etc\nA /etc/new file\nD /tmp/x\n"))
	want := []Change{{"C", "/etc"}, {"A", "/etc/new file"}, {"D", "/tmp/x"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v", got)
	}
}

func TestTail(t *testing.T) {
	var b strings.Builder
	for i := 0; i < 30; i++ {
		b.WriteString("line\n")
	}
	b.WriteString("last\n")
	got := Tail([]byte(b.String()))
	if strings.Count(got, "\n") != 19 || !strings.HasSuffix(got, "last") {
		t.Errorf("tail = %q", got)
	}
	if got := Tail([]byte(strings.Repeat("x", 5000))); len(got) > 2010 {
		t.Errorf("길이 %d", len(got))
	}
}
