package mariadb

import (
	"context"
	"errors"
	"testing"
)

// The client's own guard must let through exactly the keywords Config.Open
// opens — otherwise a DELETE the CLI's allow list opened is refused again
// right before it would be sent (2026-11-04 regression).
func TestClientGuardFollowsOpen(t *testing.T) {
	ctx := context.Background()
	newClient := func(open ...string) *Client {
		c, err := NewClient(Config{Host: "127.0.0.1", Port: 1, User: "u", TimeoutSeconds: 1, Open: open})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = c.Close() })
		return c
	}
	var blocked *BlockedError

	if _, err := newClient().Exec(ctx, "DELETE FROM t WHERE id = 1"); !errors.As(err, &blocked) {
		t.Errorf("closed: want BlockedError before connecting, got %v", err)
	}
	// Opened: the guard passes, so the error is the connection failure, not BlockedError.
	if _, err := newClient("DELETE").Exec(ctx, "DELETE FROM t WHERE id = 1"); err == nil || errors.As(err, &blocked) {
		t.Errorf("opened DELETE: want a connection error (guard passed), got %v", err)
	}
	if _, err := newClient("DELETE").Exec(ctx, "DROP TABLE t"); !errors.As(err, &blocked) {
		t.Errorf("DROP not opened: want BlockedError, got %v", err)
	}
	if _, err := newClient("DELETE").Query(ctx, "SELECT 1; DELETE FROM t"); !errors.As(err, &blocked) {
		t.Errorf("multiple statements stay blocked: got %v", err)
	}
}
