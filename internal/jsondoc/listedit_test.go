package jsondoc

import (
	"errors"
	"slices"
	"testing"
)

const (
	listKey   = "instructions"
	listEntry = "/h/p.md"
)

func TestAddListEntry(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		raw  string
		want string
	}{
		{name: "empty file object", raw: "{}\n", want: "{\"instructions\": [\"/h/p.md\"]}\n"},
		{
			name: "no key, multiline, comments and order kept",
			raw:  "// mine\n{\n\t\"b\": 1, // one\n\t\"a\": 2 // two\n}\n",
			want: "// mine\n{\n\t\"b\": 1, // one\n\t\"a\": 2, // two\n\t\"instructions\": [\"/h/p.md\"]\n}\n",
		},
		{name: "no key, one line", raw: `{"a":1}`, want: `{"a":1, "instructions": ["/h/p.md"]}`},
		{
			name: "empty list",
			raw:  `{"instructions": [], "z": {}}`,
			want: `{"instructions": [ "/h/p.md"], "z": {}}`,
		},
		{
			name: "empty list holding a comment",
			raw:  "{\"instructions\": [ // none yet\n]}",
			want: "{\"instructions\": [ \"/h/p.md\" // none yet\n]}",
		},
		{
			name: "one line list",
			raw:  `{"instructions": ["a.md"]}`,
			want: `{"instructions": ["a.md", "/h/p.md"]}`,
		},
		{
			name: "multiline list with a trailing comment",
			raw:  "{\n  \"instructions\": [\n    \"a.md\" /* mine */ // too\n  ]\n}\n",
			want: "{\n  \"instructions\": [\n    \"a.md\", /* mine */ // too\n    \"/h/p.md\"\n  ]\n}\n",
		},
		{
			name: "trailing commas stay the style",
			raw:  "{\n  \"instructions\": [\n    \"a.md\",\n  ],\n}\n",
			want: "{\n  \"instructions\": [\n    \"a.md\",\n    \"/h/p.md\",\n  ],\n}\n",
		},
		{
			name: "crlf and a byte order mark",
			raw:  "\ufeff{\r\n  \"instructions\": [\r\n    \"a.md\"\r\n  ]\r\n}",
			want: "\ufeff{\r\n  \"instructions\": [\r\n    \"a.md\",\r\n    \"/h/p.md\"\r\n  ]\r\n}",
		},
		{
			name: "a comment that runs over two lines",
			raw:  "{\n  \"a\": 1 /* x\n y */\n}\n",
			want: "{\n  \"a\": 1, /* x\n y */\n  \"instructions\": [\"/h/p.md\"]\n}\n",
		},
		{
			name: "already listed",
			raw:  `{"instructions": ["\/h/p.md"]}`,
			want: `{"instructions": ["\/h/p.md"]}`,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, err := AddListEntry([]byte(testCase.raw), listKey, listEntry)
			if err != nil {
				t.Fatalf("AddListEntry: %v", err)
			}
			if string(got) != testCase.want {
				t.Errorf("AddListEntry = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestListEntries(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		raw     string
		want    []string
		wantKey bool
		wantErr error
	}{
		{
			name:    "strings",
			raw:     "{/*x*/\"instructions\":[\"a\",\"b\",],}",
			want:    []string{"a", "b"},
			wantKey: true,
		},
		{name: "no key", raw: `{"a": [1, -2.5e3, true, null, {"b": "}"}]}`},
		{name: "blank", raw: " \n"},
		{name: "not a list", raw: `{"instructions": "a"}`, wantErr: ErrUnparseable},
		{name: "not only strings", raw: `{"instructions": [1]}`, wantErr: ErrUnparseable},
		{name: "twice", raw: `{"instructions": [], "instructions": []}`, wantErr: ErrUnparseable},
		{name: "not an object", raw: `[]`, wantErr: ErrUnparseable},
		{name: "unclosed", raw: `{"a": 1`, wantErr: ErrUnparseable},
		{name: "unclosed comment", raw: `{} /* x`, wantErr: ErrUnparseable},
		{name: "only a comment with no line after it", raw: "// x", wantErr: ErrUnparseable},
		{name: "unclosed string", raw: `{"a`, wantErr: ErrUnparseable},
		{name: "missing comma", raw: `{"a":1 "b":2}`, wantErr: ErrUnparseable},
		{name: "lone comma", raw: `{,}`, wantErr: ErrUnparseable},
		{name: "bare word", raw: `{"a": yes}`, wantErr: ErrUnparseable},
		{name: "text after", raw: `{} x`, wantErr: ErrUnparseable},
		{name: "bare key", raw: `{a: 1}`, wantErr: ErrUnparseable},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, hasKey, err := ListEntries([]byte(testCase.raw), listKey)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("err = %v, want %v", err, testCase.wantErr)
			}
			if !slices.Equal(got, testCase.want) || hasKey != testCase.wantKey {
				t.Errorf(
					"ListEntries = %q %t, want %q %t",
					got,
					hasKey,
					testCase.want,
					testCase.wantKey,
				)
			}
		})
	}
}
