// @author Seok Kyun. Choi.
// @since 2026-12-10
package calendar

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/google/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/pkg/google"
)

const notifyReason = "참석자에게 초대·변경 메일이 나가고 취소할 수 없다"

// NewCommand는 `calendar` 명령이다.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "calendar", Aliases: []string{"cal"}, Short: "캘린더 — 캘린더·일정·참석 응답·바쁜 시간"}
	cmd.AddCommand(newListCmd(), newEventCmd(), newFreeBusyCmd())
	return cmd
}

func newListCmd() *cobra.Command {
	return &cobra.Command{
		Use: "list", Short: "내 캘린더 목록", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				cs, err := c.ListCalendars(ctx)
				if err != nil {
					return nil, nil, err
				}
				rows := make([][]string, len(cs))
				for i, x := range cs {
					rows[i] = []string{x.ID, x.Summary, x.AccessRole, fmt.Sprint(x.Primary)}
				}
				return cliutil.List("calendars", cs, []string{"ID", "SUMMARY", "ROLE", "PRIMARY"}, rows), &cliutil.Meta{Total: len(cs)}, nil
			})
		},
	}
}

func calFlag(cmd *cobra.Command, dst *string) {
	cmd.Flags().StringVar(dst, "calendar", "primary", "캘린더 ID (calendar list의 ID, 기본 내 기본 캘린더)")
}

func notifyFlag(cmd *cobra.Command, dst *string) {
	cmd.Flags().StringVar(dst, "notify", "none", "참석자에게 메일을 보낼지: none(기본) | all | externalOnly — none이 아니면 허용 목록이 필요하다")
}

// checkNotify는 알림을 켠 호출을 허용 목록 뒤로 보낸다.
func checkNotify(cmd *cobra.Command, notify string) error {
	switch notify {
	case "", "none":
		return nil
	case "all", "externalOnly":
		return cliutil.Guard(cmd, notifyReason, "notify")
	}
	return cliutil.Args("--notify는 none, all, externalOnly 중 하나여야 합니다: %q", notify)
}

// ---- 일정 ----

func newEventCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "event", Short: "일정을 다룬다"}
	cmd.AddCommand(newEventList(), newEventView(), newEventCreate(), newEventQuick(), newEventUpdate(), newEventRespond(), newEventDelete())
	return cmd
}

func evTime(e *google.EventTime) string {
	if e == nil {
		return ""
	}
	if e.DateTime != "" {
		return e.DateTime
	}
	return e.Date
}

func eventRow(e google.Event) []string {
	return []string{e.ID, evTime(e.Start), evTime(e.End), cliutil.Cell(e.Summary, 50)}
}

func newEventList() *cobra.Command {
	var calID, from, to, query, orderBy, pageToken string
	var max int
	var noExpand, deleted bool
	cmd := &cobra.Command{
		Use: "list", Short: "일정 목록 (기본: 지금부터, 반복 일정은 하나씩 펼쳐 시작 시각순)", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			o := google.EventListOpts{Query: query, PageToken: pageToken, MaxResults: max, SingleEvents: !noExpand, ShowDeleted: deleted}
			if !noExpand {
				o.OrderBy = orderBy
			}
			var err error
			if from == "" {
				o.TimeMin = time.Now()
			} else if o.TimeMin, err = cliutil.ParseTime("from", from); err != nil {
				return err
			}
			if to != "" {
				if o.TimeMax, err = cliutil.ParseTime("to", to); err != nil {
					return err
				}
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				l, err := c.ListEvents(ctx, calID, o)
				if err != nil {
					return nil, nil, err
				}
				rows := make([][]string, len(l.Items))
				for i, e := range l.Items {
					rows[i] = eventRow(e)
				}
				return cliutil.ListPage("events", l.Items, l.NextPageToken, []string{"ID", "START", "END", "SUMMARY"}, rows), &cliutil.Meta{Total: len(l.Items), Truncated: l.NextPageToken != ""}, nil
			})
		},
	}
	calFlag(cmd, &calID)
	cmd.Flags().StringVar(&from, "from", "", "이 시각 이후 (RFC 3339, 기본 지금)")
	cmd.Flags().StringVar(&to, "to", "", "이 시각 이전 (RFC 3339)")
	cmd.Flags().StringVarP(&query, "query", "q", "", "글 검색")
	cmd.Flags().IntVar(&max, "max", 25, "가져올 최대 개수")
	cmd.Flags().StringVar(&orderBy, "order-by", "startTime", "startTime | updated (updated는 --no-expand와 함께만)")
	cmd.Flags().BoolVar(&noExpand, "no-expand", false, "반복 일정을 펼치지 않는다")
	cmd.Flags().BoolVar(&deleted, "show-deleted", false, "취소된 일정도 보인다")
	cmd.Flags().StringVar(&pageToken, "page-token", "", "다음 쪽 토큰")
	return cmd
}

