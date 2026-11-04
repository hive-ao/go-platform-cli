// @author Seok Kyun. Choi.
// @since 2026-10-09
package coverage

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	sdk "github.com/hive-ao/go-integrations-sdk/pkg/coverage"
	"github.com/hive-ao/go-platform-cli/cli/quality/internal/cli/cliutil"
)

// defaultReports are slash-separated path suffixes of the usual report
// locations, searched under the repository root.
var defaultReports = []string{
	"build/reports/jacoco/test/jacocoTestReport.xml",
	"target/site/jacoco/jacoco.xml",
	"coverage/lcov.info",
	"coverage/cobertura-coverage.xml",
	"cover.out",
	"coverage.out",
}

const noReportHint = "커버리지 보고서를 찾지 못했다. 먼저 만든다 — 예: ./gradlew test jacocoTestReport · go test -coverprofile=cover.out ./... · npx vitest run --coverage (또는 --report <경로>)"

var skipDirs = map[string]bool{".git": true, "testdata": true, "node_modules": true, "vendor": true, ".gradle": true}

type inputs struct {
	root    string
	reports []string
	format  sdk.Format
	limit   int
	json    bool
	agent   bool
}

func readInputs(cmd *cobra.Command) (*inputs, error) {
	path, _ := cmd.Flags().GetString("path")
	reports, _ := cmd.Flags().GetStringArray("report")
	format, _ := cmd.Flags().GetString("format")
	limit, _ := cmd.Flags().GetInt("limit")
	asJSON, _ := cmd.Flags().GetBool("json")
	agent, _ := cmd.Flags().GetBool("agent")
	if limit < 1 {
		return nil, &cliutil.ArgError{Err: fmt.Errorf("--limit은 1 이상이어야 한다")}
	}
	root, err := gitOutput(path, "rev-parse", "--show-toplevel")
	if err != nil {
		return nil, &cliutil.ArgError{Err: fmt.Errorf("%s는 git 저장소가 아니다: %w", path, err)}
	}
	root = strings.TrimSpace(root)
	abs := make([]string, 0, len(reports))
	for _, r := range reports {
		a, err := filepath.Abs(r)
		if err != nil {
			return nil, err
		}
		abs = append(abs, a)
	}
	return &inputs{root: root, reports: abs, format: sdk.Format(format), limit: limit, json: asJSON, agent: agent}, nil
}

// load finds, parses, merges and relocates the reports.
func (in *inputs) load() (*sdk.Report, error) {
	if len(in.reports) == 0 {
		in.reports = findReports(in.root)
	}
	if len(in.reports) == 0 {
		return nil, &cliutil.NotFoundError{Err: errors.New(noReportHint)}
	}
	modPath := goModulePath(in.root)
	var reps []*sdk.Report
	for _, p := range in.reports {
		data, err := os.ReadFile(p)
		if err != nil {
			return nil, fmt.Errorf("보고서를 읽지 못했다: %w", err)
		}
		rep, err := sdk.Parse(data, sdk.ParseOptions{Format: in.format, Root: in.root, ModulePath: modPath})
		if err != nil {
			return nil, fmt.Errorf("%s: %w", p, err)
		}
		reps = append(reps, rep)
	}
	rep := sdk.Merge(reps...)
	if files, err := gitOutput(in.root, "ls-files"); err == nil {
		rep = rep.Relocate(strings.Split(strings.TrimSpace(files), "\n"))
	}
	return rep, nil
}

func findReports(root string) []string {
	var found []string
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if skipDirs[d.Name()] && p != root {
				return filepath.SkipDir
			}
			return nil
		}
		rel := filepath.ToSlash(strings.TrimPrefix(p, root+string(filepath.Separator)))
		for _, suf := range defaultReports {
			if rel == suf || strings.HasSuffix(rel, "/"+suf) {
				found = append(found, p)
				break
			}
		}
		return nil
	})
	return found
}

// goModulePath returns the module path of the go.mod at root, or "".
func goModulePath(root string) string {
	f, err := os.Open(filepath.Join(root, "go.mod"))
	if err != nil {
		return ""
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if rest, ok := strings.CutPrefix(strings.TrimSpace(sc.Text()), "module "); ok {
			return strings.Trim(strings.TrimSpace(rest), `"`)
		}
	}
	return ""
}

func gitOutput(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %s", strings.Join(args, " "), strings.TrimSpace(stderr.String()))
	}
	return string(out), nil
}

// changedLines returns the lines added or changed since the merge base of
// base and HEAD, committed or not. Untracked files count as fully changed.
func changedLines(root, base string) (sdk.ChangedLines, error) {
	mb, err := gitOutput(root, "merge-base", base, "HEAD")
	if err != nil {
		return nil, fmt.Errorf("기준 %q를 찾지 못했다 (--base로 지정): %w", base, err)
	}
	diff, err := gitOutput(root, "diff", "--unified=0", "--no-color", "--no-ext-diff", "--no-renames", strings.TrimSpace(mb))
	if err != nil {
		return nil, err
	}
	changed := sdk.ParseDiff(diff)
	untracked, err := gitOutput(root, "ls-files", "--others", "--exclude-standard", "--full-name")
	if err != nil {
		return nil, err
	}
	for _, name := range strings.Split(strings.TrimSpace(untracked), "\n") {
		if name == "" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(root, name))
		if err != nil || bytes.IndexByte(data, 0) >= 0 {
			continue
		}
		n := bytes.Count(data, []byte("\n"))
		if len(data) > 0 && data[len(data)-1] != '\n' {
			n++
		}
		for i := 1; i <= n; i++ {
			changed[name] = append(changed[name], i)
		}
	}
	return changed, nil
}
