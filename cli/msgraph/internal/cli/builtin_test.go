package cli

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hive-ao/go-platform-cli/cli/msgraph/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/msgraph/internal/config"
	"github.com/hive-ao/go-platform-cli/cli/msgraph/internal/tokenstore"
	"github.com/hive-ao/go-platform-cli/pkg/msgraph"
)

func builtinID(t *testing.T, id string) {
	t.Helper()
	orig := config.BuiltinClientID
	t.Cleanup(func() { config.BuiltinClientID = orig })
	config.BuiltinClientID = id
	t.Setenv("M365_CLI_BUILTIN_CLIENT", "")
}

func currentOAuth(t *testing.T) (cliutil.Credential, *config.Config) {
	t.Helper()
	cfg, err := config.Load(nil)
	if err != nil {
		t.Fatal(err)
	}
	path, _ := cfg.TokenPath()
	stored, err := tokenstore.File{Path: path}.Load()
	if err != nil {
		t.Fatal(err)
	}
	return cliutil.Current(cfg, stored), cfg
}

func TestBuiltinNotReady(t *testing.T) {
	isolate(t)
	builtinID(t, "")
	d := statusOf(t)
	if d["builtinClientReady"] != false || d["clientSource"] != "" || d["tokenSource"] != "none" {
		t.Fatalf("%v", d)
	}
	_, _, err := run(t, "auth", "login", "--builtin-client", "--no-browser")
	if err == nil || cliutil.ExitCode(err) != 3 {
		t.Fatalf("%v", err)
	}
	t.Setenv("M365_CLI_CONFIG_DATA", "default:\n  builtin_client: true\nauth:\n  refresh_token: SEED\n")
	_, _, err = run(t, "mail", "folders")
	if err == nil || cliutil.ExitCode(err) != 3 || strings.Contains(err.Error(), "SEED") {
		t.Fatalf("%v", err)
	}
}

func TestClientOrderAndStatus(t *testing.T) {
	isolate(t)
	builtinID(t, "BUILTIN")
	neverConnect(t)
	t.Setenv("M365_CLI_REFRESH_TOKEN", "SEED")
	d := statusOf(t)
	if d["clientId"] != "BUILTIN" || d["clientSource"] != "builtin" || d["tokenSource"] != "config" || d["builtinClientReady"] != true {
		t.Fatalf("내장만: %v", d)
	}
	t.Setenv("M365_CLI_CLIENT_ID", "mine")
	if d := statusOf(t); d["clientId"] != "mine" || d["clientSource"] != "config" {
		t.Fatalf("사용자 것이 먼저: %v", d)
	}
	t.Setenv("M365_CLI_BUILTIN_CLIENT", "true")
	if d := statusOf(t); d["clientId"] != "BUILTIN" || d["clientSource"] != "builtin" {
		t.Fatalf("builtin_client: %v", d)
	}
}

// A token in the file stays with the client that issued it, rotation keeps the
// mark, and export hands it on.
func TestBuiltinTokenFileKeepsItsClient(t *testing.T) {
	dir := isolate(t)
	builtinID(t, "BUILTIN")
	var forms []url.Values
	aad := fakeAAD(t, func(f url.Values, w http.ResponseWriter) {
		forms = append(forms, f)
		_, _ = io.WriteString(w, `{"access_token":"A","refresh_token":"ROTATED","expires_in":3600}`)
	})
	file := tokenstore.File{Path: filepath.Join(dir, "token.json")}
	if err := file.Save(&tokenstore.Stored{Token: msgraph.Token{RefreshToken: "R"}, BuiltinClient: true}); err != nil {
		t.Fatal(err)
	}
	t.Setenv("M365_CLI_CLIENT_ID", "mine")
	t.Setenv("M365_CLI_CLIENT_SECRET", "my-secret")

	cred, _ := currentOAuth(t)
	if cred.Client.ID != "BUILTIN" || cred.Client.Secret != "" || cred.Source != "file" || !cred.BuiltinClient {
		t.Fatalf("%+v", cred)
	}
	oc := msgraph.OAuthConfig{ClientID: cred.Client.ID, Authority: aad.URL}
	if _, err := oc.Refresh(context.Background(), cred.Token.RefreshToken); err != nil {
		t.Fatal(err)
	}
	if forms[0].Has("client_secret") {
		t.Fatalf("내장 클라이언트 요청에 비밀: %v", forms[0])
	}
	out, _, err := run(t, "--agent", "auth", "export")
	_, d := envelope(t, out)
	if err != nil || d["refresh_token"] != "R" || d["builtin_client"] != true {
		t.Fatalf("export: %v %s", err, out)
	}
}

func TestExportedValuesAloneRunInEmptyHome(t *testing.T) {
	dir := isolate(t)
	builtinID(t, "BUILTIN")
	t.Setenv("M365_CLI_CONFIG_DATA", "default:\n  builtin_client: true\nauth:\n  refresh_token: SEED\n")
	cred, cfg := currentOAuth(t)
	if cred.Client.ID != "BUILTIN" || cred.Source != "config" || !cred.BuiltinClient || cred.Token.RefreshToken != "SEED" {
		t.Fatalf("%+v", cred)
	}
	if _, err := cliutil.NewClient(context.Background(), cfg); err != nil {
		t.Fatal(err)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Fatalf("클라이언트를 만들기만 했는데 파일이 생겼다: %v", entries)
	}
}
