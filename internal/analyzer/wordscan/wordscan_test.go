package wordscan

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func TestBlankWords(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		ext  string
		src  string
		want []string
	}{
		{
			name: "comment marker inside a literal stays",
			ext:  ".go",
			src:  `a := "**/x/**" // b`,
			want: []string{"a", "x"},
		},
		{
			name: "directive comment names are kept",
			ext:  ".go",
			src:  "//go:linkname local far.away",
			want: []string{"go", "linkname", "local", "far", "away"},
		},
		{
			name: "export comment names are kept",
			ext:  ".go",
			src:  "//export Foo\nfunc f() {}\n",
			want: []string{"export", "Foo", "func", "f"},
		},
		{
			name: "svelte markup comment is blanked",
			ext:  ".svelte",
			src:  "<p>{total}</p> <!-- old -->",
			want: []string{"p", "total", "p"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			comments := syntax.ScanComments(testCase.ext, []byte(testCase.src))
			got := Words(Blank(testCase.src, comments))
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("Words(Blank(%q)) = %q, want %q", testCase.src, got, testCase.want)
			}
		})
	}
}

func TestBlank(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		ext  string
		src  string
		want string
	}{
		{
			name: "line comment becomes spaces",
			ext:  ".go",
			src:  "x := 1 // note\n",
			want: "x := 1        \n",
		},
		{
			name: "block comment keeps its newline",
			ext:  ".go",
			src:  "/* one\n two */\nx",
			want: "      \n       \nx",
		},
		{
			name: "directive is untouched",
			ext:  ".go",
			src:  "//go:linkname local far.away\n",
			want: "//go:linkname local far.away\n",
		},
		{
			name: "export is untouched",
			ext:  ".go",
			src:  "//export Foo\n",
			want: "//export Foo\n",
		},
		{
			name: "empty input",
			ext:  ".go",
			src:  "",
			want: "",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			comments := syntax.ScanComments(testCase.ext, []byte(testCase.src))
			got := Blank(testCase.src, comments)
			if got != testCase.want {
				t.Fatalf("Blank(%q) = %q, want %q", testCase.src, got, testCase.want)
			}
		})
	}
}

func TestWords(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want []string
	}{
		{"literal body is scanned", `a := "**/x/**"`, []string{"a", "x"}},
		{"dollar and underscore names", "$foo_1 bar2 _baz", []string{"$foo_1", "bar2", "_baz"}},
		{"punctuation splits", "a.b(c)", []string{"a", "b", "c"}},
		{"empty text", "", nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := Words(testCase.text)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("Words(%q) = %q, want %q", testCase.text, got, testCase.want)
			}
		})
	}
}

func TestMeasure(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		text      string
		wantNames []string
		wantSize  int
	}{
		{
			name:      "conditional expression",
			text:      "raw is String && raw.isNotEmpty ? raw : null",
			wantNames: []string{"raw", "is", "String", "raw", "raw", "null"},
			wantSize:  7,
		},
		{
			name:      "call with literal and number",
			text:      `f("a b", 10)`,
			wantNames: []string{"f"},
			wantSize:  3,
		},
		{
			name: "whole declaration",
			text: "String? _text(Object? raw) => raw is String && " +
				"raw.isNotEmpty ? raw : null;",
			wantNames: []string{
				"String", "_text", "Object", "raw", "raw", "is", "String", "raw", "raw", "null",
			},
			wantSize: 11,
		},
		{
			name:      "single and backtick literals",
			text:      "f('x y', `a b`, \"c \\\" d\")",
			wantNames: []string{"f"},
			wantSize:  4,
		},
		{
			name:      "dot excludes only the member",
			text:      "a.b + c",
			wantNames: []string{"a", "c"},
			wantSize:  3,
		},
		{
			name:      "empty text",
			text:      "",
			wantNames: nil,
			wantSize:  0,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			names, size := Measure(language.Go, testCase.text)
			if !slices.Equal(names, testCase.wantNames) || size != testCase.wantSize {
				t.Fatalf(
					"Measure(%q) = %q, %d, want %q, %d",
					testCase.text,
					names,
					size,
					testCase.wantNames,
					testCase.wantSize,
				)
			}
		})
	}
}
