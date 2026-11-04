// @author Seok Kyun. Choi.
// @since 2026-11-04
package sqlite

import "fmt"

// APIError represents a failure from SQLite (opening, preparing or running a
// statement).
type APIError struct {
	Op  string
	Err error
}

// Error implements the error interface.
func (e *APIError) Error() string {
	return fmt.Sprintf("sqlite %s: %v", e.Op, e.Err)
}

// Unwrap allows errors.Is/errors.As to reach the underlying cause.
func (e *APIError) Unwrap() error {
	return e.Err
}

// BlockedError is returned when the guard refuses a statement. Keyword is the
// offending token (upper-cased) when the refusal is keyword-based and empty
// otherwise; Reason is a human-readable explanation.
type BlockedError struct {
	Keyword string
	Reason  string
}

// Error implements the error interface.
func (e *BlockedError) Error() string {
	return "sqlite: 차단된 문장: " + e.Reason
}

// NotFoundError is returned by Open when the database file does not exist and
// Config.Create is not set. Nothing is created.
type NotFoundError struct {
	Path string
}

// Error implements the error interface.
func (e *NotFoundError) Error() string {
	return fmt.Sprintf("sqlite: DB 파일이 없습니다(만들지 않았습니다): %s", e.Path)
}
