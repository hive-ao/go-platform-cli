// @author Seok Kyun. Choi.
// @since 2026-12-10
package telegram

import (
	"context"
	"sync"
	"time"
)

// DefaultSendInterval은 보내기 계열 호출 사이의 기본 최소 간격이다. 텔레그램은 같은 채팅에
// 초당 1건 안팎을 권한다.
const DefaultSendInterval = time.Second

// DefaultMaxFloodWait는 서버가 기다리라고 할 때 기다려 줄 최대 시간이다. 넘으면 기다리지 않고 오류로 돌려준다.
const DefaultMaxFloodWait = 30 * time.Second

// maxFloodRetries는 한 호출에서 flood wait로 다시 보내는 최대 횟수다.
const maxFloodRetries = 3

// sleeper는 테스트에서 시간을 건너뛰려고 바꿀 수 있는 대기 함수다.
type sleeper func(ctx context.Context, d time.Duration) error

func realSleep(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// pacer는 보내기 호출 사이에 최소 간격을 둔다.
type pacer struct {
	mu       sync.Mutex
	interval time.Duration
	last     time.Time
	sleep    sleeper
	now      func() time.Time
}

func newPacer(interval time.Duration) *pacer {
	return &pacer{interval: interval, sleep: realSleep, now: time.Now}
}

// wait는 직전 보내기로부터 interval이 지날 때까지 기다린다.
func (p *pacer) wait(ctx context.Context) error {
	if p.interval <= 0 {
		return nil
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.last.IsZero() {
		if d := p.interval - p.now().Sub(p.last); d > 0 {
			if err := p.sleep(ctx, d); err != nil {
				return err
			}
		}
	}
	p.last = p.now()
	return nil
}
