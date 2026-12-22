// @author Seok Kyun. Choi.
// @since 2026-12-22

package oauthlogin

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
)

// DeviceCode는 사람에게 보여 줄 주소·사용자 코드다.
type DeviceCode struct {
	VerificationURI string
	UserCode        string
}

// Device는 기기 코드 흐름(RFC 8628)이다. 코드를 받으면 show를 한 번 부르고,
// 승인·거절·만료가 될 때까지(또는 ctx가 끝날 때까지) 폴링한다.
func (c Client) Device(ctx context.Context, scopes []string, show func(DeviceCode)) (Token, error) {
	res, err := c.post(ctx, c.Endpoint.DeviceCodeURL, url.Values{
		"client_id": {c.ClientID},
		"scope":     {strings.Join(scopes, " ")},
	})
	if err != nil {
		return Token{}, deviceError(err)
	}
	if res.DeviceCode == "" || res.UserCode == "" || res.VerificationURI == "" {
		return Token{}, errors.New("기기 코드 응답에 필요한 칸이 없습니다")
	}
	show(DeviceCode{VerificationURI: res.VerificationURI, UserCode: res.UserCode})

	interval := seconds(res.Interval)
	if interval == 0 {
		interval = 5 * time.Second
	}
	if ttl := seconds(res.ExpiresIn); ttl > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, ttl)
		defer cancel()
	}
	sleep := c.Sleep
	if sleep == nil {
		sleep = sleepContext
	}
	for {
		if err := sleep(ctx, interval); err != nil {
			return Token{}, fmt.Errorf("승인을 기다리다 시간이 끝났습니다: %w", err)
		}
		t, err := c.token(ctx, url.Values{
			"grant_type":  {"urn:ietf:params:oauth:grant-type:device_code"},
			"device_code": {res.DeviceCode},
		})
		if err == nil {
			return t, nil
		}
		var oe *Error
		if errors.As(err, &oe) {
			switch oe.Code {
			case "authorization_pending":
				continue
			case "slow_down":
				interval += 5 * time.Second
				continue
			}
		}
		return Token{}, deviceError(err)
	}
}

// deviceError는 기기 코드 흐름의 거절 코드에 까닭을 붙인다.
func deviceError(err error) error {
	var oe *Error
	if !errors.As(err, &oe) {
		return err
	}
	switch oe.Code {
	case "expired_token":
		return fmt.Errorf("기기 코드가 만료됐습니다. 다시 로그인하세요: %w", err)
	case "access_denied":
		return fmt.Errorf("승인이 거절됐습니다: %w", err)
	case "device_flow_disabled":
		return fmt.Errorf("OAuth 앱 설정에서 기기 코드 흐름(Device Flow)이 꺼져 있습니다: %w", err)
	}
	return err
}

func sleepContext(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
