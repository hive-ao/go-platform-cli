// @author Seok Kyun. Choi.
// @since 2026-12-10
package telegram

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/gotd/td/bin"
	"github.com/gotd/td/telegram"
	"github.com/gotd/td/tg"
	"github.com/gotd/td/tgerr"
)

// fakeInvoker는 요청 타입별로 고정 응답을 채우는 가짜 MTProto 연결이다.
type fakeInvoker struct {
	handle func(input bin.Encoder) (bin.Encoder, error)
	seen   []bin.Encoder
}

func (f *fakeInvoker) Invoke(_ context.Context, input bin.Encoder, output bin.Decoder) error {
	f.seen = append(f.seen, input)
	resp, err := f.handle(input)
	if err != nil {
		return err
	}
	var buf bin.Buffer
	if err := resp.Encode(&buf); err != nil {
		return err
	}
	return output.Decode(&buf)
}

func newAcct(h func(bin.Encoder) (bin.Encoder, error)) (*Account, *fakeInvoker) {
	f := &fakeInvoker{handle: h}
	return NewAccount(f, 0), f
}

func fixtureDialogs() *tg.MessagesDialogs {
	return &tg.MessagesDialogs{
		Dialogs: []tg.DialogClass{
			&tg.Dialog{Peer: &tg.PeerUser{UserID: 11}, TopMessage: 5, UnreadCount: 2, Pinned: true},
			&tg.Dialog{Peer: &tg.PeerChannel{ChannelID: 77}, TopMessage: 9},
		},
		Messages: []tg.MessageClass{
			&tg.Message{ID: 5, PeerID: &tg.PeerUser{UserID: 11}, Date: 100, Message: "안녕"},
			&tg.Message{ID: 9, PeerID: &tg.PeerChannel{ChannelID: 77}, Date: 200, Message: "공지"},
		},
		Users: []tg.UserClass{&tg.User{ID: 11, AccessHash: 111, FirstName: "민수", LastName: "김", Username: "minsu"}},
		Chats: []tg.ChatClass{&tg.Channel{ID: 77, AccessHash: 777, Title: "팀 채널", Username: "team", Photo: &tg.ChatPhotoEmpty{}}},
	}
}

func TestDialogs(t *testing.T) {
	a, f := newAcct(func(in bin.Encoder) (bin.Encoder, error) {
		if _, ok := in.(*tg.MessagesGetDialogsRequest); !ok {
			t.Fatalf("예상 밖 요청 %T", in)
		}
		return &tg.MessagesDialogsBox{Dialogs: fixtureDialogs()}, nil
	})
	ds, err := a.Dialogs(context.Background(), 10)
	if err != nil || len(ds) != 2 {
		t.Fatalf("%v %v", ds, err)
	}
	if ds[0].ID != 11 || ds[0].Kind != "user" || ds[0].Title != "민수 김" || ds[0].Unread != 2 || !ds[0].Pinned || ds[0].LastText != "안녕" {
		t.Errorf("ds[0] = %+v", ds[0])
	}
	if ds[1].ID != -1000000000077 || ds[1].Kind != "channel" || ds[1].Username != "team" {
		t.Errorf("ds[1] = %+v", ds[1])
	}
	if req := f.seen[0].(*tg.MessagesGetDialogsRequest); req.Limit != 10 {
		t.Errorf("limit = %d", req.Limit)
	}
}

func TestResolvePeerForms(t *testing.T) {
	a, _ := newAcct(func(in bin.Encoder) (bin.Encoder, error) {
		switch r := in.(type) {
		case *tg.ContactsResolveUsernameRequest:
			if r.Username != "minsu" {
				return nil, tgerr.New(400, "USERNAME_NOT_OCCUPIED")
			}
			return &tg.ContactsResolvedPeer{Peer: &tg.PeerUser{UserID: 11}, Users: fixtureDialogs().Users}, nil
		case *tg.MessagesGetDialogsRequest:
			return &tg.MessagesDialogsBox{Dialogs: fixtureDialogs()}, nil
		case *tg.ContactsGetContactsRequest:
			return &tg.ContactsContactsBox{Contacts: &tg.ContactsContacts{Users: []tg.UserClass{&tg.User{ID: 11, AccessHash: 1, FirstName: "민수", Phone: "821012345678"}}}}, nil
		case *tg.UsersGetUsersRequest:
			return &tg.UserClassVector{Elems: []tg.UserClass{&tg.User{ID: 1, FirstName: "나", Username: "me"}}}, nil
		}
		t.Fatalf("예상 밖 요청 %T", in)
		return nil, nil
	})
	ctx := context.Background()
	if p, err := a.ResolvePeer(ctx, "@minsu"); err != nil || p.ID != 11 {
		t.Errorf("@이름: %+v %v", p, err)
	}
	if _, err := a.ResolvePeer(ctx, "@nobody"); err == nil {
		t.Error("없는 이름은 오류여야 한다")
	}
	if p, err := a.ResolvePeer(ctx, "-1000000000077"); err != nil || p.Kind != "channel" {
		t.Errorf("채널 id: %+v %v", p, err)
	}
	if _, err := a.ResolvePeer(ctx, "999"); err == nil {
		t.Error("대화 목록에 없는 id는 오류여야 한다")
	}
	if p, err := a.ResolvePeer(ctx, "+82 1012345678"); err != nil || p.ID != 11 {
		t.Errorf("전화번호: %+v %v", p, err)
	}
	if p, err := a.ResolvePeer(ctx, "me"); err != nil || p.ID != 1 {
		t.Errorf("me: %+v %v", p, err)
	}
	if _, err := a.ResolvePeer(ctx, " "); err == nil {
		t.Error("빈 값은 오류여야 한다")
	}
}

