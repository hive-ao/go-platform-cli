// @author Seok Kyun. Choi.
// @since 2026-06-24
package dooray

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Client is the Dooray API HTTP client.
type Client struct {
	host       string
	token      string
	httpClient *http.Client
}

// New creates a Dooray client for the given host and API token.
func New(host, token string) *Client {
	return &Client{
		host:  host,
		token: token,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// projectBase returns the base URL for project-scoped API calls.
func (c *Client) projectBase(projectID string) string {
	return c.host + "/project/v1/projects/" + projectID
}

func (c *Client) get(u string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "dooray-api "+c.token)
	return c.do(req)
}

func (c *Client) postJSON(u string, payload any) ([]byte, error) {
	return c.sendJSON(http.MethodPost, u, payload)
}

// post issues a POST request with no request body, for endpoints Dooray
// documents as taking none (e.g. set-done).
func (c *Client) post(u string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodPost, u, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "dooray-api "+c.token)
	return c.do(req)
}

// delete issues a DELETE request with no request body.
func (c *Client) delete(u string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodDelete, u, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "dooray-api "+c.token)
	return c.do(req)
}

func (c *Client) sendJSON(method, u string, payload any) ([]byte, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal payload: %w", err)
	}
	req, err := http.NewRequest(method, u, bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "dooray-api "+c.token)
	req.Header.Set("Content-Type", "application/json")
	return c.do(req)
}

func (c *Client) do(req *http.Request) ([]byte, error) {
	return doHTTP(c.httpClient, req)
}

// doHTTP executes req and returns its body, translating a >=400 response
// into an *APIError. It is a free function (not a Client method) so
// AdminClient — which talks to a different host/token but expects the
// same response handling — can share it without depending on Client.
func doHTTP(httpClient *http.Client, req *http.Request) ([]byte, error) {
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%s %s: %w", req.Method, req.URL, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read body: %w", err)
	}
	if resp.StatusCode >= 400 {
		return nil, newAPIError(req.Method, req.URL.String(), resp.StatusCode, body)
	}
	return body, nil
}
