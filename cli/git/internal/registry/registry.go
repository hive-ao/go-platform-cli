// @author Seok Kyun. Choi.
// @since 2026-08-03
package registry

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"gopkg.in/yaml.v3"

	"github.com/hive-ao/go-platform-cli/cli/git/internal/discover"
)

// yamlRegistry mirrors repos.yaml's top-level structure.
type yamlRegistry struct {
	Repos []string `yaml:"repos"`
}

// DefaultPath returns ~/.git-cli/repos.yaml, the registry file managed by
// "repo add"/"repo remove"/"repo list". Kept separate from config.yaml
// (clone's groups / protected_branches, hand-edited) since this file is
// rewritten programmatically on every add/remove.
func DefaultPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("홈 디렉터리를 확인할 수 없습니다: %w", err)
	}
	return filepath.Join(home, ".git-cli", "repos.yaml"), nil
}

// List reads the registered repository paths from path, sorted. A missing
// file is not an error — it simply means nothing has been registered yet.
func List(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("레지스트리 파일을 읽을 수 없습니다: %w", err)
	}

	var raw yamlRegistry
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("레지스트리 파일을 해석할 수 없습니다: %w", err)
	}

	repos := append([]string{}, raw.Repos...)
	sort.Strings(repos)
	return repos, nil
}

// FilterExisting splits repos into those that still look like a git
// repository on disk and those that don't (e.g. deleted since being
// registered).
func FilterExisting(repos []string) (existing, missing []string) {
	for _, r := range repos {
		if discover.IsGitTarget(r) {
			existing = append(existing, r)
		} else {
			missing = append(missing, r)
		}
	}
	return existing, missing
}

// Add resolves pattern (absolute/relative/glob path, same rules as --path)
// into concrete git repository paths at call time — a snapshot, not a live
// pattern re-evaluated on later runs — and merges the newly found
// repositories into the registry at path. Returns the repos that were
// newly added; already-registered repos are skipped rather than duplicated.
func Add(path, pattern string) (added []string, err error) {
	found, err := discover.Find(pattern)
	if err != nil {
		return nil, err
	}

	existing, err := List(path)
	if err != nil {
		return nil, err
	}

	seen := make(map[string]bool, len(existing))
	for _, r := range existing {
		seen[r] = true
	}

	merged := append([]string{}, existing...)
	for _, r := range found {
		if seen[r] {
			continue
		}
		seen[r] = true
		merged = append(merged, r)
		added = append(added, r)
	}

	if err := save(path, merged); err != nil {
		return nil, err
	}
	return added, nil
}

// Remove resolves target to an absolute path (same rules as Add's input,
// minus glob expansion — one path at a time) and removes it from the
// registry at path if present. Reports whether it was found. Removing an
// entry whose directory no longer exists on disk is allowed, since that's
// the common reason to remove it.
func Remove(path, target string) (removed bool, err error) {
	abs, err := resolveTarget(target)
	if err != nil {
		return false, err
	}

	existing, err := List(path)
	if err != nil {
		return false, err
	}

	kept := make([]string, 0, len(existing))
	for _, r := range existing {
		if r == abs {
			removed = true
			continue
		}
		kept = append(kept, r)
	}
	if !removed {
		return false, nil
	}

	if err := save(path, kept); err != nil {
		return false, err
	}
	return true, nil
}

func resolveTarget(target string) (string, error) {
	expanded, err := discover.ExpandHome(target)
	if err != nil {
		return "", err
	}
	return filepath.Abs(expanded)
}

func save(path string, repos []string) error {
	sort.Strings(repos)
	data, err := yaml.Marshal(yamlRegistry{Repos: repos})
	if err != nil {
		return fmt.Errorf("레지스트리 파일을 직렬화할 수 없습니다: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("레지스트리 디렉터리를 만들 수 없습니다: %w", err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("레지스트리 파일을 쓸 수 없습니다: %w", err)
	}
	return nil
}