func eventView(e *google.Event) any {
	var att []string
	for _, a := range e.Attendees {
		att = append(att, a.Email+"("+a.ResponseStatus+")")
	}
	return cliutil.View(e, "ID", e.ID, "SUMMARY", e.Summary, "START", evTime(e.Start), "END", evTime(e.End), "LOCATION", e.Location,
		"STATUS", e.Status, "ATTENDEES", strings.Join(att, ", "), "MEET", e.HangoutLink, "LINK", e.HTMLLink,
		"DESCRIPTION", cliutil.Cell(e.Description, 500))
}

func newEventView() *cobra.Command {
	var calID string
	cmd := &cobra.Command{
		Use: "view <eventId>", Short: "일정 하나", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				e, err := c.GetEvent(ctx, calID, args[0])
				if err != nil {
					return nil, nil, err
				}
				return eventView(e), nil, nil
			})
		},
	}
	calFlag(cmd, &calID)
	return cmd
}

// parseWhen은 "YYYY-MM-DD"(종일) 또는 RFC 3339 시각을 EventTime으로 바꾼다.
func parseWhen(flag, v, tz string) (*google.EventTime, error) {
	if len(v) == 10 {
		if _, err := time.Parse("2006-01-02", v); err != nil {
			return nil, cliutil.Args("--%s는 YYYY-MM-DD 또는 RFC 3339여야 합니다: %q", flag, v)
		}
		return &google.EventTime{Date: v}, nil
	}
	if _, err := cliutil.ParseTime(flag, v); err != nil {
		return nil, err
	}
	return &google.EventTime{DateTime: v, TimeZone: tz}, nil
}

type eventFlags struct {
	calID, summary, desc, location, start, end, tz, notify string
	attendees, recurrence                                  []string
	meet                                                   bool
}

func bindEvent(cmd *cobra.Command, f *eventFlags) {
	calFlag(cmd, &f.calID)
	notifyFlag(cmd, &f.notify)
	fl := cmd.Flags()
	fl.StringVar(&f.summary, "summary", "", "제목")
	fl.StringVar(&f.desc, "description", "", "설명")
	fl.StringVar(&f.location, "location", "", "장소")
	fl.StringVar(&f.start, "start", "", "시작 (RFC 3339, 종일은 YYYY-MM-DD)")
	fl.StringVar(&f.end, "end", "", "끝 (RFC 3339, 종일은 YYYY-MM-DD — 끝 날짜는 포함하지 않는다)")
	fl.StringVar(&f.tz, "timezone", "", "시간대 이름 (예: Asia/Seoul — 반복 일정에는 필요)")
	fl.StringArrayVar(&f.attendees, "attendee", nil, "참석자 이메일 (반복 가능)")
	fl.StringArrayVar(&f.recurrence, "recurrence", nil, `반복 규칙 (예: "RRULE:FREQ=WEEKLY;COUNT=4", 반복 가능)`)
}

