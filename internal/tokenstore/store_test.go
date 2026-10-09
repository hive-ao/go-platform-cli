// @author Seok Kyun. Choi.
// @since 2026-10-09
package tokenstore

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/oauth2"

	"github.com/hive-ao/go-integrations-sdk/pkg/youtube"
)

func TestFileRoundTripPermissionAndRemove(t *testing.T) {
	f := File{Path: filepath.Join(t.TempDir(), "nested", "token.json")}
	ctx := context.Background()

	if _, err := f.Load(ctx); !errors.Is(err, youtube.ErrNoToken) {
		t.Fatalf("missing file: want ErrNoToken, got %v", err)
	}

	want := &oauth2.Token{AccessToken: "a", RefreshToken: "r", TokenType: "Bearer", Expiry: time.Now().Add(time.Hour).Truncate(time.Second)}
	if err := f.Save(ctx, want); err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(f.Path)
	if err != nil || st.Mode().Perm() != 0o600 {
		t.Fatalf("token file perm = %v err=%v", st.Mode().Perm(), err)
	}
	got, err := f.Load(ctx)
	if err != nil || got.RefreshToken != "r" || !got.Expiry.Equal(want.Expiry) {
		t.Fatalf("round trip: %+v %v", got, err)
	}
	entries, _ := os.ReadDir(filepath.Dir(f.Path))
	if len(entries) != 1 {
		t.Fatalf("temp files left behind: %v", entries)
	}

	if ok, err := f.Remove(); !ok || err != nil {
		t.Fatalf("remove: %v %v", ok, err)
	}
	if ok, err := f.Remove(); ok || err != nil {
		t.Fatalf("second remove: %v %v", ok, err)
	}
}

func TestLoadRejectsEmptyAndBrokenFile(t *testing.T) {
	dir := t.TempDir()
	empty := File{Path: filepath.Join(dir, "e.json")}
	_ = os.WriteFile(empty.Path, []byte("{}"), 0o600)
	if _, err := empty.Load(context.Background()); !errors.Is(err, youtube.ErrNoToken) {
		t.Fatalf("empty token: %v", err)
	}
	broken := File{Path: filepath.Join(dir, "b.json")}
	_ = os.WriteFile(broken.Path, []byte("{nope"), 0o600)
	if _, err := broken.Load(context.Background()); err == nil || errors.Is(err, youtube.ErrNoToken) {
		t.Fatalf("broken token should be a plain error, got %v", err)
	}
}
