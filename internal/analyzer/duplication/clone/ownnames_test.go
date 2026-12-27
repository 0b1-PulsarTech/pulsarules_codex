package clone

import (
	"slices"
	"testing"
)

func TestAnalyze_OwnNamesAreNotCopies(t *testing.T) {
	t.Parallel()

	const newBody = "type Analyzer struct{ schema string }\n\n" +
		"func schema() string { return \"x\" }\n\n" +
		"func New() *Analyzer { return &Analyzer{schema: schema()} }\n"
	const constBody = "const DefaultLimit = 7\n\nfunc clamp(value int) int {\n" +
		"\tif value > DefaultLimit {\n\t\treturn DefaultLimit\n\t}\n\treturn value\n}\n"
	const shortHash = "func shortHash(hash string) string { const shortLen = 7; " +
		"return hash[:min(len(hash), shortLen)] }\n"
	const svelteState = "<script lang=\"ts\">\n  let element;\n  async function submit() {\n" +
		"    await tick();\n    element?.requestSubmit();\n    return;\n  }\n</script>\n"
	const dartBase = "const _base = 'root';\n" +
		"String joinPath(String path, String prefix) {\n" +
		"  final text = '$_base$path';\n  return prefix + text;\n}\n"
	testCases := []struct {
		name  string
		kind  fixtureKind
		files map[string]string
		want  []string
	}{
		{
			name:  "New uses its package names",
			kind:  fixtureGo,
			files: goCopiesOf(newBody, "aa", "bb", "cc"),
		},
		{
			name:  "top-level constant belongs to the package",
			kind:  fixtureGo,
			files: goCopiesOf(constBody, "aa", "bb", "cc"),
		},
		{
			name:  "shortHash local constant is not an own name",
			kind:  fixtureGo,
			files: goCopiesOf(shortHash, "aa", "bb"),
			want:  []string{"aa/aa.go:3", "bb/bb.go:3"},
		},
		{
			name: "Svelte component state is not a copy",
			kind: fixtureScript,
			files: repeatedFiles(
				[]string{"src/a.svelte", "src/b.svelte", "src/c.svelte"}, svelteState,
			),
		},
		{
			name:  "Dart interpolated own name is not a copy",
			kind:  fixtureDart,
			files: repeatedFiles([]string{"lib/a.dart", "lib/b.dart"}, dartBase),
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := spotsFor(t, testCase.kind, testCase.files)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("got %q, want %q", got, testCase.want)
			}
		})
	}
}
