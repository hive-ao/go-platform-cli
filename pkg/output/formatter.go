package output

import (
	"encoding/json"
	"io"

	"gopkg.in/yaml.v3"
)

// Format identifies how command results should be rendered.
type Format string

// Supported output formats.
const (
	FormatHuman Format = "human"
	FormatJSON  Format = "json"
	FormatYAML  Format = "yaml"
)

type options struct {
	yamlViaJSON bool
}

// Option changes how Write renders.
type Option func(*options)

// YAMLViaJSON makes YAML output use the json tags of data (round-trip through
// JSON) instead of yaml.v3's lowercased Go field names. aws-cli needs it for
// SDK types that carry only json tags.
func YAMLViaJSON() Option { return func(o *options) { o.yamlViaJSON = true } }

// Write renders data to w according to format. Human format falls back to
// fmt.Fprintf when data does not implement Tabler; JSON/YAML marshal data
// directly.
func Write(w io.Writer, format Format, data any, opts ...Option) error {
	var o options
	for _, fn := range opts {
		fn(&o)
	}
	switch format {
	case FormatJSON:
		enc := json.NewEncoder(w)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "  ")
		return enc.Encode(data)
	case FormatYAML:
		v := data
		if o.yamlViaJSON {
			raw, err := json.Marshal(data)
			if err != nil {
				return err
			}
			var generic any
			if err := json.Unmarshal(raw, &generic); err != nil {
				return err
			}
			v = generic
		}
		enc := yaml.NewEncoder(w)
		if err := enc.Encode(v); err != nil {
			return err
		}
		return enc.Close()
	default:
		return WriteHuman(w, data)
	}
}
