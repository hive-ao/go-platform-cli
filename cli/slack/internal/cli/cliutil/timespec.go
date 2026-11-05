// @author Seok Kyun. Choi.
// @since 2026-11-05
package cliutil

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

var (
	slackTSPattern  = regexp.MustCompile(`^\d{9,10}(\.\d+)?$`)
	relativePattern = regexp.MustCompile(`^(\d+)([smhdw])$`)
)

// ParseTimeSpec converts a user-supplied time into a Slack ts string.
// Accepted: a Slack ts ("1712345678.000100"), a relative age counted back
// from now ("30m", "2h", "3d", "1w"), or RFC3339. Empty stays empty.
func ParseTimeSpec(s string, now time.Time) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", nil
	}
	if slackTSPattern.MatchString(s) {
		return s, nil
	}
	if m := relativePattern.FindStringSubmatch(s); m != nil {
		n, _ := strconv.Atoi(m[1])
		unit := map[string]time.Duration{
			"s": time.Second, "m": time.Minute, "h": time.Hour,
			"d": 24 * time.Hour, "w": 7 * 24 * time.Hour,
		}[m[2]]
		return formatTS(now.Add(-time.Duration(n) * unit)), nil
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return "", fmt.Errorf("시간 형식을 알 수 없습니다 %q — Slack ts, 2h/3d 같은 상대 시간, RFC3339 중 하나를 쓰세요", s)
	}
	return formatTS(t), nil
}

func formatTS(t time.Time) string {
	return fmt.Sprintf("%d.%06d", t.Unix(), t.Nanosecond()/1000)
}

// Truncate cuts text to max runes, appending "…" when it cut. max <= 0
// disables cutting. The bool reports whether text was cut.
func Truncate(text string, max int) (string, bool) {
	if max <= 0 || utf8.RuneCountInString(text) <= max {
		return text, false
	}
	return string([]rune(text)[:max]) + "…", true
}
