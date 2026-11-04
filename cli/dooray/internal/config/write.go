// @author Seok Kyun. Choi.
// @since 2026-11-04
package config

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// DefaultAPIHost is the Dooray API host written by init when neither --host
// nor an existing profile value is given.
const DefaultAPIHost = "https://api.dooray.com"

// ErrTokenRequired is returned by SaveProfile when the profile has no API
// token yet and none was given.
var ErrTokenRequired = errors.New("API 토큰이 필요합니다")

// SaveInput is one `config init` request. Empty fields mean "keep what the
// file has"; AdminToken == "" leaves admins untouched.
type SaveInput struct {
	Profile    string
	Host       string
	Web        string
	Token      string
	AdminHost  string
	AdminToken string
}

// SaveResult reports what SaveProfile wrote. It carries no secret values.
type SaveResult struct {
	Profile     string
	AdminTenant string // tenant whose admins entry was written, "" if none
	MigratedTo  string // backup path when an old single-file config was migrated
}

// SaveProfile writes profiles.<Profile> and, when AdminToken is given,
// admins.<tenant> to the YAML file at path (created with mode 600).
//
// Only those keys change: other profiles, other tenants' Admin, output/agent/
// cache keys and comments are preserved (the file is edited as a yaml.v3 node
// tree). default.profile is set only when absent. A file without profiles but
// with dooray.host/token is first migrated into profiles.default (the original
// is backed up as <path>.bak-<YYYYMMDDHHMMSS>). Nothing is written when
// validation fails.
func SaveProfile(path string, in SaveInput) (SaveResult, error) {
	res := SaveResult{Profile: in.Profile}
	raw, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return res, fmt.Errorf("설정 파일을 읽을 수 없습니다 (%s): %w", path, err)
	}

	var doc yaml.Node
	if len(bytes.TrimSpace(raw)) > 0 {
		if err := yaml.Unmarshal(raw, &doc); err != nil {
			return res, fmt.Errorf("설정 파일을 해석할 수 없습니다 (%s): %w", path, err)
		}
	}
	root, err := rootMapping(&doc)
	if err != nil {
		return res, err
	}

	migrate := false
	if profiles := mapGet(root, "profiles"); profiles == nil || len(profiles.Content) == 0 {
		if d := mapGet(root, "dooray"); d != nil && d.Kind == yaml.MappingNode &&
			(scalarOf(d, "host") != "" || scalarOf(d, "token") != "") {
			migrate = true
		}
	}

	if migrate {
		migrateLegacy(root)
	}

	prof := mapEnsure(mapEnsure(root, "profiles"), in.Profile)
	token := firstNonEmpty(in.Token, scalarOf(prof, "token"))
	if token == "" {
		return res, ErrTokenRequired
	}

	tenant := ""
	if in.AdminToken != "" {
		apiTenant, adminTenant := TenantOf(token), TenantOf(in.AdminToken)
		if apiTenant != "" && adminTenant != "" && !strings.EqualFold(apiTenant, adminTenant) {
			return res, fmt.Errorf("API 토큰의 회사(%q)와 Admin 토큰의 회사(%q)가 다릅니다 — 같은 회사의 토큰이어야 합니다", apiTenant, adminTenant)
		}
		if tenant = firstNonEmpty(adminTenant, apiTenant); tenant == "" {
			return res, errors.New("회사(테넌트)를 알 수 없습니다 — API 토큰이나 Admin 토큰이 \"회사ID:토큰\" 형식이어야 합니다")
		}
	}

	if migrate {
		backup := fmt.Sprintf("%s.bak-%s", path, time.Now().Format("20060102150405"))
		if err := writeFile(backup, raw); err != nil {
			return res, fmt.Errorf("백업을 쓸 수 없습니다 (%s): %w", backup, err)
		}
		res.MigratedTo = backup
	}

	mapSet(prof, "host", firstNonEmpty(in.Host, scalarOf(prof, "host"), DefaultAPIHost))
	mapSet(prof, "token", token)
	if in.Web != "" {
		mapSet(prof, "web", in.Web)
	}

	if in.AdminToken != "" {
		admin := mapEnsure(mapEnsure(root, "admins"), tenant)
		mapSet(admin, "adminToken", in.AdminToken)
		if in.AdminHost != "" {
			mapSet(admin, "adminHost", in.AdminHost)
		}
		// The old per-profile copy would be a second source of truth.
		mapDel(prof, "adminToken")
		mapDel(prof, "adminHost")
		res.AdminTenant = tenant
	}

	def := mapEnsure(root, "default")
	if scalarOf(def, "profile") == "" {
		mapSet(def, "profile", in.Profile)
	}

	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(&doc); err != nil {
		return res, fmt.Errorf("설정을 직렬화할 수 없습니다: %w", err)
	}
	_ = enc.Close()
	if err := writeFile(path, buf.Bytes()); err != nil {
		return res, fmt.Errorf("설정 파일을 쓸 수 없습니다 (%s): %w", path, err)
	}
	return res, nil
}

