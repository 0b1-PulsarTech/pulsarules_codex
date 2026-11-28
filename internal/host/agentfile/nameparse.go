package agentfile

import (
	"bytes"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

func frontmatterName(content []byte) string {
	var front []byte
	inFront := false
	for raw := range bytes.SplitAfterSeq(content, []byte("\n")) {
		line := string(bytes.TrimRight(raw, "\r\n"))
		switch {
		case inFront && line == "---":
			return decodeName(front)
		case inFront:
			front = append(front, raw...)
		case len(front) == 0 && line == "---":
			inFront = true
		default:
			return ""
		}
	}
	return ""
}

func decodeName(front []byte) string {
	var doc struct {
		Name string `yaml:"name"`
	}
	if err := yaml.Unmarshal(front, &doc); err != nil {
		return ""
	}
	return doc.Name
}

func tomlName(content []byte) string {
	// Top-level keys only: a table header ends them, and a multi-line string hides its lines.
	multiline := ""
	for line := range strings.Lines(string(content)) {
		line = strings.TrimSpace(line)
		if multiline != "" {
			if strings.Count(line, multiline)%2 == 1 {
				multiline = ""
			}
			continue
		}
		if strings.HasPrefix(line, "[") {
			return ""
		}
		key, value, found := strings.Cut(line, "=")
		if !found {
			continue
		}
		value = strings.TrimSpace(value)
		if strings.TrimSpace(key) == "name" {
			return tomlString(value)
		}
		multiline = openedMultiline(value)
	}
	return ""
}

func openedMultiline(value string) string {
	for _, delimiter := range []string{`"""`, `'''`} {
		if strings.HasPrefix(value, delimiter) && strings.Count(value, delimiter)%2 == 1 {
			return delimiter
		}
	}
	return ""
}

func tomlString(value string) string {
	if literal, found := strings.CutPrefix(value, "'"); found {
		text, _, closed := strings.Cut(literal, "'")
		if closed {
			return text
		}
		return ""
	}
	if !strings.HasPrefix(value, `"`) {
		return ""
	}
	for end := 1; end < len(value); end++ {
		switch value[end] {
		case '\\':
			end++
		case '"':
			text, err := strconv.Unquote(value[:end+1])
			if err != nil {
				return value[1:end]
			}
			return text
		}
	}
	return ""
}
