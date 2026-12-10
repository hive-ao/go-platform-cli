// @author Seok Kyun. Choi.
// @since 2026-12-10
package cliutil

import (
	"io"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/hive-ao/go-platform-cli/cli/telegram/internal/config"
	"github.com/hive-ao/go-platform-cli/pkg/output"
)

// Table은 헤더와 줄로 된 output.Tabler다.
type Table struct {
	Cols []string
	Data [][]string
}

// Header·Rows는 output.Tabler를 만족한다.
func (t Table) Header() []string { return t.Cols }
func (t Table) Rows() [][]string { return t.Data }

// KV는 객체 하나를 FIELD·VALUE 두 열로 보이는 Table이다.
func KV(pairs ...string) Table {
	t := Table{Cols: []string{"FIELD", "VALUE"}}
	for i := 0; i+1 < len(pairs); i += 2 {
		t.Data = append(t.Data, []string{pairs[i], pairs[i+1]})
	}
	return t
}

// WriteResultH는 WriteResult와 같되, 사람이 보는 human 형식에서는 human 표로 그린다.
// json·yaml·에이전트 모드는 data를 그대로 쓴다.
func WriteResultH(w io.Writer, cfg *config.Config, data any, meta *Meta, human output.Tabler) error {
	if !cfg.Agent.Enabled && cfg.Output.Format == string(output.FormatHuman) && human != nil {
		return output.Write(w, output.FormatHuman, human)
	}
	return WriteResult(w, cfg, data, meta)
}

// Clip은 표 칸에 맞게 줄바꿈을 공백으로 바꾸고 n룬을 넘으면 …로 자른다.
func Clip(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	r := []rune(s)
	return string(r[:n-1]) + "…"
}

// Time은 유닉스 초를 사람이 읽는 시각으로 바꾼다(0이면 빈 문자열).
func Time(sec int64) string {
	if sec == 0 {
		return ""
	}
	return time.Unix(sec, 0).Format("2006-01-02 15:04")
}
