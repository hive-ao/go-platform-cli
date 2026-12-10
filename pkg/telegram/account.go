// @author Seok Kyun. Choi.
// @since 2026-12-10
package telegram

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gotd/td/tg"
)

// Peer는 대화 상대(사용자·그룹·채널) 하나다. ID는 봇 API와 같은 표기다 — 사용자는 양수,
// 일반 그룹은 -id, 채널·슈퍼그룹은 -100<id>.
type Peer struct {
	ID       int64  `json:"id"`
	Kind     string `json:"kind"` // user | chat | channel
	Title    string `json:"title"`
	Username string `json:"username,omitempty"`

	input tg.InputPeerClass
}

// Dialog는 대화 목록의 한 줄이다.
type Dialog struct {
	Peer
	Unread   int    `json:"unread"`
	Pinned   bool   `json:"pinned,omitempty"`
	LastDate int64  `json:"last_date,omitempty"`
	LastText string `json:"last_text,omitempty"`
}

// AccountMessage는 계정 API로 읽은 메시지다.
type AccountMessage struct {
	ID       int    `json:"id"`
	Peer     int64  `json:"peer,omitempty"` // 검색 결과에서 어느 대화인지
	Date     int64  `json:"date"`
	FromID   int64  `json:"from_id,omitempty"`
	FromName string `json:"from_name,omitempty"`
	Out      bool   `json:"out"`
	Text     string `json:"text"`
}

// Contact는 연락처 한 명이다.
type Contact struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Username string `json:"username,omitempty"`
	Phone    string `json:"phone,omitempty"`
}

// Self는 로그인한 계정 정보다.
type Self struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Username string `json:"username,omitempty"`
	Phone    string `json:"phone,omitempty"`
	Bot      bool   `json:"bot,omitempty"`
}

// Account는 로그인된 계정 세션 위의 작업 모음이다. Invoker는 MTProto 연결(실제) 또는
// 테스트용 가짜다.
type Account struct {
	api  *tg.Client
	pace *pacer
	// maxDialogPages는 숫자 id로 상대를 찾을 때 훑는 대화 목록 쪽 수의 상한이다.
	maxDialogPages int
}

// NewAccount는 invoker 위에 Account를 만든다. 보내기 사이 간격은 sendInterval이다(0이면 두지 않는다).
func NewAccount(inv tg.Invoker, sendInterval time.Duration) *Account {
	return newAccount(tg.NewClient(inv), sendInterval)
}

func newAccount(api *tg.Client, sendInterval time.Duration) *Account {
	return &Account{api: api, pace: newPacer(sendInterval), maxDialogPages: 5}
}

func userName(u *tg.User) string {
	n := strings.TrimSpace(u.FirstName + " " + u.LastName)
	if n == "" {
		n = u.Username
	}
	return n
}

// Me는 로그인한 계정 정보를 돌려준다.
func (a *Account) Me(ctx context.Context) (Self, error) {
	us, err := a.api.UsersGetUsers(ctx, []tg.InputUserClass{&tg.InputUserSelf{}})
	if err != nil {
		return Self{}, err
	}
	for _, c := range us {
		if u, ok := c.(*tg.User); ok {
			return Self{ID: u.ID, Name: userName(u), Username: u.Username, Phone: u.Phone, Bot: u.Bot}, nil
		}
	}
	return Self{}, ErrNotLoggedIn
}

// entityIndex는 응답에 딸려 온 사용자·채팅을 마크된 id로 찾게 한다.
type entityIndex map[int64]Peer

func markedChannel(id int64) int64 { return -1000000000000 - id }

