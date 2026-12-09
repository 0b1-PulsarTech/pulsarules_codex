package gosyntax

import (
	"slices"
	"testing"
)

func TestSummarizeSentinelCtor(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		body string
		want []string
	}{
		{
			name: "errors.New in a var",
			body: "package p\n\nimport \"errors\"\n\nvar ErrA = errors.New(\"a\")\n",
			want: []string{"ErrA=errors.New"},
		},
		{
			name: "aliased import",
			body: "package p\n\nimport e \"errors\"\n\nvar ErrA = e.New(\"a\")\n",
			want: []string{"ErrA=errors.New"},
		},
		{
			name: "multi-name var pairs each value",
			body: "package p\n\nimport \"errors\"\n\nvar ErrA, other = errors.New(\"a\"), 1\n",
			want: []string{"ErrA=errors.New", "other="},
		},
		{
			name: "const and other calls carry no ctor",
			body: "package p\n\nimport \"fmt\"\n\nvar ErrX = fmt.Errorf(\"x\")\n\nconst Lim = 1\n",
			want: []string{"ErrX=", "Lim="},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			file := summarizeVars(t, varCase{
				files: map[string]string{"pkg/a.go": testCase.body}, path: "pkg/a.go",
			})
			var got []string
			for _, decl := range file.Declarations {
				got = append(got, decl.Name+"="+decl.Ctor)
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("ctors = %q, want %q", got, testCase.want)
			}
		})
	}
}
