// @author Seok Kyun. Choi.
// @since 2026-08-23
package cliutil

import (
	"fmt"
	"time"
)

// ResolveTimeRange resolves a [start, end) range from either an absolute
// --start (with optional --end, defaulting to now) or a relative --since
// duration (start = now - since, end = now). --start takes precedence over
// --since when both are given. Shared by every command that offers this
// pair of flags (loki, prometheus, annotation, tempo).
func ResolveTimeRange(since time.Duration, startStr, endStr string) (start, end time.Time, err error) {
	now := time.Now()

	if startStr != "" {
		start, err = time.Parse(time.RFC3339, startStr)
		if err != nil {
			return time.Time{}, time.Time{}, fmt.Errorf("--start를 파싱할 수 없습니다 (RFC3339 형식 필요): %w", err)
		}
		end = now
		if endStr != "" {
			end, err = time.Parse(time.RFC3339, endStr)
			if err != nil {
				return time.Time{}, time.Time{}, fmt.Errorf("--end를 파싱할 수 없습니다 (RFC3339 형식 필요): %w", err)
			}
		}
		return start, end, nil
	}

	return now.Add(-since), now, nil
}
