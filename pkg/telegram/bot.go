// @author Seok Kyun. Choi.
// @since 2026-12-10
package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// DefaultBaseURL은 공식 봇 API 주소다. 자체 호스팅 봇 API 서버나 테스트 서버는 WithBaseURL로 바꾼다.
const DefaultBaseURL = "https://api.telegram.org"

// Bot은 봇 API 클라이언트다. 토큰은 요청 경로에만 쓰고 오류·로그에 싣지 않는다.
type Bot struct {
	token        string
	baseURL      string
	http         *http.Client
	pace         *pacer
	maxFloodWait time.Duration
	sleep        sleeper
}

// BotOption은 Bot의 선택 설정이다.
type BotOption func(*Bot)

// WithBaseURL은 API 서버 주소를 바꾼다(끝의 "/"는 무시한다).
func WithBaseURL(u string) BotOption {
	return func(b *Bot) {
		if u = strings.TrimRight(u, "/"); u != "" {
			b.baseURL = u
		}
	}
}

// WithHTTPClient는 HTTP 클라이언트를 바꾼다.
func WithHTTPClient(c *http.Client) BotOption { return func(b *Bot) { b.http = c } }

// WithSendInterval은 보내기 계열 호출 사이의 최소 간격을 바꾼다(0이면 두지 않는다).
func WithSendInterval(d time.Duration) BotOption { return func(b *Bot) { b.pace.interval = d } }

// WithMaxFloodWait은 429 retry_after를 기다려 줄 최대 시간을 바꾼다(0이면 기다리지 않는다).
func WithMaxFloodWait(d time.Duration) BotOption { return func(b *Bot) { b.maxFloodWait = d } }

// NewBot은 봇 토큰으로 클라이언트를 만든다. timeout은 요청 하나의 제한 시간(초)이고 0이면 60초다.
// getUpdates 롱폴링은 호출마다 그 timeout만큼 더 기다린다.
func NewBot(token string, timeoutSec int, opts ...BotOption) *Bot {
	if timeoutSec <= 0 {
		timeoutSec = 60
	}
	b := &Bot{
		token:        token,
		baseURL:      DefaultBaseURL,
		http:         &http.Client{Timeout: time.Duration(timeoutSec) * time.Second},
		pace:         newPacer(DefaultSendInterval),
		maxFloodWait: DefaultMaxFloodWait,
		sleep:        realSleep,
	}
	for _, o := range opts {
		o(b)
	}
	b.pace.sleep = b.sleep
	return b
}

// sendPrefixes는 보내기 속도 제한을 거는 봇 API 메서드의 접두 목록이다.
var sendPrefixes = []string{"send", "edit", "forward", "copy", "pin", "unpin", "answer", "set"}

func isSend(method string) bool {
	for _, p := range sendPrefixes {
		if strings.HasPrefix(method, p) {
			return true
		}
	}
	return false
}

// File은 업로드할 파일 하나다. Path의 내용을 Field 이름의 multipart 파트로 보낸다.
type File struct {
	Field string
	Path  string
}

type envelope struct {
	OK          bool            `json:"ok"`
	Result      json.RawMessage `json:"result"`
	Description string          `json:"description"`
	ErrorCode   int             `json:"error_code"`
	Parameters  *struct {
		RetryAfter      int   `json:"retry_after"`
		MigrateToChatID int64 `json:"migrate_to_chat_id"`
	} `json:"parameters"`
}

// Call은 봇 API 메서드를 부르고 result JSON을 그대로 돌려준다. params는 폼으로 보내므로
// 중첩 값(reply_markup 등)은 JSON 문자열로 넣는다. 보내기 계열은 간격을 두고, 429는
// MaxFloodWait 안이면 기다렸다 다시 보낸다.
func (b *Bot) Call(ctx context.Context, method string, params url.Values) (json.RawMessage, error) {
	return b.do(ctx, method, params, nil)
}

// CallFile은 Call과 같되 files를 multipart로 올린다.
func (b *Bot) CallFile(ctx context.Context, method string, params url.Values, files ...File) (json.RawMessage, error) {
	return b.do(ctx, method, params, files)
}

