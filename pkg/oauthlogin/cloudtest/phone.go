// @author Seok Kyun. Choi.
// @since 2026-12-31

package cloudtest

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/url"
	"sync"
	"testing"
)

// Phone은 --return-to 로그인의 stderr를 받는 Writer다. web_login 줄이 오면 다른 기기의
// 브라우저처럼 login_url에서 동의하고, 돌아올 주소의 login_id와 ticket·error를 그 줄의
// callback에 넘긴다(실제로는 데몬이 한다). 먼저 다른 login_id를 한 번 보낸다.
type Phone struct {
	t    testing.TB
	mu   sync.Mutex
	buf  bytes.Buffer
	seen int
	got  PhoneResult
}

// PhoneResult는 Phone이 겪은 것이다.
type PhoneResult struct {
	// Line은 마지막 web_login 줄의 내용이다.
	Line map[string]string
	// Landed는 동의 뒤 브라우저가 가려던 주소다.
	Landed *url.URL
	// WrongStatus는 다른 login_id의 콜백이 받은 상태 코드다.
	WrongStatus int
}

// NewPhone returns a Phone reporting its failures to t.
func NewPhone(t testing.TB) *Phone { return &Phone{t: t} }

// Write implements io.Writer.
func (p *Phone) Write(b []byte) (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.buf.Write(b)
	for {
		rest := p.buf.Bytes()[p.seen:]
		end := bytes.IndexByte(rest, '\n')
		if end < 0 {
			return len(b), nil
		}
		p.seen += end + 1
		var line struct {
			WebLogin map[string]string `json:"web_login"`
		}
		if json.Unmarshal(rest[:end], &line) != nil || line.WebLogin == nil {
			continue
		}
		p.got.Line = line.WebLogin
		if line.WebLogin["login_url"] != "" {
			go p.consent(line.WebLogin)
		}
	}
}

// String is everything written so far.
func (p *Phone) String() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.buf.String()
}

// Result is what has happened so far.
func (p *Phone) Result() PhoneResult {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.got
}

func (p *Phone) consent(line map[string]string) {
	browser := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := browser.Get(line["login_url"])
	if err != nil {
		p.t.Error(err)
		return
	}
	res.Body.Close()
	landed, err := res.Location()
	if err != nil {
		p.t.Error(err)
		return
	}
	back := url.Values{}
	for _, k := range []string{"login_id", "ticket", "error"} {
		if v := landed.Query().Get(k); v != "" {
			back.Set(k, v)
		}
	}
	wrong := url.Values{"login_id": {"other"}, "ticket": {"x"}}
	status := p.get(line["callback"] + "?" + wrong.Encode())
	p.mu.Lock()
	p.got.Landed, p.got.WrongStatus = landed, status
	p.mu.Unlock()
	p.get(line["callback"] + "?" + back.Encode())
}

func (p *Phone) get(u string) int {
	res, err := http.Get(u)
	if err != nil {
		p.t.Error(err)
		return 0
	}
	res.Body.Close()
	return res.StatusCode
}
