package shadowing

import (
	"os/exec"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/dartfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/scriptfixture"
)

type methodCase struct {
	name   string
	path   string
	source string
	want   []int
}

func TestShadowing_MethodNames(t *testing.T) {
	t.Parallel()

	testCases := append(goMethodCases(), scriptMethodCases()...)
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var ctx *pass.Context
			if testCase.path == "foo.go" {
				ctx = goContext(t, testCase.source)
			} else {
				ctx = scriptfixture.Context(t, map[string]string{testCase.path: testCase.source})
			}
			got := make([]int, 0, len(testCase.want))
			for _, hit := range NewAnalyzer().Analyze(ctx) {
				got = append(got, hit.Line)
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("lines = %v, want %v", got, testCase.want)
			}
		})
	}
}

func goMethodCases() []methodCase {
	return []methodCase{
		{
			name: "go local named like its method",
			path: "foo.go",
			source: `package foo
type spec struct{}
func (held spec) text() string {
	text := "x"
	return text
}
`,
		},
		{
			name: "go local in a literal named like the enclosing method",
			path: "foo.go",
			source: `package foo
type spec struct{}
func (held spec) text() func() string {
	return func() string {
		text := "x"
		return text
	}
}
`,
		},
		{
			name: "go local named like its plain function still shadows it",
			path: "foo.go",
			source: `package foo
func text() string {
	text := "x"
	return text
}
`,
			want: []int{3},
		},
	}
}

func scriptMethodCases() []methodCase {
	return []methodCase{
		{
			name: "typescript local named like its method",
			path: "src/a.ts",
			source: `export class Spec {
  text() {
    const text = "x";
    return () => { const text = "y"; return text; };
  }
}
`,
			want: []int{4},
		},
		{
			name: "python local named like its method",
			path: "app/a.py",
			source: `class Spec:
    def text(self):
        text = "x"
        return text
`,
		},
	}
}

func TestShadowing_DartMethodNames(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("dart"); err != nil {
		t.Skip("dart is not installed")
	}
	const source = `class Spec {
  String text() {
    final text = 'x';
    return text;
  }
}
`
	ctx := dartfixture.Context(t, map[string]string{"lib/a.dart": source})
	if got := NewAnalyzer().Analyze(ctx); len(got) != 0 {
		t.Fatalf("findings = %+v, want none", got)
	}
}
