// @author Seok Kyun. Choi.
// @since 2026-12-10

// Package msgraph is a Microsoft Graph (v1.0) client for the resources the
// m365-cli covers: mail, calendar, To Do, OneDrive and OneNote, plus a raw
// call. Resources are returned as Object (decoded JSON) so every field Graph
// sends reaches the caller.
//
// There is deliberately no Delete* method: removing data is not something the
// client offers (the CLI repo rule, same as the SDK's).
package msgraph

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// DefaultEndpoint is the Graph v1.0 root.
const DefaultEndpoint = "https://graph.microsoft.com/v1.0"

// Object is one decoded Graph resource.
type Object = map[string]any

// TokenSource hands out a valid access token for each call.
type TokenSource interface {
	AccessToken(ctx context.Context) (string, error)
}

// StaticToken is a TokenSource for a fixed access token (tests, one-offs).
type StaticToken string

// AccessToken implements TokenSource.
func (s StaticToken) AccessToken(context.Context) (string, error) { return string(s), nil }

// Options configures NewClient.
type Options struct {
	// HTTPClient defaults to a client with a 60 s timeout.
	HTTPClient *http.Client
	// Endpoint defaults to DefaultEndpoint; tests point it at httptest.
	Endpoint string
	// Tokens supplies the bearer token. Required.
	Tokens TokenSource
	// RetryWait caps the wait on a 429/503 Retry-After; zero means 5 s. A
	// negative value turns retrying off.
	RetryWait time.Duration
}

// Client calls Microsoft Graph.
type Client struct {
	http  *http.Client
	base  string
	ts    TokenSource
	retry time.Duration
}

// NewClient builds a Client.
func NewClient(o Options) (*Client, error) {
	if o.Tokens == nil {
		return nil, errors.New("msgraph: Tokens가 필요합니다")
	}
	hc := o.HTTPClient
	if hc == nil {
		hc = &http.Client{Timeout: 60 * time.Second}
	}
	base := strings.TrimRight(o.Endpoint, "/")
	if base == "" {
		base = DefaultEndpoint
	}
	retry := o.RetryWait
	if retry == 0 {
		retry = 5 * time.Second
	}
	return &Client{http: hc, base: base, ts: o.Tokens, retry: retry}, nil
}

// Response is a raw Graph answer.
type Response struct {
	Status int
	Header http.Header
	Body   []byte
}

// Call describes one request to Do.
type Call struct {
	Method      string
	Path        string // relative to the endpoint, no leading "/"; segments already escaped
	Query       url.Values
	Body        []byte
	ContentType string // default application/json when Body is set
	Header      http.Header
}

// Do sends the call and returns the 2xx response; anything else is an
// *APIError. A 429 or 503 is retried twice, waiting Retry-After (capped).
func (c *Client) Do(ctx context.Context, call Call) (*Response, error) {
	full := c.base + "/" + strings.TrimLeft(call.Path, "/")
	if len(call.Query) > 0 {
		full += "?" + call.Query.Encode()
	}
	return c.send(ctx, call, full, true)
}

func (c *Client) send(ctx context.Context, call Call, full string, auth bool) (*Response, error) {
	method := call.Method
	if method == "" {
		method = http.MethodGet
	}
	for attempt := 0; ; attempt++ {
		var body io.Reader
		if call.Body != nil {
			body = bytes.NewReader(call.Body)
		}
		req, err := http.NewRequestWithContext(ctx, method, full, body)
		if err != nil {
			return nil, fmt.Errorf("요청을 만들 수 없습니다: %w", err)
		}
		for k, v := range call.Header {
			req.Header[k] = v
		}
		if call.Body != nil {
			ct := call.ContentType
			if ct == "" {
				ct = "application/json"
			}
			req.Header.Set("Content-Type", ct)
		}
		req.Header.Set("Accept", "application/json")
		if auth {
			tok, err := c.ts.AccessToken(ctx)
			if err != nil {
				return nil, err
			}
			req.Header.Set("Authorization", "Bearer "+tok)
		}
		resp, err := c.http.Do(req)
		if err != nil {
			return nil, err
		}
		data, rerr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if rerr != nil {
			return nil, rerr
		}
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			return &Response{Status: resp.StatusCode, Header: resp.Header, Body: data}, nil
		}
		if (resp.StatusCode == 429 || resp.StatusCode == 503) && attempt < 2 && c.retry > 0 {
			wait := time.Second
			if s, err := strconv.Atoi(resp.Header.Get("Retry-After")); err == nil && s >= 0 {
				wait = time.Duration(s) * time.Second
			}
			if wait > c.retry {
				wait = c.retry
			}
			select {
			case <-time.After(wait):
				continue
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}
		return nil, newAPIError(resp.StatusCode, data, resp.Header)
	}
}

