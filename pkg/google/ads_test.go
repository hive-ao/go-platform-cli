package google

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestAdsHeadersAndReadOnly(t *testing.T) {
	var seen []http.Header
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, r.Header.Clone())
		io.WriteString(w, `{}`)
	}))
	defer srv.Close()
	c, err := NewClient(Options{Tokens: StaticSource("tok"), BaseURL: map[API]string{Ads: srv.URL}})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err := c.SearchAds(ctx, "2", "1", "SELECT customer.id FROM customer", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := c.ListAdsAccounts(ctx); err != nil {
		t.Fatal(err)
	}
	for _, h := range seen {
		if h.Get("developer-token") != "" {
			t.Fatal("개발자 토큰 헤더를 보냈다")
		}
	}
	if seen[0].Get("login-customer-id") != "1" || seen[1].Get("login-customer-id") != "" {
		t.Fatalf("login-customer-id: %q %q", seen[0].Get("login-customer-id"), seen[1].Get("login-customer-id"))
	}

	n := len(seen)
	for _, r := range []struct {
		method, path string
		query        url.Values
	}{
		{"POST", "customers/1/googleAds:mutate", nil},
		{"POST", "customers/1/campaigns:mutate", nil},
		{"post", "customers/1/campaigns:mutate?x=/googleAds:search", nil},
		{"POST", "customers/1/googleAds:search", url.Values{"$httpMethod": {"PATCH"}}},
		{"PUT", "customers/1", nil},
		{"PATCH", "customers/1", nil},
		{"DELETE", "customers/1", nil},
		{"GET", "customers/1", url.Values{"$httpMethod": {"POST"}}},
		{"GET", "customers/1?$httpMethod=POST", nil},
	} {
		if _, err := c.Raw(ctx, Ads, r.method, r.path, r.query, []byte(`{}`)); !errors.Is(err, ErrAdsReadOnly) {
			t.Fatalf("%s %s: %v", r.method, r.path, err)
		}
	}
	if len(seen) != n {
		t.Fatal("막힌 요청이 나갔다")
	}
}

func TestAdsScopeAndAmount(t *testing.T) {
	got, err := ScopesFor(map[Service]Level{SvcAds: LevelReadonly})
	if err != nil || len(got) != 1 || got[0] != gs+"adwords" {
		t.Fatalf("%v %v", got, err)
	}
	if _, err := ScopesFor(map[Service]Level{SvcAds: LevelWrite}); err == nil {
		t.Fatal("ads:write가 받아들여졌다")
	}
	if _, ok := DefaultProfile()[SvcAds]; ok {
		t.Fatal("기본 로그인에 ads가 들어 있다")
	}
	for micros, want := range map[int64]string{0: "0", 1: "0.000001", 1500000: "1.5", -2000000: "-2", 12345678901: "12345.678901"} {
		if v := AdsAmount(micros).String(); v != want {
			t.Fatalf("%d → %s, want %s", micros, v, want)
		}
	}
}
