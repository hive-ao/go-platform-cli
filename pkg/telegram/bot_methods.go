// @author Seok Kyun. Choi.
// @since 2026-12-10
package telegram

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
)

// User는 봇 API의 User다.
type User struct {
	ID        int64  `json:"id"`
	IsBot     bool   `json:"is_bot"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name,omitempty"`
	Username  string `json:"username,omitempty"`
}

// Chat은 봇 API의 Chat이다. getChat은 더 많은 필드를 주지만 자주 쓰는 것만 싣는다 —
// 전체는 GetChatRaw로 받는다.
type Chat struct {
	ID       int64  `json:"id"`
	Type     string `json:"type"`
	Title    string `json:"title,omitempty"`
	Username string `json:"username,omitempty"`
	First    string `json:"first_name,omitempty"`
	Last     string `json:"last_name,omitempty"`
}

// Message는 봇 API의 Message(자주 쓰는 필드)다.
type Message struct {
	MessageID int64  `json:"message_id"`
	From      *User  `json:"from,omitempty"`
	Chat      Chat   `json:"chat"`
	Date      int64  `json:"date"`
	Text      string `json:"text,omitempty"`
	Caption   string `json:"caption,omitempty"`
}

// Update는 getUpdates·웹훅이 주는 업데이트다. Raw에 서버가 준 JSON 전체가 남는다
// (메시지 외 종류 — callback_query·chat_member 등 — 도 잃지 않도록).
type Update struct {
	UpdateID      int64           `json:"update_id"`
	Message       *Message        `json:"message,omitempty"`
	EditedMessage *Message        `json:"edited_message,omitempty"`
	ChannelPost   *Message        `json:"channel_post,omitempty"`
	Raw           json.RawMessage `json:"-"`
}

// MarshalJSON은 Raw가 있으면 서버 JSON 전체를 그대로 낸다.
func (u Update) MarshalJSON() ([]byte, error) {
	if len(u.Raw) > 0 {
		return u.Raw, nil
	}
	type plain Update
	return json.Marshal(plain(u))
}

// FileInfo는 getFile 결과다.
type FileInfo struct {
	FileID       string `json:"file_id"`
	FileUniqueID string `json:"file_unique_id"`
	FileSize     int64  `json:"file_size,omitempty"`
	FilePath     string `json:"file_path,omitempty"`
}

// WebhookInfo는 getWebhookInfo 결과다.
type WebhookInfo struct {
	URL                  string   `json:"url"`
	HasCustomCertificate bool     `json:"has_custom_certificate"`
	PendingUpdateCount   int      `json:"pending_update_count"`
	IPAddress            string   `json:"ip_address,omitempty"`
	LastErrorDate        int64    `json:"last_error_date,omitempty"`
	LastErrorMessage     string   `json:"last_error_message,omitempty"`
	MaxConnections       int      `json:"max_connections,omitempty"`
	AllowedUpdates       []string `json:"allowed_updates,omitempty"`
}

func decode[T any](raw json.RawMessage, err error) (T, error) {
	var v T
	if err != nil {
		return v, err
	}
	if e := json.Unmarshal(raw, &v); e != nil {
		return v, fmt.Errorf("봇 API 결과를 해석할 수 없습니다: %w", e)
	}
	return v, nil
}

func setStr(v url.Values, k, s string) {
	if s != "" {
		v.Set(k, s)
	}
}

func setInt(v url.Values, k string, n int64) {
	if n != 0 {
		v.Set(k, strconv.FormatInt(n, 10))
	}
}

func setBool(v url.Values, k string, b bool) {
	if b {
		v.Set(k, "true")
	}
}

// GetMe는 봇 자신의 정보를 돌려준다.
func (b *Bot) GetMe(ctx context.Context) (User, error) {
	return decode[User](b.Call(ctx, "getMe", nil))
}

// GetUpdatesParams는 getUpdates 매개변수다. TimeoutSec > 0이면 롱폴링이고, HTTP 제한 시간은
// 그만큼 늘려야 하므로 호출자가 NewBot의 timeout을 그보다 크게 잡는다.
type GetUpdatesParams struct {
	Offset         int64
	Limit          int
	TimeoutSec     int
	AllowedUpdates []string
}

