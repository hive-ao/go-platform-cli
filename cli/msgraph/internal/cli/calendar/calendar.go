// @author Seok Kyun. Choi.
// @since 2026-12-10

// Package calendar is the `calendar` command: calendars, events and replies
// to invitations. There is no delete; inviting and replying are guarded.
package calendar

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/msgraph/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/pkg/msgraph"
)

var eventCols = []cliutil.Col{
	{Head: "ID", Path: "id", Width: 14}, {Head: "START", Path: "start.dateTime"}, {Head: "END", Path: "end.dateTime"},
	{Head: "SUBJECT", Path: "subject", Width: 40}, {Head: "LOCATION", Path: "location.displayName", Width: 20},
}

// NewCommand returns the `calendar` command.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "calendar", Short: "캘린더 — 일정·참석 응답 (삭제는 제공하지 않는다)"}
	cmd.AddCommand(newListCmd(), newEventsCmd(), newEventCmd())
	return cmd
}

func newListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use: "list", Short: "캘린더를 나열한다", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			limit, _ := cmd.Flags().GetInt("limit")
			return cliutil.Run(cmd, func(ctx context.Context, c *msgraph.Client) (any, *cliutil.Meta, error) {
				items, err := c.ListCalendars(ctx, limit)
				if err != nil {
					return nil, nil, err
				}
				return cliutil.ListOf("calendars", items, []cliutil.Col{
					{Head: "ID", Path: "id", Width: 20}, {Head: "NAME", Path: "name"},
					{Head: "OWNER", Path: "owner.address"}, {Head: "EDIT", Path: "canEdit"}}), &cliutil.Meta{Total: len(items)}, nil
			})
		},
	}
	cmd.Flags().Int("limit", 50, "최대 개수")
	return cmd
}

func newEventsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use: "events", Short: "일정을 나열한다 (--from·--to를 주면 그 기간, 반복 일정을 풀어서)", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			var o msgraph.EventsOptions
			o.Calendar, _ = fl.GetString("calendar")
			o.Limit, _ = fl.GetInt("limit")
			from, _ := fl.GetString("from")
			to, _ := fl.GetString("to")
			var err error
			if from != "" {
				if o.Start, err = cliutil.ParseTime("from", from); err != nil {
					return err
				}
			}
			if to != "" {
				if o.End, err = cliutil.ParseTime("to", to); err != nil {
					return err
				}
			}
			if (from == "") != (to == "") {
				return cliutil.Args("--from과 --to는 함께 줘야 합니다")
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *msgraph.Client) (any, *cliutil.Meta, error) {
				items, err := c.ListEvents(ctx, o)
				if err != nil {
					return nil, nil, err
				}
				return cliutil.ListOf("events", items, eventCols), &cliutil.Meta{Total: len(items)}, nil
			})
		},
	}
	cmd.Flags().String("calendar", "", "캘린더 ID (기본: 기본 캘린더)")
	cmd.Flags().String("from", "", "기간 시작 (RFC 3339)")
	cmd.Flags().String("to", "", "기간 끝 (RFC 3339)")
	cmd.Flags().Int("limit", 25, "최대 개수")
	return cmd
}

func eventView(o msgraph.Object) any {
	return cliutil.ViewOf(o, cliutil.Col{Head: "ID", Path: "id"}, cliutil.Col{Head: "SUBJECT", Path: "subject"},
		cliutil.Col{Head: "START", Path: "start.dateTime"}, cliutil.Col{Head: "END", Path: "end.dateTime"},
		cliutil.Col{Head: "LOCATION", Path: "location.displayName"}, cliutil.Col{Head: "ATTENDEES", Path: "attendees"},
		cliutil.Col{Head: "ONLINE", Path: "onlineMeeting.joinUrl"}, cliutil.Col{Head: "WEB", Path: "webLink"})
}

func newEventCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "event", Short: "일정 한 건을 보고 만들고 고치고 응답한다"}

	view := &cobra.Command{
		Use: "view <일정ID>", Short: "일정을 본문과 함께 본다", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *msgraph.Client) (any, *cliutil.Meta, error) {
				o, err := c.GetEvent(ctx, args[0])
				if err != nil {
					return nil, nil, err
				}
				return eventView(o), nil, nil
			})
		},
	}

	create := &cobra.Command{
		Use: "create", Short: "일정을 만든다 (--attendee를 주면 초대 메일이 나간다 — 그때는 허용 목록 필요)", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			var e msgraph.EventInput
			e.Subject, _ = fl.GetString("subject")
			e.Body, _ = fl.GetString("body")
			e.HTML, _ = fl.GetBool("html")
			e.Location, _ = fl.GetString("location")
			e.Online, _ = fl.GetBool("online")
			e.AllDay, _ = fl.GetBool("all-day")
			att, _ := fl.GetStringArray("attendee")
			e.Attendees = cliutil.Addrs(att)
			calendar, _ := fl.GetString("calendar")
			if e.Subject == "" {
				return cliutil.Args("--subject가 필요합니다")
			}
			start, _ := fl.GetString("start")
			end, _ := fl.GetString("end")
			var err error
			if e.Start, err = cliutil.ParseTime("start", start); err != nil {
				return err
			}
			if e.End, err = cliutil.ParseTime("end", end); err != nil {
				return err
			}
			if !e.End.After(e.Start) {
				return cliutil.Args("--end가 --start보다 뒤여야 합니다")
			}
			if len(e.Attendees) > 0 {
				if err := cliutil.Guard(cmd, "참석자에게 초대 메일이 나가며 되돌릴 수 없습니다", "attendee"); err != nil {
					return err
				}
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *msgraph.Client) (any, *cliutil.Meta, error) {
				o, err := c.CreateEvent(ctx, calendar, e)
				if err != nil {
					return nil, nil, err
				}
				return eventView(o), nil, nil
			})
		},
	}
	f := create.Flags()
	f.String("subject", "", "제목 (필수)")
	f.String("start", "", "시작 (RFC 3339, 필수)")
	f.String("end", "", "끝 (RFC 3339, 필수)")
	f.String("body", "", "설명")
	f.Bool("html", false, "설명이 HTML")
	f.String("location", "", "장소")
	f.StringArray("attendee", nil, "참석자 메일 (반복·쉼표 가능) — 초대가 나간다")
	f.Bool("online", false, "Teams 온라인 회의로 만든다")
	f.Bool("all-day", false, "종일 일정")
	f.String("calendar", "", "캘린더 ID (기본: 기본 캘린더)")

	update := &cobra.Command{
		Use: "update <일정ID>", Short: "일정을 고친다 (준 필드만, 참석자가 있으면 그들에게 알림이 간다)", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			patch := msgraph.Object{}
			if fl.Changed("subject") {
				patch["subject"], _ = fl.GetString("subject")
			}
			if fl.Changed("body") {
				b, _ := fl.GetString("body")
				patch["body"] = msgraph.Object{"contentType": "text", "content": b}
			}
			if fl.Changed("location") {
				l, _ := fl.GetString("location")
				patch["location"] = msgraph.Object{"displayName": l}
			}
			if fl.Changed("start") != fl.Changed("end") {
				return cliutil.Args("--start와 --end는 함께 줘야 합니다")
			}
			if fl.Changed("start") {
				s, _ := fl.GetString("start")
				e, _ := fl.GetString("end")
				st, err := cliutil.ParseTime("start", s)
				if err != nil {
					return err
				}
				en, err := cliutil.ParseTime("end", e)
				if err != nil {
					return err
				}
				if !en.After(st) {
					return cliutil.Args("--end가 --start보다 뒤여야 합니다")
				}
				for k, v := range msgraph.TimePatch(st, en) {
					patch[k] = v
				}
			}
			if len(patch) == 0 {
				return cliutil.Args("바꿀 항목이 없습니다 — --subject·--start/--end·--location·--body 중 하나 이상")
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *msgraph.Client) (any, *cliutil.Meta, error) {
				o, err := c.UpdateEvent(ctx, args[0], patch)
				if err != nil {
					return nil, nil, err
				}
				return eventView(o), nil, nil
			})
		},
	}
	u := update.Flags()
	u.String("subject", "", "새 제목")
	u.String("start", "", "새 시작 (RFC 3339, --end와 함께)")
	u.String("end", "", "새 끝 (RFC 3339, --start와 함께)")
	u.String("body", "", "새 설명")
	u.String("location", "", "새 장소")

	respond := &cobra.Command{
		Use: "respond <일정ID>", Short: "초대에 응답한다 (--accept·--tentative·--decline — 주최자에게 알림이 가서 허용 목록 필요)", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			acc, _ := fl.GetBool("accept")
			ten, _ := fl.GetBool("tentative")
			dec, _ := fl.GetBool("decline")
			var resp string
			n := 0
			for flag, v := range map[string]bool{msgraph.ResponseAccept: acc, msgraph.ResponseTentative: ten, msgraph.ResponseDecline: dec} {
				if v {
					resp = flag
					n++
				}
			}
			if n != 1 {
				return cliutil.Args("--accept·--tentative·--decline 중 하나만 주세요")
			}
			if err := cliutil.Guard(cmd, "응답은 주최자에게 전달되며 되돌릴 수 없습니다"); err != nil {
				return err
			}
			comment, _ := fl.GetString("comment")
			quiet, _ := fl.GetBool("no-notify")
			return cliutil.Run(cmd, func(ctx context.Context, c *msgraph.Client) (any, *cliutil.Meta, error) {
				if err := c.RespondEvent(ctx, args[0], resp, comment, !quiet); err != nil {
					return nil, nil, err
				}
				return cliutil.Done("event respond", "id", args[0], "response", resp), nil, nil
			})
		},
	}
	r := respond.Flags()
	r.Bool("accept", false, "수락")
	r.Bool("tentative", false, "미정")
	r.Bool("decline", false, "거절")
	r.String("comment", "", "주최자에게 남길 글")
	r.Bool("no-notify", false, "주최자에게 응답을 보내지 않는다")

	cmd.AddCommand(view, create, update, respond)
	return cmd
}
