package jsondoc

import "testing"

func TestRemoveListEntry(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		raw         string
		want        string
		wantRemoved bool
	}{
		{
			name:        "alone",
			raw:         `{"instructions": ["/h/p.md"]}`,
			want:        `{}`,
			wantRemoved: true,
		},
		{
			name:        "last of one line",
			raw:         `{"instructions": ["a.md", "/h/p.md"]}`,
			want:        `{"instructions": ["a.md"]}`,
			wantRemoved: true,
		},
		{
			name:        "first of one line",
			raw:         `{"instructions": ["/h/p.md", "a.md"]}`,
			want:        `{"instructions": ["a.md"]}`,
			wantRemoved: true,
		},
		{
			name:        "own line after a commented one",
			raw:         "{\"instructions\": [\n  \"a.md\", // mine\n  \"/h/p.md\"\n]}",
			want:        "{\"instructions\": [\n  \"a.md\" // mine\n]}",
			wantRemoved: true,
		},
		{
			name:        "trailing comma style",
			raw:         "{\"instructions\": [\r\n  \"a.md\",\r\n  \"/h/p.md\",\r\n]}",
			want:        "{\"instructions\": [\r\n  \"a.md\",\r\n]}",
			wantRemoved: true,
		},
		{
			name:        "own comment on our line stays",
			raw:         "{\"instructions\": [\n  \"/h/p.md\" // why\n]}",
			want:        "{\"instructions\": [\n   // why\n]}",
			wantRemoved: true,
		},
		{
			name:        "trailing comma on one line",
			raw:         `{"instructions": ["a.md", "/h/p.md",]}`,
			want:        `{"instructions": ["a.md",]}`,
			wantRemoved: true,
		},
		{
			name:        "the key stays when a comment of yours is in its list",
			raw:         "{\"instructions\": [ // why\n\"/h/p.md\"]}",
			want:        "{\"instructions\": [ // why\n]}",
			wantRemoved: true,
		},
		{name: "not listed", raw: `{"instructions": ["a.md"]}`, want: `{"instructions": ["a.md"]}`},
		{name: "no key", raw: `{}`, want: `{}`},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, removed, err := RemoveListEntry([]byte(testCase.raw), listKey, listEntry)
			if err != nil {
				t.Fatalf("RemoveListEntry: %v", err)
			}
			if string(got) != testCase.want || removed != testCase.wantRemoved {
				t.Errorf("RemoveListEntry = %q %t, want %q %t",
					got, removed, testCase.want, testCase.wantRemoved)
			}
		})
	}
}

func TestRemoveListEntry_RestoresTheBytes(t *testing.T) {
	t.Parallel()

	testCases := map[string]string{
		"empty file":              "",
		"empty object":            "{}",
		"empty object, newline":   "{}\n",
		"spaced object":           "{ }\n",
		"object over two lines":   "{\n}\n",
		"crlf object":             "{\r\n}\r\n",
		"comment only":            "// x\n",
		"block comment only":      "/* x */",
		"comment in the object":   "{\n  // x\n}\n",
		"comment beside brace":    "{ // x\n}\n",
		"block comment inside":    "{ /* x */ }\n",
		"one line":                "{\"a\": 1}",
		"one line, trailing":      "{\"a\": 1,}\n",
		"many lines":              "{\n  \"a\": 1,\n  \"b\": {}\n}\n",
		"many lines, trailing":    "{\n  \"a\": 1,\n}\n",
		"crlf":                    "{\r\n  \"a\": 1 // x\r\n}\r\n",
		"comment over two lines":  "{\n  \"a\": 1 /* x\n y */\n}\n",
		"brace on the last line":  "{\n  \"a\": 1}",
		"comment after the last":  "{\n  \"a\": 1\n  // z\n}\n",
		"byte order mark":         "\ufeff{\n\t\"a\": \"//x /* \\\" ,]}\"\n}\n",
		"empty list":              "{\"instructions\": []}\n",
		"spaced list":             "{\"instructions\": [ ]}\n",
		"list over two lines":     "{\n  \"instructions\": [\n  ]\n}\n",
		"comment in the list":     "{\n  \"instructions\": [\n    // y\n  ]\n}\n",
		"list, trailing comma":    "{\"instructions\": [\"a\",]}\n",
		"list, spaced":            "{\"instructions\": [ \"a\" ]}\n",
		"list on lines":           "{\n  \"instructions\": [\n    \"a\", // x\n  ],\n}\n",
		"list, comment two lines": "{\n  \"instructions\": [\n    \"a\" /* x\n y */\n  ]\n}\n",
	}
	for name, raw := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			added, err := AddListEntry([]byte(raw), listKey, listEntry)
			if err != nil {
				t.Fatalf("AddListEntry: %v", err)
			}
			if entries, _, listErr := ListEntries(added, listKey); listErr != nil ||
				len(entries) == 0 || entries[len(entries)-1] != listEntry {
				t.Fatalf("added %q lists %q (%v), want our entry last", added, entries, listErr)
			}
			got, _, err := RemoveListEntry(added, listKey, listEntry)
			if err != nil {
				t.Fatalf("RemoveListEntry: %v", err)
			}
			if string(got) != raw {
				t.Errorf("round trip through %q = %q, want %q", added, got, raw)
			}
		})
	}
}
