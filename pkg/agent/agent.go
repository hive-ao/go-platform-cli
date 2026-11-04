// Package agent writes the --agent JSON envelopes every CLI in this repository
// shares:
//
//	{"status":"success","data":…,"meta":{…}}
//	{"status":"error","error":{"code":…,"message":"…"}}
//
// Error classification and exit codes stay in each CLI — their contracts
// differ (numeric HTTP-style codes vs string codes).
package agent

import (
	"encoding/json"
	"io"
)

// Meta carries pagination info for agent-mode list responses. Every field is
// omitempty, so CLIs that only set Total produce the same JSON as before.
type Meta struct {
	Total   int `json:"total,omitempty"`
	Page    int `json:"page,omitempty"`
	PerPage int `json:"per_page,omitempty"`
	// Truncated is true when the server holds more matches than were returned
	// (sonar-cli).
	Truncated bool `json:"truncated,omitempty"`
}

type successEnvelope struct {
	Status string `json:"status"`
	Data   any    `json:"data"`
	Meta   *Meta  `json:"meta,omitempty"`
}

type errorEnvelope struct {
	Status string      `json:"status"`
	Error  errorDetail `json:"error"`
}

type errorDetail struct {
	Code    any    `json:"code"`
	Message string `json:"message"`
}

type options struct{ compact bool }

// Option changes how envelopes are encoded.
type Option func(*options)

// Compact writes the envelope on one line instead of indenting by two spaces
// (mariadb-cli's contract).
func Compact() Option { return func(o *options) { o.compact = true } }

// Encode writes v as JSON without HTML escaping, indented by two spaces
// unless Compact is given.
func Encode(w io.Writer, v any, opts ...Option) error {
	var o options
	for _, fn := range opts {
		fn(&o)
	}
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	if !o.compact {
		enc.SetIndent("", "  ")
	}
	return enc.Encode(v)
}

// WriteSuccess writes {"status":"success","data":data[,"meta":meta]}.
func WriteSuccess(w io.Writer, data any, meta *Meta, opts ...Option) error {
	return Encode(w, successEnvelope{Status: "success", Data: data, Meta: meta}, opts...)
}

// WriteError writes {"status":"error","error":{"code":code,"message":message}}.
// code is an int (HTTP-style) or a string, as the CLI's contract says.
func WriteError(w io.Writer, code any, message string, opts ...Option) error {
	return Encode(w, errorEnvelope{Status: "error", Error: errorDetail{Code: code, Message: message}}, opts...)
}
