// @author Seok Kyun. Choi.
// @since 2026-11-04
package sqlite

import (
	"context"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	// Pure Go SQLite driver, registered as "sqlite".
	_ "modernc.org/sqlite"
)

// DefaultTimeout bounds opening and every call when Config.Timeout is zero.
const DefaultTimeout = 30 * time.Second

// Config is how Open opens a database file.
type Config struct {
	// Path is the database file. Required; ":memory:" is not supported.
	Path string
	// ReadOnly opens the file with SQLite mode=ro: every write fails with
	// SQLITE_READONLY whatever the guard lets through.
	ReadOnly bool
	// Create creates a missing file as an empty database (also with ReadOnly).
	// Without it a missing file is a *NotFoundError and nothing is created;
	// the file is opened with mode=rw/ro, never rwc.
	Create bool
	// Open lists Openable keywords (DELETE, DROP, REPLACE, VACUUM) the guard
	// lets through on this client. Empty keeps them all closed.
	Open []string
	// Timeout bounds opening and every call made through Client, and is also
	// the busy timeout while another process holds a lock. DefaultTimeout
	// when zero.
	Timeout time.Duration
}

// Client runs guarded SQL against one SQLite file. Query and Exec both pass
// the statement through CheckStatementOpen(stmt, Config.Open...) first; there
// is no unguarded path.
type Client struct {
	db      *sql.DB
	open    []string
	timeout time.Duration
}

// Open checks that the file exists (unless Create), opens it and verifies
// that it is a readable SQLite database. Call Close when done.
func Open(ctx context.Context, cfg Config) (*Client, error) {
	if cfg.Path == "" {
		return nil, &APIError{Op: "open", Err: errors.New("Path는 필수입니다")}
	}
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	abs, err := filepath.Abs(cfg.Path)
	if err != nil {
		return nil, &APIError{Op: "open", Err: err}
	}
	mode := "rw"
	if cfg.ReadOnly {
		mode = "ro"
	}
	if _, err := os.Stat(abs); errors.Is(err, os.ErrNotExist) {
		if !cfg.Create {
			return nil, &NotFoundError{Path: cfg.Path}
		}
		// An empty file is an empty SQLite database. O_EXCL: never truncate a
		// file that appeared in the meantime.
		f, err := os.OpenFile(abs, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if err != nil {
			return nil, &APIError{Op: "create", Err: err}
		}
		_ = f.Close()
	}

	// A file: URI so that SQLite itself applies mode= (a plain name would be
	// opened read-write and created when missing). _defensive turns on
	// SQLITE_DBCONFIG_DEFENSIVE (no writable_schema, no direct shadow-table
	// writes).
	q := url.Values{}
	q.Set("mode", mode)
	q.Set("_defensive", "1")
	q.Add("_pragma", "busy_timeout("+strconv.FormatInt(timeout.Milliseconds(), 10)+")")
	dsn := (&url.URL{Scheme: "file", Path: abs, RawQuery: q.Encode()}).String()

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, &APIError{Op: "open", Err: err}
	}
	// One connection: SQLite serializes writers anyway, and a second pooled
	// connection would not share the first one's state.
	db.SetMaxOpenConns(1)

	c := &Client{db: db, open: cfg.Open, timeout: timeout}
	pctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	// sqlite_schema is read so that a file that is not a database fails here
	// ("file is not a database") rather than on the first statement.
	if _, err := db.ExecContext(pctx, "SELECT count(*) FROM sqlite_schema"); err != nil {
		_ = db.Close()
		return nil, &APIError{Op: "open", Err: err}
	}
	return c, nil
}

// Close releases the database.
func (c *Client) Close() error {
	return c.db.Close()
}

// QueryResult is the outcome of Query: column names and row values. A BLOB
// that is valid UTF-8 becomes a string, any other BLOB the SQL literal X'…'
// (upper-case hex); SQL NULL is nil.
type QueryResult struct {
	Columns []string
	Rows    [][]any
}

// ExecResult is the outcome of Exec.
type ExecResult struct {
	RowsAffected int64
	LastInsertID int64
}

// Query runs a row-returning statement after the guard. A rejected statement
// returns a *BlockedError and nothing is sent to SQLite.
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
			switch t := v.(type) {
			case []byte:
				if utf8.Valid(t) {
					vals[i] = string(t)
				} else {
					vals[i] = "X'" + strings.ToUpper(hex.EncodeToString(t)) + "'"
				}
			case time.Time:
				vals[i] = t.Format(time.RFC3339Nano)
			}
		}
		result.Rows = append(result.Rows, vals)
	}
	if err := rows.Err(); err != nil {
		return nil, &APIError{Op: "query", Err: err}
	}
	return result, nil
}

// Exec runs a statement that returns no rows after the guard. A rejected
// statement returns a *BlockedError and nothing is sent to SQLite.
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
		return nil, &APIError{Op: "exec", Err: fmt.Errorf("rows affected: %w", err)}
	}
	if out.LastInsertID, err = res.LastInsertId(); err != nil {
		return nil, &APIError{Op: "exec", Err: fmt.Errorf("last insert id: %w", err)}
	}
	return out, nil
}
