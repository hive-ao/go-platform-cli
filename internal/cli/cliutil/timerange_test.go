// @author Seok Kyun. Choi.
// @since 2026-08-23
package cliutil

import (
	"testing"
	"time"
)

func TestResolveTimeRange(t *testing.T) {
	t.Run("since alone sets start = now - since, end = now", func(t *testing.T) {
		before := time.Now()
		start, end, err := ResolveTimeRange(30*time.Minute, "", "")
		after := time.Now()
		if err != nil {
			t.Fatalf("ResolveTimeRange() unexpected error: %v", err)
		}
		if end.Before(before) || end.After(after) {
			t.Errorf("ResolveTimeRange() end = %v, want between %v and %v", end, before, after)
		}
		if got := end.Sub(start); got != 30*time.Minute {
			t.Errorf("ResolveTimeRange() end-start = %v, want 30m", got)
		}
	})

	t.Run("start overrides since, end defaults to now", func(t *testing.T) {
		before := time.Now()
		start, end, err := ResolveTimeRange(time.Hour, "2026-08-23T00:00:00Z", "")
		after := time.Now()
		if err != nil {
			t.Fatalf("ResolveTimeRange() unexpected error: %v", err)
		}
		want, _ := time.Parse(time.RFC3339, "2026-08-23T00:00:00Z")
		if !start.Equal(want) {
			t.Errorf("ResolveTimeRange() start = %v, want %v", start, want)
		}
		if end.Before(before) || end.After(after) {
			t.Errorf("ResolveTimeRange() end = %v, want between %v and %v", end, before, after)
		}
	})

	t.Run("start and end both given", func(t *testing.T) {
		start, end, err := ResolveTimeRange(0, "2026-08-23T00:00:00Z", "2026-08-23T01:00:00Z")
		if err != nil {
			t.Fatalf("ResolveTimeRange() unexpected error: %v", err)
		}
		wantStart, _ := time.Parse(time.RFC3339, "2026-08-23T00:00:00Z")
		wantEnd, _ := time.Parse(time.RFC3339, "2026-08-23T01:00:00Z")
		if !start.Equal(wantStart) || !end.Equal(wantEnd) {
			t.Errorf("ResolveTimeRange() = (%v, %v), want (%v, %v)", start, end, wantStart, wantEnd)
		}
	})

	t.Run("invalid start", func(t *testing.T) {
		if _, _, err := ResolveTimeRange(0, "not-a-time", ""); err == nil {
			t.Fatal("ResolveTimeRange() error = nil, want error")
		}
	})

	t.Run("invalid end", func(t *testing.T) {
		if _, _, err := ResolveTimeRange(0, "2026-08-23T00:00:00Z", "not-a-time"); err == nil {
			t.Fatal("ResolveTimeRange() error = nil, want error")
		}
	})
}
