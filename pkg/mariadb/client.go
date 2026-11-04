// @author Seok Kyun. Choi.
// @since 2026-10-22
package mariadb

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"strconv"
	"time"

	"github.com/go-sql-driver/mysql"
)

// Config is a MariaDB connection configuration. There is no field for a
// tunnel/proxy — this package always dials Host:Port directly; how that
// address becomes reachable (e.g. an SSH tunnel already running locally) is
// the caller's concern.
type Config struct {
	Host     string
	Port     int // defaults to 3306 when zero
	User     string
	Password string
	Database string
	// TimeoutSeconds bounds connecting and every call made through Client.
	// Defaults to 30 when zero.
	TimeoutSeconds int
	// Open lists Openable keywords (DELETE/DROP/TRUNCATE) this client may
	// send — the caller decides (mariadb-cli: from its allow list). Query and
	// Exec check every statement with CheckStatementOpen(stmt, Open...).
	Open []string
}

// Client runs guarded SQL against a MariaDB server. Query and Exec both pass
// the statement through CheckStatementOpen(stmt, Config.Open...) first; there is
// no unguarded path.
type Client struct {
	db      *sql.DB
	timeout time.Duration
	open    []string
}

// NewClient validates cfg and prepares a connection pool. The server is not
// contacted until the first call (see Ping). Call Close when done.
func NewClient(cfg Config) (*Client, error) {
	if cfg.Host == "" {
		return nil, &APIError{Op: "new client", Err: fmt.Errorf("Host는 필수입니다")}
	}
	if cfg.User == "" {
		return nil, &APIError{Op: "new client", Err: fmt.Errorf("User는 필수입니다")}
	}
	port := cfg.Port
	if port == 0 {
		port = 3306
	}
	timeout := time.Duration(cfg.TimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 30 * time.Second
	}

	mc := mysql.NewConfig()
	mc.User = cfg.User
	mc.Passwd = cfg.Password
	mc.Net = "tcp"
	mc.Addr = net.JoinHostPort(cfg.Host, strconv.Itoa(port))
	mc.DBName = cfg.Database
	mc.Timeout = timeout
	mc.MultiStatements = false

	connector, err := mysql.NewConnector(mc)
	if err != nil {
		return nil, &APIError{Op: "new client", Err: err}
	}
	return &Client{db: sql.OpenDB(connector), timeout: timeout, open: cfg.Open}, nil
}

// Close releases the connection pool.
func (c *Client) Close() error {
	return c.db.Close()
}

// Ping verifies the server is reachable with the configured credentials.
func (c *Client) Ping(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	if err := c.db.PingContext(ctx); err != nil {
		return &APIError{Op: "ping", Err: err}
	}
	return nil
}