func TestHistoryAndSearch(t *testing.T) {
	msgs := &tg.MessagesMessages{
		Messages: []tg.MessageClass{
			&tg.Message{ID: 3, Out: true, PeerID: &tg.PeerUser{UserID: 11}, Date: 30, Message: "답장"},
			&tg.Message{ID: 2, PeerID: &tg.PeerUser{UserID: 11}, FromID: &tg.PeerUser{UserID: 11}, Date: 20, Message: "질문"},
			&tg.MessageEmpty{ID: 1},
		},
		Users: fixtureDialogs().Users,
	}
	var global, scoped bool
	a, f := newAcct(func(in bin.Encoder) (bin.Encoder, error) {
		switch in.(type) {
		case *tg.MessagesGetHistoryRequest:
			return &tg.MessagesMessagesBox{Messages: msgs}, nil
		case *tg.MessagesSearchGlobalRequest:
			global = true
			return &tg.MessagesMessagesBox{Messages: msgs}, nil
		case *tg.MessagesSearchRequest:
			scoped = true
			return &tg.MessagesMessagesBox{Messages: msgs}, nil
		}
		t.Fatalf("예상 밖 요청 %T", in)
		return nil, nil
	})
	ctx := context.Background()
	peer := Peer{ID: 11, Kind: "user", input: &tg.InputPeerUser{UserID: 11, AccessHash: 111}}
	ms, err := a.History(ctx, peer, 5, 40)
	if err != nil || len(ms) != 2 {
		t.Fatalf("%v %v", ms, err)
	}
	if ms[0].Text != "답장" || !ms[0].Out || ms[1].FromName != "민수 김" {
		t.Errorf("ms = %+v", ms)
	}
	if h := f.seen[0].(*tg.MessagesGetHistoryRequest); h.Limit != 5 || h.OffsetID != 40 {
		t.Errorf("req = %+v", h)
	}
	if _, err := a.Search(ctx, "질문", nil, 3); err != nil || !global {
		t.Errorf("전역 검색 안 탐: %v", err)
	}
	if _, err := a.Search(ctx, "질문", &peer, 3); err != nil || !scoped {
		t.Errorf("대화 안 검색 안 탐: %v", err)
	}
	if _, err := a.Search(ctx, " ", nil, 3); err == nil {
		t.Error("빈 검색어는 오류여야 한다")
	}
}

func TestSendAndContacts(t *testing.T) {
	a, f := newAcct(func(in bin.Encoder) (bin.Encoder, error) {
		switch in.(type) {
		case *tg.MessagesSendMessageRequest:
			return &tg.UpdatesBox{Updates: &tg.UpdateShortSentMessage{ID: 123}}, nil
		case *tg.ContactsGetContactsRequest:
			return &tg.ContactsContactsBox{Contacts: &tg.ContactsContacts{Users: []tg.UserClass{&tg.User{ID: 11, FirstName: "민수", Username: "minsu", Phone: "82101"}}}}, nil
		}
		t.Fatalf("예상 밖 요청 %T", in)
		return nil, nil
	})
	ctx := context.Background()
	peer := Peer{ID: 11, input: &tg.InputPeerUser{UserID: 11}}
	r, err := a.Send(ctx, peer, "hello", SendOptions{ReplyTo: 4, Silent: true})
	if err != nil || r.ID != 123 {
		t.Fatalf("%+v %v", r, err)
	}
	req := f.seen[0].(*tg.MessagesSendMessageRequest)
	if req.Message != "hello" || !req.Silent || req.RandomID == 0 {
		t.Errorf("req = %+v", req)
	}
	if rt, ok := req.ReplyTo.(*tg.InputReplyToMessage); !ok || rt.ReplyToMsgID != 4 {
		t.Errorf("reply = %+v", req.ReplyTo)
	}
	if _, err := a.Send(ctx, peer, "  ", SendOptions{}); err == nil {
		t.Error("빈 텍스트는 오류여야 한다")
	}
	cs, err := a.Contacts(ctx)
	if err != nil || len(cs) != 1 || cs[0].Username != "minsu" || cs[0].Phone != "82101" {
		t.Fatalf("%+v %v", cs, err)
	}
}

