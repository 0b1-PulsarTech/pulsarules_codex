package lexcomments

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
)

func TestDialectOf(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		lang language.ID
		want lexer.Dialect
	}{
		{language.Go, lexer.DialectGo},
		{language.Python, lexer.DialectPython},
		{language.TypeScript, lexer.DialectTS},
		{language.JavaScript, lexer.DialectTS},
		{language.Dart, lexer.DialectTS},
	}
	for _, testCase := range testCases {
		if got := DialectOf(testCase.lang); got != testCase.want {
			t.Errorf("DialectOf(%s) = %s, want %s", testCase.lang, got, testCase.want)
		}
	}
}

func TestGroups(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		comments []syntax.Comment
		want     []int
	}{
		{name: "none"},
		{
			name: "own lines join across the next line",
			comments: []syntax.Comment{
				{Line: 1, EndLine: 1, Own: true},
				{Line: 2, EndLine: 2, Own: true},
				{Line: 4, EndLine: 4, Own: true},
			},
			want: []int{2, 1},
		},
		{
			name: "trailing comment joins only on its own line",
			comments: []syntax.Comment{
				{Line: 1, EndLine: 1}, {Line: 2, EndLine: 2, Own: true},
			},
			want: []int{1, 1},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var got []int
			for _, group := range Groups(testCase.comments) {
				got = append(got, len(group))
			}
			if len(got) != len(testCase.want) {
				t.Fatalf("groups = %v, want %v", got, testCase.want)
			}
			for idx := range got {
				if got[idx] != testCase.want[idx] {
					t.Fatalf("groups = %v, want %v", got, testCase.want)
				}
			}
		})
	}
}

func TestGroup_Inside(t *testing.T) {
	t.Parallel()

	fn := syntax.Function{Line: 3, BodyStart: 3, BodyEnd: 8}
	testCases := []struct {
		name  string
		group Group
		want  bool
	}{
		{name: "after the brace line", group: Group{{Line: 4, EndLine: 5, Own: true}}, want: true},
		{name: "trailing on the brace line", group: Group{{Line: 3, EndLine: 3}}, want: true},
		{name: "own on the brace line", group: Group{{Line: 3, EndLine: 3, Own: true}}},
		{
			name:  "own on the closing line",
			group: Group{{Line: 8, EndLine: 8, Own: true}},
			want:  true,
		},
		{name: "trailing on the closing line", group: Group{{Line: 8, EndLine: 8}}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := testCase.group.Inside(fn); got != testCase.want {
				t.Fatalf("Inside = %v, want %v", got, testCase.want)
			}
		})
	}
}

type classes struct {
	directive, simplification, output bool
	prose                             int
}

func TestGroup_Classify(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		group Group
		want  classes
	}{
		{name: "prose", group: Group{{Text: "// why\n// more"}}, want: classes{prose: 2}},
		{
			name: "directive", group: Group{{Text: "//nolint:x // why"}},
			want: classes{directive: true},
		},
		{
			name: "simplification", group: Group{{Text: "// simplification: ceiling"}},
			want: classes{simplification: true, prose: 1},
		},
		{name: "output", group: Group{{Text: "// Output:"}}, want: classes{output: true, prose: 1}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := classes{
				directive:      testCase.group.IsDirective(lexer.DialectGo),
				simplification: testCase.group.IsSimplification(),
				output:         testCase.group.IsOutput(),
				prose:          testCase.group.ProseLines(lexer.DialectGo),
			}
			if got != testCase.want {
				t.Fatalf("classes = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
