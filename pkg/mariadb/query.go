// @author Seok Kyun. Choi.
// @since 2026-10-22
package mariadb

import (
	"context"
)

// QueryResult is the outcome of Query: column names and row values. []byte
// values are converted to string and SQL NULL is nil.
type QueryResult struct {
	Columns []string
	Rows    [][]any
}

// ExecResult is the outcome of Exec.
type ExecResult struct {
	RowsAffected int64
	LastInsertID int64
}

// Query runs a row-returning statement after CheckStatement. A rejected
// statement returns a *BlockedError and nothing is sent to the server.
func (c *Client) Query(ctx context.Context, query string, args ...any) (*QueryResult, error) {
	if err := CheckStatementOpen(query, c.open...); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	rows, err := c.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, &APIError{Op: "query", Err: err}
	}
	defer rows.Close()

	cols, err := rows.Columns()
	if err != nil {
		return nil, &APIError{Op: "query", Err: err}
	}
	result := &QueryResult{Columns: cols, Rows: [][]any{}}
	for rows.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, &APIError{Op: "query", Err: err}
		}
		for i, v := range vals {
			if b, ok := v.([]byte); ok {
				vals[i] = string(b)
			}
		}
		result.Rows = append(result.Rows, vals)
	}
	if err := rows.Err(); err != nil {
		return nil, &APIError{Op: "query", Err: err}
	}
	return result, nil
}

// Exec runs a statement that returns no rows after CheckStatement. A rejected
// statement returns a *BlockedError and nothing is sent to the server.
func (c *Client) Exec(ctx context.Context, stmt string, args ...any) (*ExecResult, error) {
	if err := CheckStatementOpen(stmt, c.open...); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	res, err := c.db.ExecContext(ctx, stmt, args...)
	if err != nil {
		return nil, &APIError{Op: "exec", Err: err}
	}
	out := &ExecResult{}
	if out.RowsAffected, err = res.RowsAffected(); err != nil {
		return nil, &APIError{Op: "exec", Err: err}
	}
	if out.LastInsertID, err = res.LastInsertId(); err != nil {
		return nil, &APIError{Op: "exec", Err: err}
	}
	return out, nil
}
