package rustfacts

import (
	"slices"
	"strings"
	"testing"

	ts "github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars/rust"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func collect(t *testing.T, lines ...string) syntax.File {
	t.Helper()

	source := []byte(strings.Join(lines, "\n") + "\n")
	lang := rust.Language()
	tree, err := ts.NewParser(lang).ParseStrict(source)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	defer tree.Release()
	return Collect(tree.RootNode(), lang, source)
}

func names(file syntax.File) []string {
	got := make([]string, 0, len(file.Functions))
	for _, fn := range file.Functions {
		got = append(got, fn.Name)
	}
	return got
}

func TestCollect_Partial(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		lines     []string
		want      []syntax.Span
		wantNames []string
	}{
		{name: "clean file", lines: []string{"fn a() {}"}, wantNames: []string{"a"}},
		{
			name:      "broken item between two good ones",
			lines:     []string{"fn a() {}", "fn b(: {}", "fn c() {}"},
			want:      []syntax.Span{{Line: 2, EndLine: 2}},
			wantNames: []string{"a", "c"},
		},
		{
			name:      "where clause on a unit struct",
			lines:     []string{"struct T where String: Send + Sync;", "fn good() {}"},
			want:      []syntax.Span{{Line: 1, EndLine: 1}},
			wantNames: []string{"good"},
		},
		{
			name:  "broken code inside a test is still reported",
			lines: []string{"#[cfg(test)]", "mod tests {", "    fn b(: {}", "}"},
			want:  []syntax.Span{{Line: 3, EndLine: 3}},
		},
		{
			name:  "missing token",
			lines: []string{"fn a() { let x = 1 }"},
			want:  []syntax.Span{{Line: 1, EndLine: 1}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			file := collect(t, testCase.lines...)
			if !slices.Equal(file.Partial, testCase.want) {
				t.Errorf("Partial = %+v, want %+v", file.Partial, testCase.want)
			}
			got := names(file)
			for _, name := range testCase.wantNames {
				if !slices.Contains(got, name) {
					t.Errorf("functions = %v, want %q among them", got, name)
				}
			}
		})
	}
}

func TestCollect_SwallowedFunctions(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		lines []string
		want  int
	}{
		{name: "clean file", lines: []string{"fn a() {}"}},
		{name: "broken header", lines: []string{"fn a() {}", "fn b(: {}", "fn c() {}"}, want: 1},
		{
			name: "an unclosed brace loses the whole file",
			lines: []string{
				"fn a() {}", "fn b() {", "    if z {", "}", "fn c() {}", "mod m { fn d() {} }",
			},
			want: 4,
		},
		{
			name:  "a function type is not a function",
			lines: []string{"struct T where fn(u8): Send;", "fn good() {}"},
		},
		{
			name:  "broken test code was never going to be judged",
			lines: []string{"#[cfg(test)]", "mod tests {", "    fn b(: {}", "}"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			file := collect(t, testCase.lines...)
			if _, skipped := file.Trimmed(); skipped != testCase.want {
				t.Fatalf("skipped %d of %+v, want %d", skipped, file.Functions, testCase.want)
			}
		})
	}
}
