package agent

import (
	"bytes"
	"testing"
)

func TestEnvelopes(t *testing.T) {
	cases := []struct {
		name string
		fn   func(*bytes.Buffer) error
		want string
	}{
		{"success", func(b *bytes.Buffer) error { return WriteSuccess(b, map[string]string{"a": "<b>"}, nil) },
			"{\n  \"status\": \"success\",\n  \"data\": {\n    \"a\": \"<b>\"\n  }\n}\n"},
		{"success meta total only", func(b *bytes.Buffer) error { return WriteSuccess(b, []int{1}, &Meta{Total: 1}) },
			"{\n  \"status\": \"success\",\n  \"data\": [\n    1\n  ],\n  \"meta\": {\n    \"total\": 1\n  }\n}\n"},
		{"meta total+truncated", func(b *bytes.Buffer) error { return WriteSuccess(b, 0, &Meta{Total: 2, Truncated: true}) },
			"{\n  \"status\": \"success\",\n  \"data\": 0,\n  \"meta\": {\n    \"total\": 2,\n    \"truncated\": true\n  }\n}\n"},
		{"error int code", func(b *bytes.Buffer) error { return WriteError(b, 404, "없음") },
			"{\n  \"status\": \"error\",\n  \"error\": {\n    \"code\": 404,\n    \"message\": \"없음\"\n  }\n}\n"},
		{"error string compact", func(b *bytes.Buffer) error { return WriteError(b, "blocked", "막힘", Compact()) },
			"{\"status\":\"error\",\"error\":{\"code\":\"blocked\",\"message\":\"막힘\"}}\n"},
	}
	for _, c := range cases {
		var b bytes.Buffer
		if err := c.fn(&b); err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if b.String() != c.want {
			t.Errorf("%s:\n got %q\nwant %q", c.name, b.String(), c.want)
		}
	}
}
