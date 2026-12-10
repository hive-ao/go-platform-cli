// @author Seok Kyun. Choi.
// @since 2026-12-10
package google

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
)

// CalendarEntry는 내 캘린더 목록의 한 칸이다.
type CalendarEntry struct {
	ID              string `json:"id"`
	Summary         string `json:"summary"`
	Description     string `json:"description,omitempty"`
	TimeZone        string `json:"timeZone,omitempty"`
	AccessRole      string `json:"accessRole,omitempty"`
	Primary         bool   `json:"primary,omitempty"`
	Selected        bool   `json:"selected,omitempty"`
	BackgroundColor string `json:"backgroundColor,omitempty"`
}

// EventTime은 일정의 시각이다. 종일 일정은 Date(YYYY-MM-DD), 아니면 DateTime(RFC 3339).
type EventTime struct {
	Date     string `json:"date,omitempty"`
	DateTime string `json:"dateTime,omitempty"`
	TimeZone string `json:"timeZone,omitempty"`
}

// Attendee는 참석자다.
type Attendee struct {
	Email          string `json:"email"`
	DisplayName    string `json:"displayName,omitempty"`
	ResponseStatus string `json:"responseStatus,omitempty"`
	Optional       bool   `json:"optional,omitempty"`
	Organizer      bool   `json:"organizer,omitempty"`
	Self           bool   `json:"self,omitempty"`
	Resource       bool   `json:"resource,omitempty"`
	Comment        string `json:"comment,omitempty"`
}

// Person은 일정의 만든 사람·주최자다.
type Person struct {
	Email       string `json:"email,omitempty"`
	DisplayName string `json:"displayName,omitempty"`
	Self        bool   `json:"self,omitempty"`
}

// Event는 일정 하나다.
type Event struct {
	ID               string     `json:"id,omitempty"`
	Status           string     `json:"status,omitempty"`
	HTMLLink         string     `json:"htmlLink,omitempty"`
	Summary          string     `json:"summary,omitempty"`
	Description      string     `json:"description,omitempty"`
	Location         string     `json:"location,omitempty"`
	Start            *EventTime `json:"start,omitempty"`
	End              *EventTime `json:"end,omitempty"`
	Attendees        []Attendee `json:"attendees,omitempty"`
	Organizer        *Person    `json:"organizer,omitempty"`
	Creator          *Person    `json:"creator,omitempty"`
	Recurrence       []string   `json:"recurrence,omitempty"`
	RecurringEventID string     `json:"recurringEventId,omitempty"`
	HangoutLink      string     `json:"hangoutLink,omitempty"`
	Transparency     string     `json:"transparency,omitempty"`
	Visibility       string     `json:"visibility,omitempty"`
	Created          string     `json:"created,omitempty"`
	Updated          string     `json:"updated,omitempty"`
	// ConferenceData는 회의(Meet) 생성 요청·결과다. 만들 때는 CreateMeet를 쓴다.
	ConferenceData map[string]any `json:"conferenceData,omitempty"`
}

// EventList는 일정 목록 한 쪽이다.
type EventList struct {
	Summary       string  `json:"summary,omitempty"`
	TimeZone      string  `json:"timeZone,omitempty"`
	Items         []Event `json:"items"`
	NextPageToken string  `json:"nextPageToken,omitempty"`
}

// EventListOpts는 일정 목록의 조건이다.
type EventListOpts struct {
	TimeMin, TimeMax time.Time
	Query            string
	PageToken        string
	MaxResults       int
	// SingleEvents는 반복 일정을 하나씩 펼친다. 켜야 OrderBy=startTime을 쓸 수 있다.
	SingleEvents bool
	OrderBy      string // startTime | updated
	ShowDeleted  bool
}

// EventWriteOpts는 일정을 쓸 때의 옵션이다.
type EventWriteOpts struct {
	// SendUpdates는 참석자에게 메일을 보낼지다: all · externalOnly · none(빈 값은 none).
	SendUpdates string
	// CreateMeet는 새 Meet 회의 링크를 붙인다(만들 때만).
	CreateMeet bool
}

func (o EventWriteOpts) values() url.Values {
	su := o.SendUpdates
	if su == "" {
		su = "none"
	}
	q := qs("sendUpdates", su)
	if o.CreateMeet {
		q.Set("conferenceDataVersion", "1")
	}
	return q
}

func calPath(calendarID string) string {
	if calendarID == "" {
		calendarID = "primary"
	}
	return "calendars/" + esc(calendarID)
}

// ListCalendars는 내 캘린더 목록을 가져온다.
func (c *Client) ListCalendars(ctx context.Context) ([]CalendarEntry, error) {
	var out struct {
		Items []CalendarEntry `json:"items"`
	}
	err := c.call(ctx, Calendar, "GET", "users/me/calendarList", nil, nil, &out)
	return out.Items, err
}

// GetCalendar는 캘린더 하나의 메타데이터를 가져온다.
func (c *Client) GetCalendar(ctx context.Context, calendarID string) (*CalendarEntry, error) {
	var out CalendarEntry
	return &out, c.call(ctx, Calendar, "GET", calPath(calendarID), nil, nil, &out)
}

