// @author Seok Kyun. Choi.
// @since 2026-07-03
package dooray

import (
	"encoding/json"
	"fmt"
)

// APIError represents a Dooray API error response (HTTP status >= 400).
type APIError struct {
	Method        string
	URL           string
	StatusCode    int
	ResultCode    int
	ResultMessage string
	Body          []byte
}

// Error implements the error interface.
func (e *APIError) Error() string {
	if e.ResultMessage != "" {
		return fmt.Sprintf("%s %s: status %d: %s", e.Method, e.URL, e.StatusCode, e.ResultMessage)
	}
	return fmt.Sprintf("%s %s: status %d: %s", e.Method, e.URL, e.StatusCode, e.Body)
}

// newAPIError builds an APIError from an HTTP response, best-effort parsing
// Dooray's common { header: { resultCode, resultMessage } } response envelope.
func newAPIError(method, url string, statusCode int, body []byte) *APIError {
	e := &APIError{Method: method, URL: url, StatusCode: statusCode, Body: body}
	var resp struct {
		Header struct {
			ResultCode    int    `json:"resultCode"`
			ResultMessage string `json:"resultMessage"`
		} `json:"header"`
	}
	if err := json.Unmarshal(body, &resp); err == nil {
		e.ResultCode = resp.Header.ResultCode
		e.ResultMessage = resp.Header.ResultMessage
	}
	return e
}
