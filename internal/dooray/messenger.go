// @author Seok Kyun. Choi.
// @since 2026-07-04
package dooray

import (
	"encoding/json"
	"fmt"
	"strings"
)

// flexID unmarshals a JSON value into a string regardless of whether Dooray
// sent it quoted or as a bare number. The messenger send endpoints return
// result.id as a JSON number while most other Dooray endpoints quote the
// same kind of snowflake-style id as a string.
type flexID string

// UnmarshalJSON implements json.Unmarshaler for flexID.
func (f *flexID) UnmarshalJSON(data []byte) error {
	*f = flexID(strings.Trim(string(data), `"`))
	return nil
}

// MessengerChannel represents one channel entry from ListMessengerChannels.
type MessengerChannel struct {
	ID           string
	Title        string
	Type         string // direct | private | me | bot
	Status       string
	Participants []string // organizationMemberId of each participant
}

// ListMessengerChannels lists the channels the token owner belongs to.
// Dooray does not paginate this endpoint — it always returns the full list.
func (c *Client) ListMessengerChannels() ([]MessengerChannel, error) {
	u := c.host + "/messenger/v1/channels"
	body, err := c.get(u)
	if err != nil {
		return nil, fmt.Errorf("list messenger channels: %w", err)
	}
	var resp struct {
		Result []struct {
			ID    string `json:"id"`
			Title string `json:"title"`
			Type  string `json:"type"`
			Users struct {
				Participants []struct {
					Member struct {
						OrganizationMemberID string `json:"organizationMemberId"`
					} `json:"member"`
				} `json:"participants"`
			} `json:"users"`
			Status string `json:"status"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("parse messenger channels: %w", err)
	}
	channels := make([]MessengerChannel, len(resp.Result))
	for i, r := range resp.Result {
		participants := make([]string, len(r.Users.Participants))
		for j, p := range r.Users.Participants {
			participants[j] = p.Member.OrganizationMemberID
		}
		channels[i] = MessengerChannel{ID: r.ID, Title: r.Title, Type: r.Type, Status: r.Status, Participants: participants}
	}
	return channels, nil
}

// SendChannelMessage sends a text message to a channel (or thread channel)
// and returns the created message's log ID.
func (c *Client) SendChannelMessage(channelID, text string) (string, error) {
	payload := map[string]any{"text": text}
	data, err := c.postJSON(c.host+"/messenger/v1/channels/"+channelID+"/logs", payload)
	if err != nil {
		return "", fmt.Errorf("send channel message: %w", err)
	}
	var resp struct {
		Result struct {
			ID flexID `json:"id"`
		} `json:"result"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return "", fmt.Errorf("parse send channel message response: %w", err)
	}
	return string(resp.Result.ID), nil
}

// SendDirectMessage sends a 1:1 direct message to the given organization
// member and returns the created message's log ID.
func (c *Client) SendDirectMessage(organizationMemberID, text string) (string, error) {
	payload := map[string]any{
		"text":                 text,
		"organizationMemberId": organizationMemberID,
	}
	data, err := c.postJSON(c.host+"/messenger/v1/channels/direct-send", payload)
	if err != nil {
		return "", fmt.Errorf("send direct message: %w", err)
	}
	var resp struct {
		Result struct {
			ID flexID `json:"id"`
		} `json:"result"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return "", fmt.Errorf("parse send direct message response: %w", err)
	}
	return string(resp.Result.ID), nil
}
