// @author Seok Kyun. Choi.
// @since 2026-10-22
package mariadb

import "fmt"

// APIError represents a failure from a MariaDB operation.
type APIError struct {
	Op  string
	Err error
}

// Error implements the error interface.
func (e *APIError) Error() string {
	return fmt.Sprintf("mariadb %s: %v", e.Op, e.Err)
}

// Unwrap allows errors.Is/errors.As to reach the underlying cause.
func (e *APIError) Unwrap() error {
	return e.Err
}

// BlockedError is returned when CheckStatement refuses a statement. Keyword
// is the offending token (upper-cased) when the refusal is keyword-based and
// empty otherwise; Reason is a human-readable explanation.
type BlockedError struct {
	Keyword string
	Reason  string
}

// Error implements the error interface.
func (e *BlockedError) Error() string {
	return "mariadb: 차단된 문장: " + e.Reason
}
