package jsondoc

import (
	"bytes"
	"encoding/json"
)

func (doc *Document) Matches(raw []byte) bool {
	have, err := json.Marshal(doc.fields)
	if err != nil {
		return false
	}
	wantNorm, wantOK := normalize(raw)
	haveNorm, haveOK := normalize(have)
	return wantOK && haveOK && bytes.Equal(wantNorm, haveNorm)
}

func normalize(raw []byte) (normal []byte, ok bool) {
	var value map[string]any
	if err := json.Unmarshal(raw, &value); err != nil {
		return nil, false
	}
	out, err := json.Marshal(value)
	return out, err == nil
}