func buildIndex(users []tg.UserClass, chats []tg.ChatClass) entityIndex {
	idx := entityIndex{}
	for _, uc := range users {
		u, ok := uc.(*tg.User)
		if !ok {
			continue
		}
		idx[u.ID] = Peer{ID: u.ID, Kind: "user", Title: userName(u), Username: u.Username,
			input: &tg.InputPeerUser{UserID: u.ID, AccessHash: u.AccessHash}}
	}
	for _, cc := range chats {
		switch c := cc.(type) {
		case *tg.Chat:
			idx[-c.ID] = Peer{ID: -c.ID, Kind: "chat", Title: c.Title, input: &tg.InputPeerChat{ChatID: c.ID}}
		case *tg.Channel:
			id := markedChannel(c.ID)
			idx[id] = Peer{ID: id, Kind: "channel", Title: c.Title, Username: c.Username,
				input: &tg.InputPeerChannel{ChannelID: c.ID, AccessHash: c.AccessHash}}
		}
	}
	return idx
}

func peerKey(p tg.PeerClass) int64 {
	switch v := p.(type) {
	case *tg.PeerUser:
		return v.UserID
	case *tg.PeerChat:
		return -v.ChatID
	case *tg.PeerChannel:
		return markedChannel(v.ChannelID)
	}
	return 0
}

func msgSummary(m tg.MessageClass, idx entityIndex) (AccountMessage, bool) {
	msg, ok := m.(*tg.Message)
	if !ok {
		return AccountMessage{}, false
	}
	out := AccountMessage{ID: msg.ID, Date: int64(msg.Date), Out: msg.Out, Text: msg.Message}
	if msg.PeerID != nil {
		out.Peer = peerKey(msg.PeerID)
	}
	if from, ok := msg.GetFromID(); ok {
		out.FromID = peerKey(from)
		if p, ok := idx[out.FromID]; ok {
			out.FromName = p.Title
		}
	} else if msg.Out == false && out.Peer > 0 {
		out.FromID = out.Peer
		out.FromName = idx[out.Peer].Title
	}
	return out, true
}

// Dialogs는 대화 목록을 최근 순으로 최대 limit개 돌려준다.
func (a *Account) Dialogs(ctx context.Context, limit int) ([]Dialog, error) {
	if limit <= 0 {
		limit = 20
	}
	res, err := a.api.MessagesGetDialogs(ctx, &tg.MessagesGetDialogsRequest{
		OffsetPeer: &tg.InputPeerEmpty{}, Limit: limit,
	})
	if err != nil {
		return nil, err
	}
	return dialogsFrom(res), nil
}

func dialogsFrom(res tg.MessagesDialogsClass) []Dialog {
	m, ok := res.AsModified()
	if !ok {
		return nil
	}
	idx := buildIndex(m.GetUsers(), m.GetChats())
	last := map[int64]AccountMessage{}
	for _, mc := range m.GetMessages() {
		if am, ok := msgSummary(mc, idx); ok {
			last[am.Peer] = am
		}
	}
	var out []Dialog
	for _, dc := range m.GetDialogs() {
		d, ok := dc.(*tg.Dialog)
		if !ok {
			continue
		}
		k := peerKey(d.Peer)
		p, ok := idx[k]
		if !ok {
			continue
		}
		dl := Dialog{Peer: p, Unread: d.UnreadCount, Pinned: d.Pinned}
		if lm, ok := last[k]; ok {
			dl.LastDate, dl.LastText = lm.Date, lm.Text
		}
		out = append(out, dl)
	}
	return out
}

// ResolvePeer는 "me"·"@이름"·이름·전화번호(+82…)·숫자 id(봇 API 표기)를 대화 상대로 바꾼다.
// 숫자 id는 계정의 대화 목록에서 찾는다 — 대화 목록에 없는 상대는 @이름으로 부른다.
func (a *Account) ResolvePeer(ctx context.Context, s string) (Peer, error) {
	s = strings.TrimSpace(s)
	switch {
	case s == "":
		return Peer{}, errors.New("대화 상대가 비었습니다")
	case s == "me" || s == "self":
		me, err := a.Me(ctx)
		if err != nil {
			return Peer{}, err
		}
		return Peer{ID: me.ID, Kind: "user", Title: me.Name, Username: me.Username, input: &tg.InputPeerSelf{}}, nil
	}
	if strings.HasPrefix(s, "+") {
		return a.contactByPhone(ctx, strings.ReplaceAll(s, " ", ""))
	}
	if id, err := strconv.ParseInt(s, 10, 64); err == nil {
		return a.peerByID(ctx, id)
	}
	name := strings.TrimPrefix(s, "@")
	if name == "" {
		return Peer{}, errors.New("사용자 이름이 비었습니다")
	}
	res, err := a.api.ContactsResolveUsername(ctx, &tg.ContactsResolveUsernameRequest{Username: name})
	if err != nil {
		return Peer{}, err
	}
	idx := buildIndex(res.Users, res.Chats)
	if p, ok := idx[peerKey(res.Peer)]; ok {
		return p, nil
	}
	return Peer{}, fmt.Errorf("%q을(를) 찾을 수 없습니다", s)
}

