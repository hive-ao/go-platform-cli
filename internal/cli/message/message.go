// @author Seok Kyun. Choi.
// @since 2026-08-23
package message

import (
	"encoding/base64"
	"strconv"
	"unicode/utf8"

	"github.com/spf13/cobra"

	api "gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/kafka"
)

// NewCommand returns the `message` command with its peek subcommand.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "message",
		Short: "토픽 메시지를 조회한다 (컨슈머 그룹 미가입)",
	}

	cmd.AddCommand(newPeekCmd())

	return cmd
}

// recordRow is the human/JSON/YAML view of a single fetched record. Value
// (and Key, if present) is base64-encoded when it is not valid UTF-8 —
// Kafka payloads are arbitrary bytes, and silently mangling non-text
// payloads into a JSON/YAML string would corrupt them.
type recordRow struct {
	Topic     string            `json:"topic" yaml:"topic"`
	Partition int32             `json:"partition" yaml:"partition"`
	Offset    int64             `json:"offset" yaml:"offset"`
	Key       string            `json:"key,omitempty" yaml:"key,omitempty"`
	Value     string            `json:"value" yaml:"value"`
	Encoding  string            `json:"encoding,omitempty" yaml:"encoding,omitempty"`
	Timestamp string            `json:"timestamp" yaml:"timestamp"`
	Headers   map[string]string `json:"headers,omitempty" yaml:"headers,omitempty"`
}

// peekResult is the human/JSON/YAML view of `message peek`. It implements
// output.Tabler for human-mode table rendering.
type peekResult []recordRow

func newPeekResult(records []api.Record) peekResult {
	items := make(peekResult, len(records))
	for i, r := range records {
		key, value, encoding := encodeKeyValue(r.Key, r.Value)
		items[i] = recordRow{
			Topic:     r.Topic,
			Partition: r.Partition,
			Offset:    r.Offset,
			Key:       key,
			Value:     value,
			Encoding:  encoding,
			Timestamp: r.Timestamp.UTC().Format("2006-01-02T15:04:05.000000000Z"),
			Headers:   r.Headers,
		}
	}
	return items
}

// encodeKeyValue returns key/value as-is when value is valid UTF-8,
// otherwise base64-encodes both and reports "base64" as the encoding.
func encodeKeyValue(key, value string) (encodedKey, encodedValue, encoding string) {
	if utf8.ValidString(value) {
		return key, value, ""
	}
	return base64.StdEncoding.EncodeToString([]byte(key)), base64.StdEncoding.EncodeToString([]byte(value)), "base64"
}

// Header implements output.Tabler.
func (l peekResult) Header() []string {
	return []string{"PARTITION", "OFFSET", "TIMESTAMP", "KEY", "VALUE"}
}

// Rows implements output.Tabler.
func (l peekResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{strconv.FormatInt(int64(r.Partition), 10), strconv.FormatInt(r.Offset, 10), r.Timestamp, r.Key, r.Value}
	}
	return rows
}
