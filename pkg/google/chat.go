// @author Seok Kyun. Choi.
// @since 2026-12-10
package google

import (
	"context"
	"fmt"
	"regexp"
	"strings"
)

// 챗 API는 워크스페이스 계정에서만 되는 것으로 알려져 있다(WorkspaceOnly 참고).

// Space는 챗 스페이스(방·DM)다. Name은 "spaces/AAAA" 형태다.
type Space struct {
	Name                string `json:"name,omitempty"`
	DisplayName         string `json:"displayName,omitempty"`
	SpaceType           string `json:"spaceType,omitempty"` // SPACE | GROUP_CHAT | DIRECT_MESSAGE
	SpaceURI            string `json:"spaceUri,omitempty"`
	CreateTime          string `json:"createTime,omitempty"`
	ExternalUserAllowed bool   `json:"externalUserAllowed,omitempty"`
}

// SpaceList는 스페이스 목록 한 쪽이다.
type SpaceList struct {
	Spaces        []Space `json:"spaces"`
	NextPageToken string  `json:"nextPageToken,omitempty"`
}

// ChatUser는 챗 사용자다.
type ChatUser struct {
	Name        string `json:"name,omitempty"`
	DisplayName string `json:"displayName,omitempty"`
	Type        string `json:"type,omitempty"`
}

// ThreadRef는 메시지가 속한 스레드다.
type ThreadRef struct {
	Name      string `json:"name,omitempty"`
	ThreadKey string `json:"threadKey,omitempty"`
}

// ChatMessage는 챗 메시지다. Name은 "spaces/AAAA/messages/BBBB" 형태다.
type ChatMessage struct {
	Name       string     `json:"name,omitempty"`
	Sender     *ChatUser  `json:"sender,omitempty"`
	CreateTime string     `json:"createTime,omitempty"`
	LastUpdate string     `json:"lastUpdateTime,omitempty"`
	Text       string     `json:"text,omitempty"`
	Thread     *ThreadRef `json:"thread,omitempty"`
	Space      *Space     `json:"space,omitempty"`
}

// ChatMessageList는 메시지 목록 한 쪽이다.
type ChatMessageList struct {
	Messages      []ChatMessage `json:"messages"`
	NextPageToken string        `json:"nextPageToken,omitempty"`
}

// Membership은 스페이스 멤버다.
type Membership struct {
	Name   string    `json:"name,omitempty"`
	State  string    `json:"state,omitempty"`
	Role   string    `json:"role,omitempty"`
	Member *ChatUser `json:"member,omitempty"`
}

// ListOpts와 별개로 챗 목록의 조건이다.
type ChatListOpts struct {
	Filter    string
	OrderBy   string
	PageSize  int
	PageToken string
}

var (
	spaceName   = regexp.MustCompile(`^spaces/[A-Za-z0-9_-]+$`)
	messageName = regexp.MustCompile(`^spaces/[A-Za-z0-9_-]+/messages/[A-Za-z0-9._-]+$`)
)

// SpaceName은 "AAAA"나 "spaces/AAAA"를 "spaces/AAAA"로 맞추고 형식을 검사한다.
func SpaceName(s string) (string, error) {
	if !strings.HasPrefix(s, "spaces/") {
		s = "spaces/" + s
	}
	if !spaceName.MatchString(s) {
		return "", fmt.Errorf("스페이스 이름이 올바르지 않습니다: %q (spaces/<ID>)", s)
	}
	return s, nil
}

// MessageName은 메시지 이름("spaces/AAAA/messages/BBBB")을 검사한다.
func MessageName(s string) (string, error) {
	if !messageName.MatchString(s) {
		return "", fmt.Errorf("메시지 이름이 올바르지 않습니다: %q (spaces/<ID>/messages/<ID>)", s)
	}
	return s, nil
}

// ListSpaces는 내가 속한 스페이스를 가져온다.
func (c *Client) ListSpaces(ctx context.Context, o ChatListOpts) (*SpaceList, error) {
	var out SpaceList
	q := qs("filter", o.Filter, "pageSize", itoa(o.PageSize), "pageToken", o.PageToken)
	return &out, c.call(ctx, Chat, "GET", "spaces", q, nil, &out)
}

