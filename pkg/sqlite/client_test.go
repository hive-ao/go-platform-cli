// @author Seok Kyun. Choi.
// @since 2026-11-04
package sqlite

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOpenMissingFileIsNotCreated(t *testing.T) {
	p := filepath.Join(t.TempDir(), "none.db")
	for _, cfg := range []Config{{Path: p}, {Path: p, ReadOnly: true}} {
		_, err := Open(context.Background(), cfg)
		var nf *NotFoundError
		if !errors.As(err, &nf) {
			t.Fatalf("Open(%+v) = %v, want *NotFoundError", cfg, err)
		}
		if _, err := os.Stat(p); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("Open(%+v) created the file", cfg)
		}
	}
}

func TestCreateWriteReadOnly(t *testing.T) {
	ctx := context.Background()
	p := filepath.Join(t.TempDir(), "a b?.db")
	c, err := Open(ctx, Config{Path: p, Create: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Exec(ctx, "CREATE TABLE t (id INTEGER PRIMARY KEY, name TEXT, b BLOB)"); err != nil {
		t.Fatal(err)
	}
	r, err := c.Exec(ctx, "INSERT INTO t (name, b) VALUES ('a', X'FF00'), ('b', CAST('x' AS BLOB))")
	if err != nil || r.RowsAffected != 2 {
		t.Fatalf("insert: %+v %v", r, err)
	}
	if _, err := c.Exec(ctx, "DELETE FROM t"); err == nil {
		t.Fatal("DELETE passed a client without Open")
	}
	_ = c.Close()
	if _, err := os.Stat(p); err != nil {
		t.Fatalf("file with special characters not created at %s: %v", p, err)
	}

	ro, err := Open(ctx, Config{Path: p, ReadOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	defer ro.Close()
	q, err := ro.Query(ctx, "SELECT id, name, b, NULL AS n FROM t ORDER BY id")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(q.Columns, ",") != "id,name,b,n" || len(q.Rows) != 2 {
		t.Fatalf("query = %+v", q)
	}
	if q.Rows[0][2] != "X'FF00'" || q.Rows[1][2] != "x" || q.Rows[0][3] != nil {
		t.Errorf("rows = %#v", q.Rows)
	}
	// mode=ro: the engine refuses writes even if the guard lets them through.
	if _, err := ro.Exec(ctx, "INSERT INTO t (name) VALUES ('c')"); err == nil || !strings.Contains(strings.ToLower(err.Error()), "readonly") {
		t.Errorf("write on read-only connection: %v", err)
	}
}

func TestOpenedDelete(t *testing.T) {
	ctx := context.Background()
	p := filepath.Join(t.TempDir(), "d.db")
	c, err := Open(ctx, Config{Path: p, Create: true, Open: []string{"DELETE"}})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if _, err := c.Exec(ctx, "CREATE TABLE t (a)"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Exec(ctx, "INSERT INTO t VALUES (1), (2)"); err != nil {
		t.Fatal(err)
	}
	r, err := c.Exec(ctx, "DELETE FROM t WHERE a = 1")
	if err != nil || r.RowsAffected != 1 {
		t.Fatalf("delete: %+v %v", r, err)
	}
	if _, err := c.Exec(ctx, "DROP TABLE t"); err == nil {
		t.Error("DROP passed with only DELETE open")
	}
}

func TestOpenNotADatabase(t *testing.T) {
	p := filepath.Join(t.TempDir(), "x.db")
	if err := os.WriteFile(p, []byte(strings.Repeat("not a database ", 100)), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := Open(context.Background(), Config{Path: p, ReadOnly: true})
	var api *APIError
	if !errors.As(err, &api) {
		t.Fatalf("Open = %v, want *APIError", err)
	}
}

func TestCreateReadOnly(t *testing.T) {
	ctx := context.Background()
	p := filepath.Join(t.TempDir(), "new.db")
	c, err := Open(ctx, Config{Path: p, ReadOnly: true, Create: true})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	q, err := c.Query(ctx, "SELECT 1 AS one")
	if err != nil || len(q.Rows) != 1 {
		t.Fatalf("query: %+v %v", q, err)
	}
	if _, err := os.Stat(p); err != nil {
		t.Errorf("file not created: %v", err)
	}
}
