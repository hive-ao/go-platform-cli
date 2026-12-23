// @author Seok Kyun. Choi.
// @since 2026-12-23
package google

import (
	"context"
	"fmt"
	"strings"
)

// MeetSpace는 회의 공간이다.
type MeetSpace struct {
	Name        string `json:"name"` // spaces/<ID>
	MeetingURI  string `json:"meetingUri,omitempty"`
	MeetingCode string `json:"meetingCode,omitempty"`
	Config      struct {
		AccessType string `json:"accessType,omitempty"`
	} `json:"config"`
}

// ConferenceRecord는 지난(또는 진행 중인) 회의 하나의 기록이다.
type ConferenceRecord struct {
	Name       string `json:"name"` // conferenceRecords/<ID>
	StartTime  string `json:"startTime,omitempty"`
	EndTime    string `json:"endTime,omitempty"`
	ExpireTime string `json:"expireTime,omitempty"`
	Space      string `json:"space,omitempty"`
}

// MeetParticipant는 회의 참가자다. 셋 중 하나만 채워진다.
type MeetParticipant struct {
	Name      string    `json:"name"`
	Start     string    `json:"earliestStartTime,omitempty"`
	End       string    `json:"latestEndTime,omitempty"`
	Signed    *MeetUser `json:"signedinUser,omitempty"`
	Anonymous *MeetUser `json:"anonymousUser,omitempty"`
	Phone     *MeetUser `json:"phoneUser,omitempty"`
}

// MeetUser는 참가자의 표시 이름이다.
type MeetUser struct {
	User        string `json:"user,omitempty"`
	DisplayName string `json:"displayName,omitempty"`
}

// ConferenceRecordPage는 회의 기록의 한 쪽이다.
type ConferenceRecordPage struct {
	Records []ConferenceRecord `json:"conferenceRecords"`
	Page
}

// MeetParticipantPage는 참가자의 한 쪽이다.
type MeetParticipantPage struct {
	Participants []MeetParticipant `json:"participants"`
	Page
}

// ResourceName은 "<prefix>/<ID>"나 "<ID>"를 자원 이름으로 바꾼다.
func ResourceName(prefix, s string) (string, error) {
	id := strings.TrimPrefix(s, prefix+"/")
	if id == "" || id == "." || id == ".." || strings.ContainsAny(id, "/:?#%") {
		return "", fmt.Errorf("ID는 %s/<ID> 형식입니다: %q", prefix, s)
	}
	return prefix + "/" + id, nil
}

// CreateMeetSpace는 새 회의를 만든다. access가 비면 계정의 기본값이다(OPEN | TRUSTED | RESTRICTED).
func (c *Client) CreateMeetSpace(ctx context.Context, access string) (*MeetSpace, error) {
	body := map[string]any{}
	if access != "" {
		body["config"] = map[string]any{"accessType": access}
	}
	s := &MeetSpace{}
	return s, c.call(ctx, Meet, "POST", "spaces", nil, body, s)
}

// GetMeetSpace는 회의 공간을 읽는다. name은 spaces/<ID>나 회의 코드(abc-mnop-xyz)다.
func (c *Client) GetMeetSpace(ctx context.Context, name string) (*MeetSpace, error) {
	res, err := ResourceName("spaces", name)
	if err != nil {
		return nil, err
	}
	s := &MeetSpace{}
	return s, c.call(ctx, Meet, "GET", res, nil, nil, s)
}

// ListConferenceRecords는 지난 회의 기록을 새것부터 돌려준다. filter는 구글 문법이다.
func (c *Client) ListConferenceRecords(ctx context.Context, filter string, max int, page string) (*ConferenceRecordPage, error) {
	p := &ConferenceRecordPage{}
	err := c.call(ctx, Meet, "GET", "conferenceRecords", qs("filter", filter, "pageSize", itoa(max), "pageToken", page), nil, p)
	if p.Records == nil {
		p.Records = []ConferenceRecord{}
	}
	return p, err
}

// GetConferenceRecord는 회의 기록 하나를 읽는다.
func (c *Client) GetConferenceRecord(ctx context.Context, name string) (*ConferenceRecord, error) {
	res, err := ResourceName("conferenceRecords", name)
	if err != nil {
		return nil, err
	}
	r := &ConferenceRecord{}
	return r, c.call(ctx, Meet, "GET", res, nil, nil, r)
}

// ListMeetParticipants는 회의의 참가자를 돌려준다.
func (c *Client) ListMeetParticipants(ctx context.Context, record string, max int, page string) (*MeetParticipantPage, error) {
	res, err := ResourceName("conferenceRecords", record)
	if err != nil {
		return nil, err
	}
	p := &MeetParticipantPage{}
	err = c.call(ctx, Meet, "GET", res+"/participants", qs("pageSize", itoa(max), "pageToken", page), nil, p)
	if p.Participants == nil {
		p.Participants = []MeetParticipant{}
	}
	return p, err
}
