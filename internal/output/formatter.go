// @author Seok Kyun. Choi.
// @since 2026-10-09
package output

import (
	"encoding/json"
	"fmt"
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

// Write renders data to w according to format. Human format falls back to
// fmt.Fprintf when data does not implement Tabler; JSON/YAML marshal data
// directly.
func Write(w io.Writer, format Format, data any) error {
	switch format {
	case FormatJSON:
		enc := json.NewEncoder(w)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "  ")
		return enc.Encode(data)
	case FormatYAML:
		// Round-trip through JSON so YAML keys follow the json tags the SDK
		// types carry (yaml.v3 would otherwise lowercase the Go field names).
		raw, err := json.Marshal(data)
		if err != nil {
			return err
		}
		var generic any
		if err := json.Unmarshal(raw, &generic); err != nil {
			return err
		}
		enc := yaml.NewEncoder(w)
		if err := enc.Encode(generic); err != nil {
			return err
		}
		return enc.Close()
	default:
		if t, ok := data.(Tabler); ok {
			return writeTable(w, t)
		}
		_, err := fmt.Fprintf(w, "%v\n", data)
		return err
	}
}