// migrateLegacy moves dooray.host/token/web/fileHost into profiles.default
// and dooray.adminToken/adminHost into admins.<tenant of the token>, so the
// old single-account file becomes the profile layout the Hive reads. The
// previously selected profile (dooray.profile, else "default") becomes
// default.profile, so the account that was selected stays selected.
func migrateLegacy(root *yaml.Node) {
	d := mapGet(root, "dooray")
	prof := mapEnsure(mapEnsure(root, "profiles"), DefaultProfile)
	for _, k := range []string{"host", "token", "web", "fileHost"} {
		if v := scalarOf(d, k); v != "" {
			mapSet(prof, k, v)
		}
		mapDel(d, k)
	}

	adminToken, adminHost := scalarOf(d, "adminToken"), scalarOf(d, "adminHost")
	if adminToken != "" || adminHost != "" {
		tenant := firstNonEmpty(TenantOf(scalarOf(prof, "token")), TenantOf(adminToken))
		if tenant != "" && adminToken != "" {
			admin := mapEnsure(mapEnsure(root, "admins"), tenant)
			if scalarOf(admin, "adminToken") == "" {
				mapSet(admin, "adminToken", adminToken)
				if adminHost != "" {
					mapSet(admin, "adminHost", adminHost)
				}
			}
		} else {
			// No tenant to key it by: keep it on the account itself.
			if adminToken != "" {
				mapSet(prof, "adminToken", adminToken)
			}
			if adminHost != "" {
				mapSet(prof, "adminHost", adminHost)
			}
		}
		mapDel(d, "adminToken")
		mapDel(d, "adminHost")
	}

	def := mapEnsure(root, "default")
	if scalarOf(def, "profile") == "" {
		mapSet(def, "profile", firstNonEmpty(scalarOf(d, "profile"), DefaultProfile))
	}
	mapDel(d, "profile")
}

func rootMapping(doc *yaml.Node) (*yaml.Node, error) {
	if doc.Kind == 0 {
		doc.Kind = yaml.DocumentNode
		doc.Content = []*yaml.Node{{Kind: yaml.MappingNode, Tag: "!!map"}}
	}
	if doc.Kind != yaml.DocumentNode || len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, errors.New("설정 파일의 최상위가 맵이 아닙니다")
	}
	return doc.Content[0], nil
}

func mapGet(m *yaml.Node, key string) *yaml.Node {
	if m == nil || m.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i+1]
		}
	}
	return nil
}

// mapEnsure returns m[key] as a mapping, creating (or replacing a null
// value with) an empty one.
func mapEnsure(m *yaml.Node, key string) *yaml.Node {
	if v := mapGet(m, key); v != nil {
		if v.Kind == yaml.MappingNode {
			return v
		}
		*v = yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		return v
	}
	v := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	m.Content = append(m.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key}, v)
	return v
}

func mapSet(m *yaml.Node, key, value string) {
	val := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value}
	if v := mapGet(m, key); v != nil {
		// Keep the comments attached to the existing value node.
		v.Kind, v.Tag, v.Value, v.Style, v.Content = val.Kind, val.Tag, val.Value, 0, nil
		return
	}
	m.Content = append(m.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key}, val)
}

func mapDel(m *yaml.Node, key string) {
	if m == nil || m.Kind != yaml.MappingNode {
		return
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			m.Content = append(m.Content[:i], m.Content[i+2:]...)
			return
		}
	}
}

func scalarOf(m *yaml.Node, key string) string {
	if v := mapGet(m, key); v != nil && v.Kind == yaml.ScalarNode {
		return strings.TrimSpace(v.Value)
	}
	return ""
}

func firstNonEmpty(vs ...string) string {
	for _, v := range vs {
		if v != "" {
			return v
		}
	}
	return ""
}

func writeFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return err
	}
	return os.Chmod(path, 0o600)
}
