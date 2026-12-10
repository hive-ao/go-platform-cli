// @author Seok Kyun. Choi.
// @since 2026-12-10
package telegram

import (
	"errors"
	"fmt"
	"time"
)

// ErrNotLoggedIn은 세션이 없거나 로그인되지 않은 계정 세션일 때의 오류다.
var ErrNotLoggedIn = errors.New("로그인된 세션이 없습니다 — 'telegram-cli auth login'을 터미널에서 한 번 실행하세요")

// APIError는 봇 API가 ok=false로 돌려준 오류다.
type APIError struct {
	Code        int    // HTTP 상태에 대응하는 error_code
	Description string // 서버가 준 설명
	// RetryAfter는 429에서 서버가 기다리라고 한 시간이다(없으면 0).
	RetryAfter time.Duration
	// MigrateToChatID는 그룹이 슈퍼그룹으로 바뀐 경우의 새 채팅 id다(없으면 0).
	MigrateToChatID int64
}

func (e *APIError) Error() string {
	return fmt.Sprintf("텔레그램 봇 API 오류 %d: %s", e.Code, e.Description)
}

// FloodWaitError는 서버가 기다리라고 한 시간이 MaxFloodWait보다 길어 기다리지 않고 돌려준 오류다.
type FloodWaitError struct {
	Wait time.Duration
}

func (e *FloodWaitError) Error() string {
	return fmt.Sprintf("텔레그램이 %s 뒤에 다시 시도하라고 합니다 (flood wait) — 호출 빈도를 낮추세요", e.Wait)
}

// IsFloodWait는 err가 속도 제한 오류인지 알려 준다.
func IsFloodWait(err error) bool {
	var f *FloodWaitError
	if errors.As(err, &f) {
		return true
	}
	var a *APIError
	return errors.As(err, &a) && a.Code == 429
}