// GetUpdates는 대기 중인 업데이트를 받는다. 확인(offset 올리기)은 호출자가 다음 Offset으로 한다.
func (b *Bot) GetUpdates(ctx context.Context, p GetUpdatesParams) ([]Update, error) {
	v := url.Values{}
	setInt(v, "offset", p.Offset)
	if p.Limit > 0 {
		v.Set("limit", strconv.Itoa(p.Limit))
	}
	if p.TimeoutSec > 0 {
		v.Set("timeout", strconv.Itoa(p.TimeoutSec))
	}
	if len(p.AllowedUpdates) > 0 {
		j, _ := json.Marshal(p.AllowedUpdates)
		v.Set("allowed_updates", string(j))
	}
	raw, err := b.Call(ctx, "getUpdates", v)
	if err != nil {
		return nil, err
	}
	var items []json.RawMessage
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, fmt.Errorf("봇 API 결과를 해석할 수 없습니다: %w", err)
	}
	out := make([]Update, 0, len(items))
	for _, it := range items {
		var u Update
		if err := json.Unmarshal(it, &u); err != nil {
			return nil, fmt.Errorf("업데이트를 해석할 수 없습니다: %w", err)
		}
		u.Raw = it
		out = append(out, u)
	}
	return out, nil
}

// SendMessageParams는 sendMessage 매개변수다. ChatID는 숫자 id, "@채널이름"이다.
type SendMessageParams struct {
	ChatID             string
	Text               string
	ParseMode          string // "", "HTML", "MarkdownV2"
	ReplyToMessageID   int64
	ThreadID           int64
	Silent             bool
	DisableLinkPreview bool
	ProtectContent     bool
	ReplyMarkupJSON    string // InlineKeyboardMarkup 등 JSON
}

// SendMessage는 텍스트 메시지를 보낸다.
func (b *Bot) SendMessage(ctx context.Context, p SendMessageParams) (Message, error) {
	if p.ChatID == "" || p.Text == "" {
		return Message{}, fmt.Errorf("chat id와 text가 필요합니다")
	}
	v := url.Values{"chat_id": {p.ChatID}, "text": {p.Text}}
	setStr(v, "parse_mode", p.ParseMode)
	setInt(v, "reply_to_message_id", p.ReplyToMessageID)
	setInt(v, "message_thread_id", p.ThreadID)
	setBool(v, "disable_notification", p.Silent)
	setBool(v, "disable_web_page_preview", p.DisableLinkPreview)
	setBool(v, "protect_content", p.ProtectContent)
	setStr(v, "reply_markup", p.ReplyMarkupJSON)
	return decode[Message](b.Call(ctx, "sendMessage", v))
}

// FileKinds는 SendFile이 받는 종류와 봇 API 메서드·필드 이름이다.
var FileKinds = map[string][2]string{
	"document":  {"sendDocument", "document"},
	"photo":     {"sendPhoto", "photo"},
	"video":     {"sendVideo", "video"},
	"audio":     {"sendAudio", "audio"},
	"voice":     {"sendVoice", "voice"},
	"animation": {"sendAnimation", "animation"},
}

// SendFileParams는 파일 보내기 매개변수다. Source는 로컬 파일 경로(업로드), 그렇지 않으면
// file_id나 http(s) URL로 보고 그대로 넘긴다.
type SendFileParams struct {
	ChatID    string
	Kind      string // FileKinds의 키. 비우면 document
	Source    string
	Caption   string
	ParseMode string
	Silent    bool
	ReplyTo   int64
}

