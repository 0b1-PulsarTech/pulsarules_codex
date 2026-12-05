package list

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestWriteList_AnalyzersJSON_One(t *testing.T) {
	t.Parallel()

	var out strings.Builder
	err := writeList(&out, request{
		kind: "analyzers", format: "json", src: fakeSources(), operands: []string{"file-size"},
	})
	if err != nil {
		t.Fatalf("writeList: %v", err)
	}
	want := `{
  "id": "file-size",
  "group": "Layout analyzers",
  "scope": "commit",
  "rule": "source-files",
  "severity": "error",
  "summary": "Caps the lines of a file.",
  "languages": [
    "go",
    "dart"
  ],
  "internal": false,
  "params": [
    {
      "name": "max_lines",
      "kind": "int",
      "default": "300",
      "doc": "line cap",
      "per_path": true,
      "presets": {
        "strict": "180"
      }
    },
    {
      "name": "ignore",
      "kind": "globs",
      "default": "",
      "doc": "skipped paths",
      "per_path": false,
      "presets": {}
    }
  ]
}
`
	if out.String() != want {
		t.Errorf("json = %s, want %s", out.String(), want)
	}
}

func TestWriteList_AnalyzersJSON_All(t *testing.T) {
	t.Parallel()

	var out strings.Builder
	err := writeList(&out, request{kind: "analyzers", format: "json", src: fakeSources()})
	if err != nil {
		t.Fatalf("writeList: %v", err)
	}
	var listed []analyzerJSON
	if err = json.Unmarshal([]byte(out.String()), &listed); err != nil {
		t.Fatalf("decode %q: %v", out.String(), err)
	}
	if len(listed) != 2 || listed[0].ID != "file-size" || listed[1].ID != "branch-name" {
		t.Fatalf("listed = %+v", listed)
	}
	if !strings.Contains(out.String(), `"params": []`) ||
		!strings.Contains(out.String(), `"languages": []`) {
		t.Errorf("empty slices must encode as [], got %s", out.String())
	}
}
