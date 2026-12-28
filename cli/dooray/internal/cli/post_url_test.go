// @author Seok Kyun. Choi.
// @since 2026-12-28

package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cache"
)

func TestPostListAndGetCarryIDAndURL(t *testing.T) {
	const postID = "1000000000000000001"
	post := `{"id":"` + postID + `","number":7,"taskNumber":"DEV/7","subject":"s","body":{"content":"b"}}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		result := post
		if filepath.Base(r.URL.Path) == "posts" {
			result = "[" + post + "]"
		}
		fmt.Fprintf(w, `{"header":{"isSuccessful":true},"totalCount":1,"result":%s}`, result)
	}))
	defer srv.Close()

	dir := t.TempDir()
	t.Setenv("HOME", dir)
	cachePath := filepath.Join(dir, "cache.json")
	c := cache.New()
	c.SetProject("DEV", "p1", "w1", "d1", "")
	if err := c.Save(cachePath); err != nil {
		t.Fatal(err)
	}

	run := func(web string, args ...string) map[string]any {
		t.Helper()
		configPath := filepath.Join(dir, "config.yaml")
		yaml := fmt.Sprintf("dooray:\n  host: %s\n  token: \"t1:x\"\n  web: %q\ncache:\n  path: %s\n", srv.URL, web, cachePath)
		if err := os.WriteFile(configPath, []byte(yaml), 0600); err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		cmd := newRootCmd()
		cmd.SetOut(&out)
		cmd.SetArgs(append(args, "--config", configPath, "--project", "DEV", "--agent"))
		if err := cmd.Execute(); err != nil {
			t.Fatal(err)
		}
		var envelope struct {
			Data json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(out.Bytes(), &envelope); err != nil {
			t.Fatalf("%v: %s", err, out.String())
		}
		data := envelope.Data
		if len(data) > 0 && data[0] == '[' {
			var list []json.RawMessage
			if err := json.Unmarshal(data, &list); err != nil || len(list) != 1 {
				t.Fatalf("list = %s", data)
			}
			data = list[0]
		}
		item := map[string]any{}
		if err := json.Unmarshal(data, &item); err != nil {
			t.Fatal(err)
		}
		return item
	}

	for _, args := range [][]string{{"post", "list"}, {"post", "get", postID}} {
		got := run("https://example.dooray.com/", args...)
		if got["postId"] != postID || got["url"] != "https://example.dooray.com/task/"+postID || got["taskNumber"] != "DEV/7" || got["subject"] != "s" {
			t.Errorf("%v = %v", args, got)
		}
		// The test server is not an api.<domain> host, so nothing is guessed.
		got = run("", args...)
		if _, ok := got["url"]; ok || got["postId"] != postID {
			t.Errorf("%v without web = %v", args, got)
		}
	}
}