// SendFile은 파일을 보낸다.
func (b *Bot) SendFile(ctx context.Context, p SendFileParams) (Message, error) {
	kind := p.Kind
	if kind == "" {
		kind = "document"
	}
	mf, ok := FileKinds[kind]
	if !ok {
		return Message{}, fmt.Errorf("파일 종류가 올바르지 않습니다: %q (document·photo·video·audio·voice·animation)", kind)
	}
	if p.ChatID == "" || p.Source == "" {
		return Message{}, fmt.Errorf("chat id와 파일이 필요합니다")
	}
	v := url.Values{"chat_id": {p.ChatID}}
	setStr(v, "caption", p.Caption)
	setStr(v, "parse_mode", p.ParseMode)
	setBool(v, "disable_notification", p.Silent)
	setInt(v, "reply_to_message_id", p.ReplyTo)
	if st, err := os.Stat(p.Source); err == nil && !st.IsDir() {
		return decode[Message](b.CallFile(ctx, mf[0], v, File{Field: mf[1], Path: p.Source}))
	}
	if strings.ContainsAny(p.Source, `/\`) && !strings.HasPrefix(p.Source, "http://") && !strings.HasPrefix(p.Source, "https://") {
		return Message{}, fmt.Errorf("파일을 찾을 수 없습니다: %s", p.Source)
	}
	v.Set(mf[1], p.Source)
	return decode[Message](b.Call(ctx, mf[0], v))
}

// EditMessageText는 보낸 메시지의 텍스트를 고친다(채팅에 있는 메시지만).
func (b *Bot) EditMessageText(ctx context.Context, chatID string, messageID int64, text, parseMode string) (Message, error) {
	if chatID == "" || messageID == 0 || text == "" {
		return Message{}, fmt.Errorf("chat id·message id·text가 필요합니다")
	}
	v := url.Values{"chat_id": {chatID}, "message_id": {strconv.FormatInt(messageID, 10)}, "text": {text}}
	setStr(v, "parse_mode", parseMode)
	return decode[Message](b.Call(ctx, "editMessageText", v))
}

// ForwardMessage는 메시지를 다른 채팅으로 전달한다.
func (b *Bot) ForwardMessage(ctx context.Context, toChat, fromChat string, messageID int64, silent bool) (Message, error) {
	v := url.Values{"chat_id": {toChat}, "from_chat_id": {fromChat}, "message_id": {strconv.FormatInt(messageID, 10)}}
	setBool(v, "disable_notification", silent)
	return decode[Message](b.Call(ctx, "forwardMessage", v))
}

// SendChatAction은 "입력 중" 같은 표시를 보낸다.
func (b *Bot) SendChatAction(ctx context.Context, chatID, action string) error {
	_, err := b.Call(ctx, "sendChatAction", url.Values{"chat_id": {chatID}, "action": {action}})
	return err
}

// PinChatMessage는 메시지를 고정한다.
func (b *Bot) PinChatMessage(ctx context.Context, chatID string, messageID int64, silent bool) error {
	v := url.Values{"chat_id": {chatID}, "message_id": {strconv.FormatInt(messageID, 10)}}
	setBool(v, "disable_notification", silent)
	_, err := b.Call(ctx, "pinChatMessage", v)
	return err
}

// UnpinChatMessage는 고정을 푼다. messageID가 0이면 가장 최근 고정 메시지다.
func (b *Bot) UnpinChatMessage(ctx context.Context, chatID string, messageID int64) error {
	v := url.Values{"chat_id": {chatID}}
	setInt(v, "message_id", messageID)
	_, err := b.Call(ctx, "unpinChatMessage", v)
	return err
}

// GetChat은 채팅 정보를 돌려준다.
func (b *Bot) GetChat(ctx context.Context, chatID string) (Chat, error) {
	return decode[Chat](b.Call(ctx, "getChat", url.Values{"chat_id": {chatID}}))
}

// GetChatRaw는 getChat의 전체 결과(설명·권한·고정 메시지 등)다.
func (b *Bot) GetChatRaw(ctx context.Context, chatID string) (json.RawMessage, error) {
	return b.Call(ctx, "getChat", url.Values{"chat_id": {chatID}})
}

// GetChatMemberCount는 채팅 인원 수다.
func (b *Bot) GetChatMemberCount(ctx context.Context, chatID string) (int, error) {
	return decode[int](b.Call(ctx, "getChatMemberCount", url.Values{"chat_id": {chatID}}))
}

// GetChatAdministrators는 관리자 목록(ChatMember JSON 배열)이다.
func (b *Bot) GetChatAdministrators(ctx context.Context, chatID string) (json.RawMessage, error) {
	return b.Call(ctx, "getChatAdministrators", url.Values{"chat_id": {chatID}})
}

// GetChatMember는 채팅 구성원 한 명의 정보(ChatMember JSON)다.
func (b *Bot) GetChatMember(ctx context.Context, chatID string, userID int64) (json.RawMessage, error) {
	return b.Call(ctx, "getChatMember", url.Values{"chat_id": {chatID}, "user_id": {strconv.FormatInt(userID, 10)}})
}

// GetFile은 file_id의 내려받기 경로를 돌려준다.
func (b *Bot) GetFile(ctx context.Context, fileID string) (FileInfo, error) {
	return decode[FileInfo](b.Call(ctx, "getFile", url.Values{"file_id": {fileID}}))
}

// SetWebhookParams는 setWebhook 매개변수다.
type SetWebhookParams struct {
	URL            string
	SecretToken    string
	MaxConnections int
	AllowedUpdates []string
	DropPending    bool
}

// SetWebhook은 웹훅 주소를 등록한다.
func (b *Bot) SetWebhook(ctx context.Context, p SetWebhookParams) error {
	if p.URL == "" {
		return fmt.Errorf("웹훅 URL이 필요합니다")
	}
	v := url.Values{"url": {p.URL}}
	setStr(v, "secret_token", p.SecretToken)
	if p.MaxConnections > 0 {
		v.Set("max_connections", strconv.Itoa(p.MaxConnections))
	}
	if len(p.AllowedUpdates) > 0 {
		j, _ := json.Marshal(p.AllowedUpdates)
		v.Set("allowed_updates", string(j))
	}
	setBool(v, "drop_pending_updates", p.DropPending)
	_, err := b.Call(ctx, "setWebhook", v)
	return err
}

// GetWebhookInfo는 웹훅 상태를 돌려준다.
func (b *Bot) GetWebhookInfo(ctx context.Context) (WebhookInfo, error) {
	return decode[WebhookInfo](b.Call(ctx, "getWebhookInfo", nil))
}
