// @author Seok Kyun. Choi.
// @since 2026-10-14
package config

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestProfileList_AgentJSONOmitsTokens(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	content := "dooray:\n  profile: work\nprofiles:\n  work:\n    host: https://w.example.com\n    token: SECRET-W\n    adminToken: SECRET-A\n  home:\n    host: https://h.example.com\n    token: SECRET-H\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	root := &cobra.Command{Use: "dooray-cli"}
	root.PersistentFlags().String("config", "", "")
	root.PersistentFlags().String("profile", "", "")
	root.PersistentFlags().Bool("json", false, "")
	root.PersistentFlags().Bool("yaml", false, "")
	root.PersistentFlags().Bool("agent", false, "")
	root.AddCommand(NewCommand())

	var out bytes.Buffer
	root.SetOut(&out)
	root.SetArgs([]string{"config", "profile", "list", "--agent", "--json", "--config", path})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "SECRET") || strings.Contains(strings.ToLower(out.String()), "token") {
		t.Errorf("토큰이 출력에 포함됨: %s", out.String())
	}
	var env struct {
		Status string       `json:"status"`
		Data   []profileRow `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if env.Status != "success" || len(env.Data) != 2 || env.Data[0].Name != "home" || env.Data[0].Default || !env.Data[1].Default {
		t.Errorf("env = %+v", env)
	}
}

func newTestRoot() *cobra.Command {
	root := &cobra.Command{Use: "dooray-cli", SilenceUsage: true, SilenceErrors: true}
	root.PersistentFlags().String("config", "", "")
	root.PersistentFlags().String("profile", "", "")
	root.PersistentFlags().String("host", "", "")
	root.PersistentFlags().Bool("json", false, "")
	root.PersistentFlags().Bool("yaml", false, "")
	root.PersistentFlags().Bool("agent", false, "")
	root.AddCommand(NewCommand())
	return root
}

func runCmd(t *testing.T, args ...string) (string, error) {
	t.Helper()
	root := newTestRoot()
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetIn(strings.NewReader(""))
	root.SetArgs(args)
	err := root.Execute()
	return out.String(), err
}

func TestInit_EnvThenProfileList(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	t.Setenv("DOORAY_CLI_INIT_TOKEN", "tenantA:SECRET-API")
	t.Setenv("DOORAY_CLI_INIT_ADMIN_TOKEN", "SECRET-ADMIN")
	out, err := runCmd(t, "config", "init", "--profile", "work", "--config", path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "SECRET") {
		t.Errorf("출력에 토큰 값이 있음: %s", out)
	}
	if !strings.Contains(out, `프로필 "work" 저장됨`) || !strings.Contains(out, `회사(테넌트) "tenantA" Admin 저장됨`) {
		t.Errorf("출력 = %s", out)
	}

	// 같은 회사 두 번째 계정은 Admin 없이도 회사 Admin을 함께 쓴다(env 비움).
	t.Setenv("DOORAY_CLI_INIT_TOKEN", "tenantA:SECRET-BOT")
	t.Setenv("DOORAY_CLI_INIT_ADMIN_TOKEN", "")
	if _, err := runCmd(t, "config", "init", "--profile", "bot", "--config", path); err != nil {
		t.Fatal(err)
	}

	out, err = runCmd(t, "config", "profile", "list", "--agent", "--json", "--config", path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "SECRET") {
		t.Errorf("목록에 토큰 값이 있음: %s", out)
	}
	var env struct {
		Data []profileRow `json:"data"`
	}
	if err := json.Unmarshal([]byte(out), &env); err != nil {
		t.Fatal(err)
	}
	if len(env.Data) != 2 {
		t.Fatalf("data = %+v", env.Data)
	}
	for _, r := range env.Data {
		if r.Tenant != "tenantA" || !r.Admin {
			t.Errorf("%+v", r)
		}
	}
	if !env.Data[1].Default || env.Data[1].Name != "work" {
		t.Errorf("default.profile은 처음 init한 work여야 함: %+v", env.Data)
	}
}

func TestInit_NonTTYWithoutTokenFails(t *testing.T) {
	t.Setenv("DOORAY_CLI_INIT_TOKEN", "")
	t.Setenv("DOORAY_CLI_INIT_ADMIN_TOKEN", "")
	path := filepath.Join(t.TempDir(), "config.yaml")
	_, err := runCmd(t, "config", "init", "--config", path)
	if err == nil || !strings.Contains(err.Error(), "DOORAY_CLI_INIT_TOKEN") {
		t.Errorf("err = %v", err)
	}
}

func TestInit_TenantMismatchErrorHidesTokens(t *testing.T) {
	t.Setenv("DOORAY_CLI_INIT_TOKEN", "tenantA:SECRET-API")
	t.Setenv("DOORAY_CLI_INIT_ADMIN_TOKEN", "tenantB:SECRET-ADMIN")
	path := filepath.Join(t.TempDir(), "config.yaml")
	out, err := runCmd(t, "config", "init", "--config", path)
	if err == nil || strings.Contains(err.Error()+out, "SECRET") {
		t.Errorf("err = %v out = %s", err, out)
	}
}