func (a *Account) peerByID(ctx context.Context, id int64) (Peer, error) {
	var offDate, offID int
	var offPeer tg.InputPeerClass = &tg.InputPeerEmpty{}
	for page := 0; page < a.maxDialogPages; page++ {
		res, err := a.api.MessagesGetDialogs(ctx, &tg.MessagesGetDialogsRequest{
			OffsetDate: offDate, OffsetID: offID, OffsetPeer: offPeer, Limit: 100,
		})
		if err != nil {
			return Peer{}, err
		}
		m, ok := res.AsModified()
		if !ok {
			break
		}
		idx := buildIndex(m.GetUsers(), m.GetChats())
		if p, ok := idx[id]; ok {
			return p, nil
		}
		dialogs := m.GetDialogs()
		if len(dialogs) < 100 {
			break
		}
		// 다음 쪽의 기준은 이 쪽 마지막 대화의 마지막 메시지다.
		lastDialog, ok := dialogs[len(dialogs)-1].(*tg.Dialog)
		if !ok {
			break
		}
		k := peerKey(lastDialog.Peer)
		p, ok := idx[k]
		if !ok {
			break
		}
		offPeer, offID = p.input, lastDialog.TopMessage
		for _, mc := range m.GetMessages() {
			if msg, ok := mc.(*tg.Message); ok && msg.ID == lastDialog.TopMessage && peerKey(msg.PeerID) == k {
				offDate = msg.Date
			}
		}
	}
	return Peer{}, fmt.Errorf("대화 목록에서 id %d를 찾을 수 없습니다 — @이름으로 지정하세요", id)
}

func (a *Account) contactByPhone(ctx context.Context, phone string) (Peer, error) {
	want := strings.TrimPrefix(phone, "+")
	res, err := a.api.ContactsGetContacts(ctx, 0)
	if err != nil {
		return Peer{}, err
	}
	if c, ok := res.AsModified(); ok {
		for _, uc := range c.Users {
			if u, ok := uc.(*tg.User); ok && strings.TrimPrefix(u.Phone, "+") == want {
				return buildIndex([]tg.UserClass{u}, nil)[u.ID], nil
			}
		}
	}
	return Peer{}, fmt.Errorf("연락처에 %s이(가) 없습니다", phone)
}

// History는 peer의 최근 메시지를 최신부터 limit개 돌려준다. beforeID가 0이 아니면 그 id보다 오래된 것부터다.
func (a *Account) History(ctx context.Context, peer Peer, limit, beforeID int) ([]AccountMessage, error) {
	if limit <= 0 {
		limit = 20
	}
	res, err := a.api.MessagesGetHistory(ctx, &tg.MessagesGetHistoryRequest{Peer: peer.input, Limit: limit, OffsetID: beforeID})
	if err != nil {
		return nil, err
	}
	return messagesFrom(res), nil
}

func messagesFrom(res tg.MessagesMessagesClass) []AccountMessage {
	m, ok := res.AsModified()
	if !ok {
		return nil
	}
	idx := buildIndex(m.GetUsers(), m.GetChats())
	var out []AccountMessage
	for _, mc := range m.GetMessages() {
		if am, ok := msgSummary(mc, idx); ok {
			out = append(out, am)
		}
	}
	return out
}

