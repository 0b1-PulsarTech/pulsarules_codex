package hookset

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
)

type Extras map[string]json.RawMessage

func splitExtras(raw []byte, known ...string) (Extras, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return nil, fmt.Errorf("decode object: %w", err)
	}
	for _, key := range known {
		delete(fields, key)
	}
	if len(fields) == 0 {
		return nil, nil
	}
	return fields, nil
}

func joinExtras(known []byte, extras Extras) ([]byte, error) {
	if len(extras) == 0 {
		return known, nil
	}
	body := bytes.TrimSuffix(bytes.TrimSpace(known), []byte("}"))
	var out bytes.Buffer
	out.Write(body)
	for _, key := range slices.Sorted(maps.Keys(extras)) {
		name, err := json.Marshal(key)
		if err != nil {
			return nil, fmt.Errorf("marshal key %q: %w", key, err)
		}
		out.WriteByte(',')
		out.Write(name)
		out.WriteByte(':')
		out.Write(extras[key])
	}
	out.WriteByte('}')
	return out.Bytes(), nil
}
