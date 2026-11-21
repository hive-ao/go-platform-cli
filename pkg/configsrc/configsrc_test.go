package configsrc

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const env = "TEST_CLI_CONFIG_DATA"

func TestReadEnvWins(t *testing.T) {
	p := filepath.Join(t.TempDir(), "c.yaml")
	_ = os.WriteFile(p, []byte("file"), 0o600)
	t.Setenv(env, "from-env")
	b, fromEnv, err := Read(env, p)
	if err != nil || !fromEnv || string(b) != "from-env" {
		t.Fatalf("got %q %v %v", b, fromEnv, err)
	}
}

func TestReadFileAndMissingAndEmptyEnv(t *testing.T) {
	t.Setenv(env, "")
	p := filepath.Join(t.TempDir(), "c.yaml")
	if b, fromEnv, err := Read(env, p); err != nil || fromEnv || b != nil {
		t.Fatalf("missing: %q %v %v", b, fromEnv, err)
	}
	_ = os.WriteFile(p, []byte("file"), 0o600)
	if b, fromEnv, err := Read(env, p); err != nil || fromEnv || string(b) != "file" {
		t.Fatalf("file: %q %v %v", b, fromEnv, err)
	}
}

func TestCheckWritable(t *testing.T) {
	t.Setenv(env, "")
	if err := CheckWritable(env); err != nil {
		t.Fatal(err)
	}
	t.Setenv(env, "secret-token")
	err := CheckWritable(env)
	if !errors.Is(err, ErrReadOnly) || !strings.Contains(err.Error(), env) || strings.Contains(err.Error(), "secret-token") {
		t.Fatalf("err = %v", err)
	}
}