func newEventCreate() *cobra.Command {
	var f eventFlags
	cmd := &cobra.Command{
		Use: "create --summary <제목> --start <시각> --end <시각>", Short: "일정을 만든다 (참석자 알림은 기본 꺼짐)", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if f.summary == "" || f.start == "" || f.end == "" {
				return cliutil.Args("--summary, --start, --end가 필요합니다")
			}
			if err := checkNotify(cmd, f.notify); err != nil {
				return err
			}
			st, err := parseWhen("start", f.start, f.tz)
			if err != nil {
				return err
			}
			en, err := parseWhen("end", f.end, f.tz)
			if err != nil {
				return err
			}
			ev := google.Event{Summary: f.summary, Description: f.desc, Location: f.location, Start: st, End: en, Recurrence: f.recurrence}
			for _, a := range f.attendees {
				ev.Attendees = append(ev.Attendees, google.Attendee{Email: a})
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				e, err := c.CreateEvent(ctx, f.calID, ev, google.EventWriteOpts{SendUpdates: f.notify, CreateMeet: f.meet})
				if err != nil {
					return nil, nil, err
				}
				return eventView(e), nil, nil
			})
		},
	}
	bindEvent(cmd, &f)
	cmd.Flags().BoolVar(&f.meet, "meet", false, "Google Meet 회의 링크를 붙인다")
	return cmd
}

func newEventQuick() *cobra.Command {
	var calID, notify string
	cmd := &cobra.Command{
		Use: "quick <글>", Short: `"내일 3시 회의" 같은 글로 일정을 만든다`, Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := checkNotify(cmd, notify); err != nil {
				return err
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				e, err := c.QuickAddEvent(ctx, calID, args[0], notify)
				if err != nil {
					return nil, nil, err
				}
				return eventView(e), nil, nil
			})
		},
	}
	calFlag(cmd, &calID)
	notifyFlag(cmd, &notify)
	return cmd
}

func newEventUpdate() *cobra.Command {
	var f eventFlags
	var addAttendees []string
	cmd := &cobra.Command{
		Use: "update <eventId>", Short: "일정의 지정한 칸만 고친다 (--attendee는 목록을 통째로 바꾸고 --add-attendee는 더한다)", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := checkNotify(cmd, f.notify); err != nil {
				return err
			}
			fl := cmd.Flags()
			patch := map[string]any{}
			if fl.Changed("summary") {
				patch["summary"] = f.summary
			}
			if fl.Changed("description") {
				patch["description"] = f.desc
			}
			if fl.Changed("location") {
				patch["location"] = f.location
			}
			if fl.Changed("start") {
				t, err := parseWhen("start", f.start, f.tz)
				if err != nil {
					return err
				}
				patch["start"] = t
			}
			if fl.Changed("end") {
				t, err := parseWhen("end", f.end, f.tz)
				if err != nil {
					return err
				}
				patch["end"] = t
			}
			if fl.Changed("recurrence") {
				patch["recurrence"] = f.recurrence
			}
			if fl.Changed("attendee") && len(addAttendees) > 0 {
				return cliutil.Args("--attendee와 --add-attendee는 함께 쓸 수 없습니다")
			}
			if len(patch) == 0 && !fl.Changed("attendee") && len(addAttendees) == 0 {
				return cliutil.Args("고칠 칸을 하나 이상 지정하세요")
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				switch {
				case fl.Changed("attendee"):
					patch["attendees"] = attendeeList(f.attendees, nil)
				case len(addAttendees) > 0:
					cur, err := c.GetEvent(ctx, f.calID, args[0])
					if err != nil {
						return nil, nil, err
					}
					patch["attendees"] = attendeeList(addAttendees, cur.Attendees)
				}
				e, err := c.PatchEvent(ctx, f.calID, args[0], patch, google.EventWriteOpts{SendUpdates: f.notify})
				if err != nil {
					return nil, nil, err
				}
				return eventView(e), nil, nil
			})
		},
	}
	bindEvent(cmd, &f)
	cmd.Flags().StringArrayVar(&addAttendees, "add-attendee", nil, "참석자를 더한다 (이미 있는 사람은 그대로)")
	return cmd
}

