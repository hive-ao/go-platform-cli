// @author Seok Kyun. Choi.
// @since 2026-12-10
package cli

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/apple/internal/cli/cliutil"
)

func newCalendarCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "calendar",
		Short: "Calendar 앱: 캘린더·일정 읽기, 일정 만들기",
		Long:  "Calendar 앱을 osascript로 부른다(EventKit·cgo 없음). 처음 쓸 때 macOS가 Calendar 제어 허용 창을 띄운다. 삭제 명령은 없다.",
	}
	ev := &cobra.Command{Use: "events", Short: "일정 조회·생성"}
	ev.AddCommand(newEventsListCmd(), newEventsCreateCmd())
	cmd.AddCommand(newCalendarsCmd(), ev)
	return cmd
}

func newCalendarsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "캘린더 목록",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			rows, err := scriptRows(cmd, "calendar list", "Calendar", calendarListJS)
			if err != nil {
				return err
			}
			return emitRows(cmd, rows, []column{{"CALENDAR", "calendar"}, {"WRITABLE", "writable"}, {"ID", "id"}})
		},
	}
}

func newEventsListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "기간 안에 시작하는 일정 (시작 시각 순)",
		Long:  "--from·--to는 RFC3339(2026-12-10T09:00:00+09:00) 또는 날짜(2026-12-10, 로컬 자정). 기본은 지금부터 7일.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cal, _ := cmd.Flags().GetString("calendar")
			limit, _ := cmd.Flags().GetInt("limit")
			if err := checkLimit(limit); err != nil {
				return err
			}
			from, to := time.Now(), time.Now().AddDate(0, 0, 7)
			var err error
			if s, _ := cmd.Flags().GetString("from"); s != "" {
				if from, err = parseTime("--from", s); err != nil {
					return err
				}
			}
			if s, _ := cmd.Flags().GetString("to"); s != "" {
				if to, err = parseTime("--to", s); err != nil {
					return err
				}
			}
			if !to.After(from) {
				return cliutil.Usagef("--to는 --from보다 뒤여야 합니다")
			}
			rows, err := scriptRows(cmd, "calendar events list", "Calendar", eventsListJS, cal, from.UTC().Format(time.RFC3339), to.UTC().Format(time.RFC3339), strconv.Itoa(limit))
			if err != nil {
				return err
			}
			return emitRows(cmd, rows, []column{{"START", "start"}, {"END", "end"}, {"CALENDAR", "calendar"}, {"TITLE", "title"}})
		},
	}
	cmd.Flags().String("calendar", "", "캘린더 이름 (없으면 전부)")
	cmd.Flags().String("from", "", "시작 (기본: 지금)")
	cmd.Flags().String("to", "", "끝 (기본: 7일 뒤)")
	cmd.Flags().Int("limit", 100, "가져올 개수 (1~500)")
	return cmd
}

func newEventsCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create",
		Short: "일정을 만든다",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cal, _ := cmd.Flags().GetString("calendar")
			title, _ := cmd.Flags().GetString("title")
			startS, _ := cmd.Flags().GetString("start")
			endS, _ := cmd.Flags().GetString("end")
			location, _ := cmd.Flags().GetString("location")
			notes, _ := cmd.Flags().GetString("notes")
			allDay, _ := cmd.Flags().GetBool("all-day")
			if strings.TrimSpace(cal) == "" {
				return cliutil.Usagef("--calendar가 필요합니다 (calendar list로 이름을 본다)")
			}
			if strings.TrimSpace(title) == "" {
				return cliutil.Usagef("--title이 필요합니다")
			}
			start, err := parseTime("--start", startS)
			if err != nil {
				return err
			}
			end := start.Add(time.Hour)
			if allDay {
				end = start.AddDate(0, 0, 1)
			}
			if endS != "" {
				if end, err = parseTime("--end", endS); err != nil {
					return err
				}
			}
			if !end.After(start) {
				return cliutil.Usagef("--end는 --start보다 뒤여야 합니다")
			}
			ad := "0"
			if allDay {
				ad = "1"
			}
			doc, err := scriptDoc(cmd, "calendar events create", "Calendar", eventCreateJS, cal, title,
				start.UTC().Format(time.RFC3339), end.UTC().Format(time.RFC3339), location, notes, ad)
			if err != nil {
				return err
			}
			return emitText(cmd, "만들었습니다: "+fmt.Sprint(doc["title"]), doc)
		},
	}
	cmd.Flags().String("calendar", "", "캘린더 이름")
	cmd.Flags().String("title", "", "제목")
	cmd.Flags().String("start", "", "시작 (RFC3339 또는 날짜)")
	cmd.Flags().String("end", "", "끝 (기본: 시작 +1시간, --all-day면 +1일)")
	cmd.Flags().String("location", "", "장소")
	cmd.Flags().String("notes", "", "메모")
	cmd.Flags().Bool("all-day", false, "종일 일정")
	return cmd
}

// parseTime reads RFC3339, or a bare date as local midnight.
func parseTime(flag, s string) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t, nil
	}
	if t, err := time.ParseInLocation("2006-01-02", s, time.Local); err == nil {
		return t, nil
	}
	return time.Time{}, cliutil.Usagef("%s 시각을 읽을 수 없습니다: %q (RFC3339 또는 YYYY-MM-DD)", flag, s)
}
