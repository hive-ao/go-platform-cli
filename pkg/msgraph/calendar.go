// @author Seok Kyun. Choi.
// @since 2026-12-10
package msgraph

import (
	"context"
	"fmt"
	"net/url"
	"time"
)

// ListCalendars lists the user's calendars.
func (c *Client) ListCalendars(ctx context.Context, limit int) ([]Object, error) {
	return c.List(ctx, "me/calendars", nil, limit)
}

// EventsOptions filters ListEvents.
type EventsOptions struct {
	// Calendar is a calendar id; empty means the default calendar.
	Calendar string
	// Start and End bound a calendar view (recurring events are expanded).
	// Both empty lists the raw events instead.
	Start, End time.Time
	Limit      int
}

func calPath(calendar string) string {
	if calendar == "" {
		return "me"
	}
	return "me/calendars/" + esc(calendar)
}

const eventSelect = "id,subject,start,end,location,organizer,attendees,isOnlineMeeting,onlineMeeting,isAllDay,showAs,responseStatus,webLink,bodyPreview"

// ListEvents lists events. With a start and end it uses the calendar view.
func (c *Client) ListEvents(ctx context.Context, o EventsOptions) ([]Object, error) {
	q := url.Values{"$select": {eventSelect}}
	if !o.Start.IsZero() || !o.End.IsZero() {
		if o.Start.IsZero() || o.End.IsZero() {
			return nil, fmt.Errorf("기간은 시작과 끝을 함께 줘야 합니다")
		}
		q.Set("startDateTime", o.Start.UTC().Format("2006-01-02T15:04:05"))
		q.Set("endDateTime", o.End.UTC().Format("2006-01-02T15:04:05"))
		q.Set("$orderby", "start/dateTime")
		return c.List(ctx, calPath(o.Calendar)+"/calendarView", q, o.Limit)
	}
	q.Set("$orderby", "start/dateTime desc")
	return c.List(ctx, calPath(o.Calendar)+"/events", q, o.Limit)
}

// GetEvent reads one event with its body.
func (c *Client) GetEvent(ctx context.Context, id string) (Object, error) {
	return c.get(ctx, "me/events/"+esc(id), nil)
}

// EventInput is an event to create.
type EventInput struct {
	Subject    string
	Body       string
	HTML       bool
	Start, End time.Time
	AllDay     bool
	Location   string
	Attendees  []string
	// Online asks for a Teams meeting.
	Online bool
}

func dt(t time.Time) Object {
	return Object{"dateTime": t.UTC().Format("2006-01-02T15:04:05"), "timeZone": "UTC"}
}

// CreateEvent creates an event. Attendees get an invitation by mail.
func (c *Client) CreateEvent(ctx context.Context, calendar string, e EventInput) (Object, error) {
	if e.Subject == "" {
		return nil, fmt.Errorf("제목이 필요합니다")
	}
	if !e.End.After(e.Start) {
		return nil, fmt.Errorf("끝 시각이 시작 시각보다 뒤여야 합니다")
	}
	ct := "text"
	if e.HTML {
		ct = "html"
	}
	o := Object{
		"subject": e.Subject,
		"start":   dt(e.Start),
		"end":     dt(e.End),
	}
	if e.Body != "" {
		o["body"] = Object{"contentType": ct, "content": e.Body}
	}
	if e.AllDay {
		o["isAllDay"] = true
	}
	if e.Location != "" {
		o["location"] = Object{"displayName": e.Location}
	}
	if len(e.Attendees) > 0 {
		att := make([]Object, 0, len(e.Attendees))
		for _, a := range e.Attendees {
			att = append(att, Object{"emailAddress": Object{"address": a}, "type": "required"})
		}
		o["attendees"] = att
	}
	if e.Online {
		o["isOnlineMeeting"] = true
		o["onlineMeetingProvider"] = "teamsForBusiness"
	}
	return c.post(ctx, calPath(calendar)+"/events", o)
}

// UpdateEvent changes the fields set in patch. Changing an event that has
// attendees notifies them.
func (c *Client) UpdateEvent(ctx context.Context, id string, patch Object) (Object, error) {
	return c.patch(ctx, "me/events/"+esc(id), patch)
}

// TimePatch builds the start/end part of an UpdateEvent patch.
func TimePatch(start, end time.Time) Object {
	return Object{"start": dt(start), "end": dt(end)}
}

// Event responses for RespondEvent.
const (
	ResponseAccept    = "accept"
	ResponseTentative = "tentativelyAccept"
	ResponseDecline   = "decline"
)

// RespondEvent answers an invitation; the organizer is told when send is true.
func (c *Client) RespondEvent(ctx context.Context, id, response, comment string, send bool) error {
	switch response {
	case ResponseAccept, ResponseTentative, ResponseDecline:
	default:
		return fmt.Errorf("응답은 accept·tentative·decline 중 하나여야 합니다: %q", response)
	}
	_, err := c.post(ctx, "me/events/"+esc(id)+"/"+response, Object{"comment": comment, "sendResponse": send})
	return err
}
