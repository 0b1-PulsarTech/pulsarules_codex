package svelteout

import (
	"encoding/json"
	"strings"
)

type Diagnostic struct {
	Level   string
	Code    string
	File    string
	Line    int
	Message string
}

type record struct {
	Type     string `json:"type"`
	Filename string `json:"filename"`
	Start    struct {
		Line int `json:"line"`
	} `json:"start"`
	Message string          `json:"message"`
	Code    json.RawMessage `json:"code"`
}

func Decode(output []byte) []Diagnostic {
	var found []Diagnostic
	for line := range strings.Lines(string(output)) {
		_, payload, hasStamp := strings.Cut(line, " ")
		if !hasStamp || !strings.HasPrefix(payload, "{") {
			continue
		}
		var item record
		if json.Unmarshal([]byte(payload), &item) != nil {
			continue
		}
		found = append(found, Diagnostic{
			Level:   item.Type,
			Code:    strings.Trim(string(item.Code), `"`),
			File:    item.Filename,
			Line:    item.Start.Line + 1,
			Message: item.Message,
		})
	}
	return found
}
