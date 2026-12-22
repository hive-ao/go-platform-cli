package tokenstore

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/hive-ao/go-platform-cli/pkg/google"
)

func TestSaveLoadRemove(t *testing.T) {
	f := File{Path: filepath.Join(t.TempDir(), "sub", "token.json")}
	if _, err := f.Load(); !errors.Is(err, google.ErrNoToken) {
		t.Fatalf("없으면 ErrNoToken: %v", err)
	}
	if err := f.Save(&Stored{Token: google.Token{AccessToken: "a", RefreshToken: "r"}, BuiltinClient: true}); err != nil {
		t.Fatal(err)
	}
	info, _ := os.Stat(f.Path)
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("권한: %v", info.Mode())
	}
	if dir, _ := os.Stat(filepath.Dir(f.Path)); dir.Mode().Perm() != 0o700 {
		t.Fatalf("디렉터리 권한: %v", dir.Mode())
	}
	tok, err := f.Load()
	if err != nil || tok.RefreshToken != "r" || !tok.BuiltinClient {
		t.Fatalf("load: %v %+v", err, tok)
	}
	if ok, err := f.Remove(); !ok || err != nil {
		t.Fatalf("remove: %v %v", ok, err)
	}
	if ok, _ := f.Remove(); ok {
		t.Fatal("두 번째는 없었다고 알려야 한다")
	}
	os.WriteFile(f.Path, []byte("{broken"), 0o600)
	if _, err := f.Load(); err == nil || errors.Is(err, google.ErrNoToken) {
		t.Fatalf("깨진 파일은 별도 오류: %v", err)
	}
}