// ListEvents는 일정 목록을 가져온다.
func (c *Client) ListEvents(ctx context.Context, calendarID string, o EventListOpts) (*EventList, error) {
	q := qs("q", o.Query, "pageToken", o.PageToken, "maxResults", itoa(o.MaxResults), "orderBy", o.OrderBy)
	if !o.TimeMin.IsZero() {
		q.Set("timeMin", o.TimeMin.Format(time.RFC3339))
	}
	if !o.TimeMax.IsZero() {
		q.Set("timeMax", o.TimeMax.Format(time.RFC3339))
	}
	if o.SingleEvents {
		q.Set("singleEvents", "true")
	}
	if o.ShowDeleted {
		q.Set("showDeleted", "true")
	}
	var out EventList
	return &out, c.call(ctx, Calendar, "GET", calPath(calendarID)+"/events", q, nil, &out)
}

// GetEvent는 일정 하나를 가져온다.
func (c *Client) GetEvent(ctx context.Context, calendarID, eventID string) (*Event, error) {
	var out Event
	return &out, c.call(ctx, Calendar, "GET", calPath(calendarID)+"/events/"+esc(eventID), nil, nil, &out)
}

// CreateEvent는 일정을 만든다.
func (c *Client) CreateEvent(ctx context.Context, calendarID string, e Event, o EventWriteOpts) (*Event, error) {
	if o.CreateMeet {
		e.ConferenceData = map[string]any{"createRequest": map[string]any{
			"requestId":             fmt.Sprintf("meet-%d", time.Now().UnixNano()),
			"conferenceSolutionKey": map[string]string{"type": "hangoutsMeet"},
		}}
	}
	var out Event
	return &out, c.call(ctx, Calendar, "POST", calPath(calendarID)+"/events", o.values(), e, &out)
}

// QuickAddEvent는 "내일 3시 회의" 같은 글로 일정을 만든다.
func (c *Client) QuickAddEvent(ctx context.Context, calendarID, text, sendUpdates string) (*Event, error) {
	if sendUpdates == "" {
		sendUpdates = "none"
	}
	var out Event
	return &out, c.call(ctx, Calendar, "POST", calPath(calendarID)+"/events/quickAdd", qs("text", text, "sendUpdates", sendUpdates), nil, &out)
}

// PatchEvent는 일정의 채워 보낸 칸만 고친다.
func (c *Client) PatchEvent(ctx context.Context, calendarID, eventID string, patch map[string]any, o EventWriteOpts) (*Event, error) {
	var out Event
	return &out, c.call(ctx, Calendar, "PATCH", calPath(calendarID)+"/events/"+esc(eventID), o.values(), patch, &out)
}

// RespondEvent는 내 참석 응답(accepted·declined·tentative)을 바꾼다. 일정의 참석자 중 self인 칸
// (없으면 selfEmail과 같은 칸)만 고치고 나머지 참석자는 그대로 둔다.
func (c *Client) RespondEvent(ctx context.Context, calendarID, eventID, selfEmail, status, comment, sendUpdates string) (*Event, error) {
	switch status {
	case "accepted", "declined", "tentative":
	default:
		return nil, fmt.Errorf("응답은 accepted, declined, tentative 중 하나여야 합니다: %q", status)
	}
	ev, err := c.GetEvent(ctx, calendarID, eventID)
	if err != nil {
		return nil, err
	}
	idx := -1
	for i, a := range ev.Attendees {
		if a.Self || (selfEmail != "" && strings.EqualFold(a.Email, selfEmail)) {
			idx = i
			break
		}
	}
	if idx < 0 {
		return nil, errors.New("이 일정의 참석자 목록에 내가 없습니다")
	}
	ev.Attendees[idx].ResponseStatus = status
	if comment != "" {
		ev.Attendees[idx].Comment = comment
	}
	return c.PatchEvent(ctx, calendarID, eventID, map[string]any{"attendees": ev.Attendees}, EventWriteOpts{SendUpdates: sendUpdates})
}

// FreeBusyResult는 캘린더별 바쁜 구간이다.
type FreeBusyResult struct {
	TimeMin   string `json:"timeMin"`
	TimeMax   string `json:"timeMax"`
	Calendars map[string]struct {
		Busy []struct {
			Start string `json:"start"`
			End   string `json:"end"`
		} `json:"busy"`
		Errors []struct {
			Reason string `json:"reason"`
		} `json:"errors,omitempty"`
	} `json:"calendars"`
}

// FreeBusy는 캘린더들의 바쁜 구간을 묻는다.
func (c *Client) FreeBusy(ctx context.Context, min, max time.Time, calendarIDs []string) (*FreeBusyResult, error) {
	items := make([]map[string]string, 0, len(calendarIDs))
	for _, id := range calendarIDs {
		items = append(items, map[string]string{"id": id})
	}
	body := map[string]any{"timeMin": min.Format(time.RFC3339), "timeMax": max.Format(time.RFC3339), "items": items}
	var out FreeBusyResult
	return &out, c.call(ctx, Calendar, "POST", "freeBusy", nil, body, &out)
}
