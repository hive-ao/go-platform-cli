// @author Seok Kyun. Choi.
// @since 2026-11-04
package runner

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// ParseLines parses docker's --format '{{json .}}' output: one JSON object per
// line. A whole JSON array (older `docker compose ps --format json`) is
// accepted too. Empty output is an empty list, never nil.
func ParseLines(b []byte) ([]map[string]any, error) {
	out := []map[string]any{}
	trimmed := bytes.TrimSpace(b)
	if len(trimmed) == 0 {
		return out, nil
	}
	if trimmed[0] == '[' {
		if err := decode(trimmed, &out); err != nil {
			return nil, fmt.Errorf("docker 출력이 JSON 배열이 아닙니다: %w", err)
		}
		return out, nil
	}
	for i, line := range bytes.Split(trimmed, []byte("\n")) {
		line = bytes.TrimSpace(line)
		if len(line) == 0 {
			continue
		}
		var obj map[string]any
		if err := decode(line, &obj); err != nil {
			return nil, fmt.Errorf("docker 출력 %d번째 줄이 JSON 객체가 아닙니다: %w", i+1, err)
		}
		out = append(out, obj)
	}
	return out, nil
}

// ParseDoc parses output that is one JSON value (docker inspect, version,
// info, compose config --format json). Numbers stay exact (json.Number).
func ParseDoc(b []byte) (any, error) {
	var v any
	if err := decode(bytes.TrimSpace(b), &v); err != nil {
		return nil, fmt.Errorf("docker 출력이 JSON이 아닙니다: %w", err)
	}
	return v, nil
}

func decode(b []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	if err := dec.Decode(v); err != nil {
		return err
	}
	if _, err := dec.Token(); err != io.EOF {
		return fmt.Errorf("JSON 값 뒤에 다른 내용이 있습니다")
	}
	return nil
}

// Top is `docker top` as data — the same shape as the Engine API's
// ContainerTop response.
type Top struct {
	Titles    []string   `json:"titles"`
	Processes [][]string `json:"processes"`
}

// ParseTop splits docker top's aligned table at the header's column starts,
// so values with spaces (CMD) stay whole.
func ParseTop(b []byte) Top {
	top := Top{Titles: []string{}, Processes: [][]string{}}
	lines := strings.Split(strings.TrimRight(string(b), "\n"), "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) == "" {
		return top
	}
	header := lines[0]
	var starts []int
	for i := 0; i < len(header); i++ {
		if header[i] != ' ' && (i == 0 || header[i-1] == ' ') {
			starts = append(starts, i)
		}
	}
	top.Titles = strings.Fields(header)
	for _, line := range lines[1:] {
		if strings.TrimSpace(line) == "" {
			continue
		}
		row := make([]string, len(starts))
		for j, s := range starts {
			if s >= len(line) {
				continue
			}
			end := len(line)
			if j+1 < len(starts) && starts[j+1] < end {
				end = starts[j+1]
			}
			row[j] = strings.TrimSpace(line[s:end])
		}
		top.Processes = append(top.Processes, row)
	}
	return top
}

// Port is one line of `docker port`: "80/tcp -> 0.0.0.0:8080".
type Port struct {
	ContainerPort string `json:"container_port"`
	HostIP        string `json:"host_ip"`
	HostPort      string `json:"host_port"`
}

// ParsePort parses docker port output.
func ParsePort(b []byte) []Port {
	out := []Port{}
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		cport, host, ok := strings.Cut(line, " -> ")
		if !ok {
			// `docker port <c> <private>` prints only the host side.
			host = line
			cport = ""
		}
		p := Port{ContainerPort: strings.TrimSpace(cport)}
		if i := strings.LastIndex(host, ":"); i >= 0 {
			p.HostIP = strings.Trim(host[:i], "[]")
			p.HostPort = host[i+1:]
		} else {
			p.HostPort = host
		}
		out = append(out, p)
	}
	return out
}

// Change is one line of `docker diff`: kind A (added), C (changed), D
// (deleted) and the path.
type Change struct {
	Kind string `json:"kind"`
	Path string `json:"path"`
}

// ParseDiff parses docker diff output.
func ParseDiff(b []byte) []Change {
	out := []Change{}
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		kind, path, _ := strings.Cut(line, " ")
		out = append(out, Change{Kind: kind, Path: path})
	}
	return out
}