// Search는 메시지를 찾는다. peer가 nil이면 모든 대화에서(전역 검색), 아니면 그 대화 안에서다.
func (a *Account) Search(ctx context.Context, query string, peer *Peer, limit int) ([]AccountMessage, error) {
	if strings.TrimSpace(query) == "" {
		return nil, errors.New("검색어가 비었습니다")
	}
	if limit <= 0 {
		limit = 20
	}
	var res tg.MessagesMessagesClass
	var err error
	if peer != nil {
		res, err = a.api.MessagesSearch(ctx, &tg.MessagesSearchRequest{Peer: peer.input, Q: query, Filter: &tg.InputMessagesFilterEmpty{}, Limit: limit})
	} else {
		res, err = a.api.MessagesSearchGlobal(ctx, &tg.MessagesSearchGlobalRequest{Q: query, Filter: &tg.InputMessagesFilterEmpty{}, OffsetPeer: &tg.InputPeerEmpty{}, Limit: limit})
	}
	if err != nil {
		return nil, err
	}
	return messagesFrom(res), nil
}

// Contacts는 연락처 목록이다.
func (a *Account) Contacts(ctx context.Context) ([]Contact, error) {
	res, err := a.api.ContactsGetContacts(ctx, 0)
	if err != nil {
		return nil, err
	}
	c, ok := res.AsModified()
	if !ok {
		return nil, nil
	}
	var out []Contact
	for _, uc := range c.Users {
		if u, ok := uc.(*tg.User); ok {
			out = append(out, Contact{ID: u.ID, Name: userName(u), Username: u.Username, Phone: u.Phone})
		}
	}
	return out, nil
}

// SendResult는 보낸 메시지의 id다.
type SendResult struct {
	ID   int   `json:"id"`
	Peer int64 `json:"peer"`
}

// SendOptions는 Send의 선택 항목이다.
type SendOptions struct {
	ReplyTo       int
	Silent        bool
	NoLinkPreview bool
}

// Send는 peer에게 텍스트를 보낸다. 보내기 사이 간격을 두고, FLOOD_WAIT는 연결 쪽 미들웨어가 다룬다.
func (a *Account) Send(ctx context.Context, peer Peer, text string, o SendOptions) (SendResult, error) {
	if strings.TrimSpace(text) == "" {
		return SendResult{}, errors.New("보낼 텍스트가 비었습니다")
	}
	if err := a.pace.wait(ctx); err != nil {
		return SendResult{}, err
	}
	var rid [8]byte
	if _, err := rand.Read(rid[:]); err != nil {
		return SendResult{}, err
	}
	req := &tg.MessagesSendMessageRequest{
		Peer: peer.input, Message: text, RandomID: int64(binary.LittleEndian.Uint64(rid[:])),
		Silent: o.Silent, NoWebpage: o.NoLinkPreview,
	}
	if o.ReplyTo != 0 {
		req.ReplyTo = &tg.InputReplyToMessage{ReplyToMsgID: o.ReplyTo}
	}
	upd, err := a.api.MessagesSendMessage(ctx, req)
	if err != nil {
		return SendResult{}, err
	}
	return SendResult{ID: sentID(upd), Peer: peer.ID}, nil
}

func sentID(u tg.UpdatesClass) int {
	switch v := u.(type) {
	case *tg.UpdateShortSentMessage:
		return v.ID
	case *tg.UpdateShortMessage:
		return v.ID
	case *tg.Updates:
		return idFromUpdates(v.Updates)
	case *tg.UpdatesCombined:
		return idFromUpdates(v.Updates)
	}
	return 0
}

func idFromUpdates(us []tg.UpdateClass) int {
	for _, u := range us {
		switch v := u.(type) {
		case *tg.UpdateMessageID:
			return v.ID
		case *tg.UpdateNewMessage:
			if m, ok := v.Message.(*tg.Message); ok {
				return m.ID
			}
		case *tg.UpdateNewChannelMessage:
			if m, ok := v.Message.(*tg.Message); ok {
				return m.ID
			}
		}
	}
	return 0
}