func (b *Bot) do(ctx context.Context, method string, params url.Values, files []File) (json.RawMessage, error) {
	if !validMethod(method) {
		return nil, fmt.Errorf("봇 API 메서드 이름 형식이 아닙니다: %q", method)
	}
	if isSend(method) {
		if err := b.pace.wait(ctx); err != nil {
			return nil, err
		}
	}
	for attempt := 0; ; attempt++ {
		res, err := b.once(ctx, method, params, files)
		var ae *APIError
		if err == nil || !errors.As(err, &ae) || ae.Code != 429 || ae.RetryAfter <= 0 {
			return res, err
		}
		if ae.RetryAfter > b.maxFloodWait || attempt >= maxFloodRetries {
			return nil, &FloodWaitError{Wait: ae.RetryAfter}
		}
		if err := b.sleep(ctx, ae.RetryAfter+time.Second); err != nil {
			return nil, err
		}
	}
}

func validMethod(m string) bool {
	if m == "" {
		return false
	}
	for _, r := range m {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9') {
			return false
		}
	}
	return true
}

func (b *Bot) once(ctx context.Context, method string, params url.Values, files []File) (json.RawMessage, error) {
	var body io.Reader
	var ctype string
	if len(files) == 0 {
		body = strings.NewReader(params.Encode())
		ctype = "application/x-www-form-urlencoded"
	} else {
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		for k, vs := range params {
			for _, v := range vs {
				if err := mw.WriteField(k, v); err != nil {
					return nil, err
				}
			}
		}
		for _, f := range files {
			if err := addFile(mw, f); err != nil {
				return nil, err
			}
		}
		if err := mw.Close(); err != nil {
			return nil, err
		}
		body, ctype = &buf, mw.FormDataContentType()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, b.baseURL+"/bot"+b.token+"/"+method, body)
	if err != nil {
		return nil, b.scrub(err)
	}
	req.Header.Set("Content-Type", ctype)
	resp, err := b.http.Do(req)
	if err != nil {
		return nil, b.scrub(err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
	if err != nil {
		return nil, b.scrub(err)
	}
	var env envelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, fmt.Errorf("봇 API 응답을 해석할 수 없습니다 (HTTP %d)", resp.StatusCode)
	}
	if !env.OK {
		ae := &APIError{Code: env.ErrorCode, Description: env.Description}
		if ae.Code == 0 {
			ae.Code = resp.StatusCode
		}
		if env.Parameters != nil {
			ae.RetryAfter = time.Duration(env.Parameters.RetryAfter) * time.Second
			ae.MigrateToChatID = env.Parameters.MigrateToChatID
		}
		return nil, ae
	}
	return env.Result, nil
}

func addFile(mw *multipart.Writer, f File) error {
	fh, err := os.Open(f.Path)
	if err != nil {
		return fmt.Errorf("파일을 열 수 없습니다: %w", err)
	}
	defer fh.Close()
	w, err := mw.CreateFormFile(f.Field, filepath.Base(f.Path))
	if err != nil {
		return err
	}
	_, err = io.Copy(w, fh)
	return err
}

// scrub는 URL에 든 토큰을 오류 문자열에서 가린다(net/http 오류는 요청 URL을 담는다).
func (b *Bot) scrub(err error) error {
	if b.token == "" {
		return err
	}
	var ue *url.Error
	if errors.As(err, &ue) {
		return fmt.Errorf("%s %s: %w", ue.Op, "<봇 API>", ue.Err)
	}
	return err
}

// Download는 getFile이 돌려준 file_path의 내용을 w에 쓴다.
func (b *Bot) Download(ctx context.Context, filePath string, w io.Writer) (int64, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, b.baseURL+"/file/bot"+b.token+"/"+strings.TrimLeft(filePath, "/"), nil)
	if err != nil {
		return 0, b.scrub(err)
	}
	resp, err := b.http.Do(req)
	if err != nil {
		return 0, b.scrub(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, &APIError{Code: resp.StatusCode, Description: "파일을 내려받을 수 없습니다"}
	}
	return io.Copy(w, resp.Body)
}