func TestSendPacing(t *testing.T) {
	a, _ := newAcct(func(bin.Encoder) (bin.Encoder, error) {
		return &tg.UpdatesBox{Updates: &tg.UpdateShortSentMessage{ID: 1}}, nil
	})
	a.pace.interval = time.Second
	var slept []time.Duration
	a.pace.sleep = func(_ context.Context, d time.Duration) error { slept = append(slept, d); return nil }
	peer := Peer{ID: 1, input: &tg.InputPeerSelf{}}
	for i := 0; i < 3; i++ {
		if _, err := a.Send(context.Background(), peer, "x", SendOptions{}); err != nil {
			t.Fatal(err)
		}
	}
	if len(slept) != 2 {
		t.Errorf("두 번째·세 번째 보내기 앞에서 기다려야 한다: %v", slept)
	}
}

func TestFloodRetryMiddleware(t *testing.T) {
	var calls int
	var slept time.Duration
	sleep := func(_ context.Context, d time.Duration) error { slept += d; return nil }
	next := telegram.InvokeFunc(func(context.Context, bin.Encoder, bin.Decoder) error {
		calls++
		if calls == 1 {
			return tgerr.New(420, "FLOOD_WAIT_5")
		}
		return nil
	})
	h := floodRetry(30*time.Second, sleep).Handle(next)
	if err := h(context.Background(), &tg.UsersGetUsersRequest{}, &tg.UserClassVector{}); err != nil {
		t.Fatal(err)
	}
	if calls != 2 || slept < 5*time.Second {
		t.Errorf("calls=%d slept=%v", calls, slept)
	}

	calls, slept = 0, 0
	long := telegram.InvokeFunc(func(context.Context, bin.Encoder, bin.Decoder) error {
		calls++
		return tgerr.New(420, "FLOOD_WAIT_3600")
	})
	err := floodRetry(30*time.Second, sleep).Handle(long)(context.Background(), &tg.UsersGetUsersRequest{}, &tg.UserClassVector{})
	var fw *FloodWaitError
	if !errors.As(err, &fw) || fw.Wait != time.Hour || calls != 1 || slept != 0 {
		t.Errorf("err=%v calls=%d slept=%v", err, calls, slept)
	}
	other := telegram.InvokeFunc(func(context.Context, bin.Encoder, bin.Decoder) error { return tgerr.New(400, "PEER_ID_INVALID") })
	if err := floodRetry(time.Second, sleep).Handle(other)(context.Background(), &tg.UsersGetUsersRequest{}, &tg.UserClassVector{}); !tgerr.Is(err, "PEER_ID_INVALID") {
		t.Errorf("다른 오류는 그대로: %v", err)
	}
}

func TestSessionRoundTripAndGuards(t *testing.T) {
	raw := []byte(`{"Version":1,"Data":{"DC":2}}`)
	s := EncodeSession(raw)
	back, err := DecodeSession(" " + s + "\n")
	if err != nil || string(back) != string(raw) {
		t.Fatalf("%q %v", back, err)
	}
	if _, err := DecodeSession("***"); err == nil {
		t.Error("깨진 세션은 오류여야 한다")
	}
	ctx := context.Background()
	if err := RunAccount(ctx, AccountConfig{}, nil); err == nil {
		t.Error("api id 없으면 오류")
	}
	if err := RunAccount(ctx, AccountConfig{APIID: 1, APIHash: "h"}, nil); !errors.Is(err, ErrNotLoggedIn) {
		t.Errorf("세션 없으면 ErrNotLoggedIn: %v", err)
	}
	if ok, _, err := Status(ctx, AccountConfig{APIID: 1, APIHash: "h"}); ok || err != nil {
		t.Errorf("세션 없는 상태 = %v %v", ok, err)
	}
	if err := LogOut(ctx, AccountConfig{APIID: 1, APIHash: "h"}); !errors.Is(err, ErrNotLoggedIn) {
		t.Errorf("세션 없는 logout: %v", err)
	}
}
