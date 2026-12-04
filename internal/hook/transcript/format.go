package transcript

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
)

type record struct {
	Type             string          `json:"type"`
	IsCompactSummary bool            `json:"isCompactSummary"`
	Message          json.RawMessage `json:"message"`
	Payload          json.RawMessage `json:"payload"`
}

func (col *collector) feed(line []byte) {
	var rec record
	if json.Unmarshal(line, &rec) != nil {
		return
	}
	if len(rec.Payload) > 0 {
		col.codex(rec)
		return
	}
	col.claude(rec)
}

func appendUnique(list []string, value string) []string {
	if value == "" || slices.Contains(list, value) {
		return list
	}
	return append(list, value)
}

func extensionOf(path string) string {
	return strings.ToLower(filepath.Ext(path))
}