// JSON runs a call and decodes the JSON body into an Object (nil for an
// empty body such as 202 or 204).
func (c *Client) JSON(ctx context.Context, call Call) (Object, error) {
	resp, err := c.Do(ctx, call)
	if err != nil {
		return nil, err
	}
	if len(bytes.TrimSpace(resp.Body)) == 0 {
		return nil, nil
	}
	var o Object
	if err := json.Unmarshal(resp.Body, &o); err != nil {
		return nil, fmt.Errorf("응답을 해석할 수 없습니다: %w", err)
	}
	return o, nil
}

func (c *Client) get(ctx context.Context, path string, q url.Values) (Object, error) {
	return c.JSON(ctx, Call{Path: path, Query: q})
}

func (c *Client) post(ctx context.Context, path string, body any) (Object, error) {
	return c.write(ctx, http.MethodPost, path, body)
}

func (c *Client) patch(ctx context.Context, path string, body any) (Object, error) {
	return c.write(ctx, http.MethodPatch, path, body)
}

func (c *Client) write(ctx context.Context, method, path string, body any) (Object, error) {
	var b []byte
	if body != nil {
		var err error
		if b, err = json.Marshal(body); err != nil {
			return nil, fmt.Errorf("본문을 직렬화할 수 없습니다: %w", err)
		}
	}
	return c.JSON(ctx, Call{Method: method, Path: path, Body: b})
}

// List follows @odata.nextLink and returns up to limit items of the
// collection at path (limit <= 0 means 25). $top is set to min(limit,100)
// unless q already has one. The next link must stay on the Graph host: it is
// followed with the bearer token.
func (c *Client) List(ctx context.Context, path string, q url.Values, limit int) ([]Object, error) {
	if limit <= 0 {
		limit = 25
	}
	if q == nil {
		q = url.Values{}
	}
	if q.Get("$top") == "" {
		top := limit
		if top > 100 {
			top = 100
		}
		q.Set("$top", strconv.Itoa(top))
	}
	var out []Object
	next := ""
	for {
		var resp *Response
		var err error
		if next == "" {
			resp, err = c.Do(ctx, Call{Path: path, Query: q})
		} else {
			if !strings.HasPrefix(next, c.base+"/") {
				return nil, fmt.Errorf("nextLink가 Graph 밖을 가리켜 따라가지 않습니다")
			}
			resp, err = c.send(ctx, Call{}, next, true)
		}
		if err != nil {
			return nil, err
		}
		var page struct {
			Value []Object `json:"value"`
			Next  string   `json:"@odata.nextLink"`
		}
		if err := json.Unmarshal(resp.Body, &page); err != nil {
			return nil, fmt.Errorf("응답을 해석할 수 없습니다: %w", err)
		}
		out = append(out, page.Value...)
		if len(out) >= limit {
			return out[:limit], nil
		}
		if page.Next == "" {
			return out, nil
		}
		next = page.Next
	}
}

// Raw sends an arbitrary call and returns the raw response (the CLI's `api`).
func (c *Client) Raw(ctx context.Context, method, path string, q url.Values, body []byte) (*Response, error) {
	return c.Do(ctx, Call{Method: method, Path: path, Query: q, Body: body})
}

// Me returns the signed-in user's profile.
func (c *Client) Me(ctx context.Context) (Object, error) {
	return c.get(ctx, "me", nil)
}

// Str reads a string field (empty when absent or not a string).
func Str(o Object, key string) string {
	s, _ := o[key].(string)
	return s
}

// Sub reads a nested object field.
func Sub(o Object, key string) Object {
	s, _ := o[key].(Object)
	return s
}

// esc escapes one path segment.
func esc(s string) string { return url.PathEscape(s) }

// odataStr quotes a value for an OData string literal.
func odataStr(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }

func htmlEscape(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;").Replace(s)
}

func mustJSON(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}
