// @author Seok Kyun. Choi.
// @since 2026-10-09
package ec2

import "testing"

func TestParseTags(t *testing.T) {
	m, err := ParseTags([]string{"env=prod", "Name=a=b"})
	if err != nil || m["env"] != "prod" || m["Name"] != "a=b" {
		t.Fatalf("ParseTags() = %v, %v", m, err)
	}
	if m, err := ParseTags(nil); m != nil || err != nil {
		t.Fatalf("ParseTags(nil) = %v, %v", m, err)
	}
	for _, bad := range []string{"novalue", "=v"} {
		if _, err := ParseTags([]string{bad}); err == nil {
			t.Errorf("ParseTags(%q) = nil error", bad)
		}
	}
}
