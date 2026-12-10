// @author Seok Kyun. Choi.
// @since 2026-12-10
package msgraph

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// Kind classifies an API failure for the CLI's error codes.
type Kind int

// Kinds of failure.
const (
	KindOther Kind = iota
	KindAuth
	KindForbidden
	KindNotFound
	KindInvalidArgument
	KindThrottled
)

// APIError is a non-2xx Graph answer.
type APIError struct {
	Status     int
	Code       string // Graph error.code, e.g. "ErrorItemNotFound"
	Message    string
	RetryAfter string
}

func newAPIError(status int, body []byte, h http.Header) *APIError {
	e := &APIError{Status: status, RetryAfter: h.Get("Retry-After")}
	var env struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if json.Unmarshal(body, &env) == nil {
		e.Code, e.Message = env.Error.Code, env.Error.Message
	}
	if e.Message == "" {
		e.Message = http.StatusText(status)
	}
	return e
}

// Error implements error.
func (e *APIError) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("Graph API 오류 %d %s: %s", e.Status, e.Code, e.Message)
	}
	return fmt.Sprintf("Graph API 오류 %d: %s", e.Status, e.Message)
}

// KindOf classifies err.
func KindOf(err error) Kind {
	var ce *ConsentError
	if errors.As(err, &ce) {
		return KindAuth
	}
	var ae *APIError
	if !errors.As(err, &ae) {
		return KindOther
	}
	switch {
	case ae.Status == 401:
		return KindAuth
	case ae.Status == 403:
		return KindForbidden
	case ae.Status == 404:
		return KindNotFound
	case ae.Status == 429:
		return KindThrottled
	case ae.Status == 400:
		return KindInvalidArgument
	}
	return KindOther
}

// ConsentError is an Azure AD answer that needs consent — usually a work or
// school account whose tenant requires an administrator to approve the app.
// It replaces the raw AADSTS text with what to do about it.
type ConsentError struct {
	Tenant   string
	ClientID string
	Detail   string
}

// Error implements error.
func (e *ConsentError) Error() string {
	t := e.Tenant
	if t == "" {
		t = "organizations"
	}
	return fmt.Sprintf("이 앱은 조직 관리자의 동의가 필요합니다 — 테넌트 관리자에게 앱(클라이언트 ID %s) 동의를 요청하세요. "+
		"관리자 동의 주소: https://login.microsoftonline.com/%s/adminconsent?client_id=%s (원본: %s)",
		e.ClientID, t, e.ClientID, e.Detail)
}

// isConsent reports whether an Azure AD error code/description needs consent.
func isConsent(code, desc string) bool {
	d := strings.ToUpper(desc)
	for _, m := range []string{"AADSTS65001", "AADSTS90094", "AADSTS90095", "AADSTS650057"} {
		if strings.Contains(d, m) {
			return true
		}
	}
	return code == "consent_required"
}