func attendeeList(emails []string, existing []google.Attendee) []google.Attendee {
	out := append([]google.Attendee{}, existing...)
	seen := map[string]bool{}
	for _, a := range out {
		seen[strings.ToLower(a.Email)] = true
	}
	for _, e := range emails {
		if !seen[strings.ToLower(e)] {
			out = append(out, google.Attendee{Email: e})
			seen[strings.ToLower(e)] = true
		}
	}
	return out
}

func newEventRespond() *cobra.Command {
	var calID, status, comment, notify, self string
	cmd := &cobra.Command{
		Use: "respond <eventId> --status accepted|declined|tentative", Short: "내 참석 응답을 바꾼다", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if status == "" {
				return cliutil.Args("--status가 필요합니다 (accepted, declined, tentative)")
			}
			if err := checkNotify(cmd, notify); err != nil {
				return err
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				e, err := c.RespondEvent(ctx, calID, args[0], self, status, comment, notify)
				if err != nil {
					return nil, nil, err
				}
				return eventView(e), nil, nil
			})
		},
	}
	calFlag(cmd, &calID)
	notifyFlag(cmd, &notify)
	cmd.Flags().StringVar(&status, "status", "", "accepted | declined | tentative")
	cmd.Flags().StringVar(&comment, "comment", "", "응답에 붙일 한마디")
	cmd.Flags().StringVar(&self, "self-email", "", "내 주소 (일정이 self 표시를 주지 않을 때만)")
	return cmd
}

func newEventDelete() *cobra.Command {
	var calID string
	return cliutil.NewDelete(cliutil.DeleteSpec{
		Use: "delete <eventId>", Short: "일정을 지운다", Reason: "일정이 사라지고 참석자에게는 취소로 보일 수 있다", Prompt: "%s 일정을 지우시겠습니까?",
		API: google.Calendar, Args: cobra.ExactArgs(1),
		Setup: func(cmd *cobra.Command) { calFlag(cmd, &calID) },
		PathCmd: func(cmd *cobra.Command, a []string) (string, error) {
			id := calID
			if id == "" {
				id = "primary"
			}
			return "calendars/" + cliutil.Esc(id) + "/events/" + cliutil.Esc(a[0]), nil
		},
	})
}

func newFreeBusyCmd() *cobra.Command {
	var from, to string
	var cals []string
	cmd := &cobra.Command{
		Use: "freebusy --from <시각> --to <시각>", Short: "캘린더들의 바쁜 시간대", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if from == "" || to == "" {
				return cliutil.Args("--from과 --to가 필요합니다")
			}
			min, err := cliutil.ParseTime("from", from)
			if err != nil {
				return err
			}
			max, err := cliutil.ParseTime("to", to)
			if err != nil {
				return err
			}
			if len(cals) == 0 {
				cals = []string{"primary"}
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				r, err := c.FreeBusy(ctx, min, max, cals)
				if err != nil {
					return nil, nil, err
				}
				var rows [][]string
				for id, cal := range r.Calendars {
					for _, b := range cal.Busy {
						rows = append(rows, []string{id, b.Start, b.End})
					}
				}
				return cliutil.Table(r, []string{"CALENDAR", "BUSY_START", "BUSY_END"}, rows), nil, nil
			})
		},
	}
	cmd.Flags().StringVar(&from, "from", "", "시작 (RFC 3339)")
	cmd.Flags().StringVar(&to, "to", "", "끝 (RFC 3339)")
	cmd.Flags().StringArrayVar(&cals, "calendar", nil, "캘린더 ID (반복 가능, 기본 primary)")
	return cmd
}