// GetSpace는 스페이스 하나를 가져온다.
func (c *Client) GetSpace(ctx context.Context, name string) (*Space, error) {
	n, err := SpaceName(name)
	if err != nil {
		return nil, err
	}
	var out Space
	return &out, c.call(ctx, Chat, "GET", n, nil, nil, &out)
}

// CreateSpace는 이름 있는 스페이스를 만든다.
func (c *Client) CreateSpace(ctx context.Context, displayName string) (*Space, error) {
	if displayName == "" {
		return nil, fmt.Errorf("스페이스 이름이 비었습니다")
	}
	var out Space
	return &out, c.call(ctx, Chat, "POST", "spaces", nil, Space{DisplayName: displayName, SpaceType: "SPACE"}, &out)
}

// ListMembers는 스페이스의 멤버를 가져온다.
func (c *Client) ListMembers(ctx context.Context, space string, o ChatListOpts) ([]Membership, string, error) {
	n, err := SpaceName(space)
	if err != nil {
		return nil, "", err
	}
	var out struct {
		Memberships   []Membership `json:"memberships"`
		NextPageToken string       `json:"nextPageToken"`
	}
	q := qs("filter", o.Filter, "pageSize", itoa(o.PageSize), "pageToken", o.PageToken)
	err = c.call(ctx, Chat, "GET", n+"/members", q, nil, &out)
	return out.Memberships, out.NextPageToken, err
}

// ListChatMessages는 스페이스의 메시지를 가져온다. filter는 createTime 조건 등이다.
func (c *Client) ListChatMessages(ctx context.Context, space string, o ChatListOpts) (*ChatMessageList, error) {
	n, err := SpaceName(space)
	if err != nil {
		return nil, err
	}
	var out ChatMessageList
	q := qs("filter", o.Filter, "orderBy", o.OrderBy, "pageSize", itoa(o.PageSize), "pageToken", o.PageToken)
	return &out, c.call(ctx, Chat, "GET", n+"/messages", q, nil, &out)
}

// GetChatMessage는 메시지 하나를 가져온다.
func (c *Client) GetChatMessage(ctx context.Context, name string) (*ChatMessage, error) {
	n, err := MessageName(name)
	if err != nil {
		return nil, err
	}
	var out ChatMessage
	return &out, c.call(ctx, Chat, "GET", n, nil, nil, &out)
}

// CreateChatMessage는 스페이스에 메시지를 보낸다. thread(이름)나 threadKey로 스레드에 답한다.
func (c *Client) CreateChatMessage(ctx context.Context, space, text, thread, threadKey string) (*ChatMessage, error) {
	n, err := SpaceName(space)
	if err != nil {
		return nil, err
	}
	if text == "" {
		return nil, fmt.Errorf("메시지 본문이 비었습니다")
	}
	msg := ChatMessage{Text: text}
	q := qs()
	switch {
	case thread != "":
		msg.Thread = &ThreadRef{Name: thread}
		q.Set("messageReplyOption", "REPLY_MESSAGE_FALLBACK_TO_NEW_THREAD")
	case threadKey != "":
		msg.Thread = &ThreadRef{ThreadKey: threadKey}
		q.Set("messageReplyOption", "REPLY_MESSAGE_FALLBACK_TO_NEW_THREAD")
	}
	var out ChatMessage
	return &out, c.call(ctx, Chat, "POST", n+"/messages", q, msg, &out)
}

// UpdateChatMessage는 내가 보낸 메시지의 본문을 고친다.
func (c *Client) UpdateChatMessage(ctx context.Context, name, text string) (*ChatMessage, error) {
	n, err := MessageName(name)
	if err != nil {
		return nil, err
	}
	var out ChatMessage
	return &out, c.call(ctx, Chat, "PATCH", n, qs("updateMask", "text"), ChatMessage{Text: text}, &out)
}
