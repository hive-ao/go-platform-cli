// @author Seok Kyun. Choi.
// @since 2026-12-10
package brave

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func fake(t *testing.T, h http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	c, err := New(Options{Token: "tok-secret", BaseURL: srv.URL})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestNewRequiresToken(t *testing.T) {
	if _, err := New(Options{Token: "  "}); !errors.Is(err, ErrTokenRequired) {
		t.Fatalf("err = %v", err)
	}
}

func TestWebSearchParamsAndDecode(t *testing.T) {
	tr := true
	c := fake(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/web/search" {
			t.Errorf("path = %s", r.URL.Path)
		}
		if r.Header.Get("X-Subscription-Token") != "tok-secret" {
			t.Errorf("token header = %q", r.Header.Get("X-Subscription-Token"))
		}
		q := r.URL.Query()
		if q.Get("q") != "go 언어" || q.Get("count") != "5" || q.Get("country") != "KR" || q.Get("summary") != "1" || q.Get("freshness") != "pw" {
			t.Errorf("query = %v", q)
		}
		if q.Has("offset") || q.Has("spellcheck") {
			t.Errorf("empty values were sent: %v", q)
		}
		w.Header().Set("X-RateLimit-Remaining", "1, 999")
		_, _ = w.Write([]byte(`{"query":{"original":"go 언어"},"web":{"results":[{"title":"Go","url":"https://go.dev","description":"d"}]},"summarizer":{"key":"K1"}}`))
	})
	r, err := c.WebSearch(context.Background(), "go 언어", SearchOptions{Count: 5, Country: "KR", Summary: &tr, Freshness: "pw"})
	if err != nil {
		t.Fatal(err)
	}
	if r.Web == nil || len(r.Web.Results) != 1 || r.Web.Results[0].URL != "https://go.dev" || r.Summarizer.Key != "K1" {
		t.Errorf("resp = %+v", r)
	}
	if r.RateLimit.Remaining != "1, 999" {
		t.Errorf("rate limit = %+v", r.RateLimit)
	}
}

func TestOtherEndpoints(t *testing.T) {
	cases := []struct {
		path, body string
		call       func(c *Client) (int, error)
	}{
		{"/news/search", `{"query":{"original":"x"},"results":[{"title":"n","url":"u","source":"s"}]}`, func(c *Client) (int, error) {
			r, err := c.NewsSearch(context.Background(), "x", SearchOptions{})
			if err != nil {
				return 0, err
			}
			return len(r.Results), nil
		}},
		{"/images/search", `{"query":{"original":"x"},"results":[{"title":"i","url":"u","properties":{"url":"p","width":3}}]}`, func(c *Client) (int, error) {
			r, err := c.ImageSearch(context.Background(), "x", SearchOptions{})
			if err != nil {
				return 0, err
			}
			return len(r.Results), nil
		}},
		{"/videos/search", `{"query":{"original":"x"},"results":[{"title":"v","url":"u","duration":"1:00"}]}`, func(c *Client) (int, error) {
			r, err := c.VideoSearch(context.Background(), "x", SearchOptions{})
			if err != nil {
				return 0, err
			}
			return len(r.Results), nil
		}},
		{"/suggest/search", `{"query":{"original":"x"},"results":[{"query":"xy"},{"query":"xz"}]}`, func(c *Client) (int, error) {
			r, err := c.Suggest(context.Background(), "x", SuggestOptions{Count: 2, Rich: true})
			if err != nil {
				return 0, err
			}
			return len(r.Results), nil
		}},
		{"/spellcheck/search", `{"query":{"original":"x"},"results":[{"query":"fixed"}]}`, func(c *Client) (int, error) {
			r, err := c.Spellcheck(context.Background(), "x", "", "")
			if err != nil {
				return 0, err
			}
			return len(r.Results), nil
		}},
		{"/summarizer/search", `{"type":"summarizer","status":"complete","title":"T","summary":[{"type":"token","data":"hi"}]}`, func(c *Client) (int, error) {
			r, err := c.Summarizer(context.Background(), "K1", true)
			if err != nil {
				return 0, err
			}
			if r.Title != "T" {
				t.Errorf("title = %q", r.Title)
			}
			return 1, nil
		}},
	}
	for _, tc := range cases {
		t.Run(tc.path, func(t *testing.T) {
			c := fake(t, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != tc.path {
					t.Errorf("path = %s, want %s", r.URL.Path, tc.path)
				}
				_, _ = w.Write([]byte(tc.body))
			})
			n, err := tc.call(c)
			if err != nil || n == 0 {
				t.Fatalf("n=%d err=%v", n, err)
			}
		})
	}
}

func TestSummarizerNeedsKey(t *testing.T) {
	c, _ := New(Options{Token: "t"})
	if _, err := c.Summarizer(context.Background(), " ", false); err == nil {
		t.Fatal("want error")
	}
}

func TestLocalIDs(t *testing.T) {
	c := fake(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query()["ids"]; len(got) != 2 {
			t.Errorf("ids = %v", got)
		}
		_, _ = w.Write([]byte(`{"results":[]}`))
	})
	if _, _, err := c.LocalPOIs(context.Background(), []string{"a", "b"}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := c.LocalDescriptions(context.Background(), nil); err == nil {
		t.Fatal("empty ids must fail")
	}
}

func TestRateLimited429(t *testing.T) {
	c := fake(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-RateLimit-Reset", "1, 86400")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"type":"ErrorResponse","error":{"status":429,"code":"RATE_LIMITED","detail":"Request rate limit exceeded for plan."}}`))
	})
	_, err := c.WebSearch(context.Background(), "x", SearchOptions{})
	var ae *APIError
	if !errors.As(err, &ae) || ae.StatusCode != 429 || ae.Code != "RATE_LIMITED" {
		t.Fatalf("err = %v", err)
	}
	if !strings.Contains(err.Error(), "호출 한도") || !strings.Contains(err.Error(), "1, 86400") {
		t.Errorf("message = %q", err.Error())
	}
	if strings.Contains(err.Error(), "tok-secret") {
		t.Error("token leaked")
	}
}

func TestRawNeverDeletes(t *testing.T) {
	var got string
	c := fake(t, func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got = r.Method + " " + string(b) + " " + r.Header.Get("Content-Type")
		_, _ = w.Write([]byte(`{}`))
	})
	if _, err := c.Raw(context.Background(), http.MethodDelete, "web/search", nil, nil); err == nil {
		t.Fatal("DELETE must be refused")
	}
	if got != "" {
		t.Fatalf("DELETE reached the server: %q", got)
	}
	if resp, err := c.Raw(context.Background(), "", "/web/search", nil, nil); err != nil || resp.Status != 200 {
		t.Fatalf("GET: %v", err)
	}
	if _, err := c.Raw(context.Background(), "post", "web/search", nil, []byte(`{"q":"x"}`)); err != nil {
		t.Fatal(err)
	}
	if got != `POST {"q":"x"} application/json` {
		t.Errorf("got = %q", got)
	}
}

func TestTransportErrorDoesNotLeakToken(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL
	srv.Close() // 닫힌 포트로 연결 거부를 만든다
	c, _ := New(Options{Token: "tok-secret", BaseURL: url, Timeout: 2 * time.Second})
	_, err := c.WebSearch(context.Background(), "x", SearchOptions{})
	if err == nil || strings.Contains(err.Error(), "tok-secret") {
		t.Fatalf("err = %v", err)
	}
}
