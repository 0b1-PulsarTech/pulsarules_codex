package dartsyntax

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestStampEntry(t *testing.T) {
	t.Parallel()

	topMain := []syntax.Function{{Name: "main", Kind: syntax.FuncFunction}}
	testCases := []struct {
		name      string
		path      string
		functions []syntax.Function
		want      bool
	}{
		{name: "bin script", path: "packages/acme/bin/serve.dart", want: true},
		{name: "library file", path: "packages/acme/lib/src/serve.dart", want: false},
		{name: "lib main file", path: "lib/main.dart", functions: topMain, want: true},
		{name: "top-level main anywhere", path: "lib/run.dart", functions: topMain, want: true},
		{
			name: "method named main",
			path: "lib/run.dart",
			functions: []syntax.Function{
				{Name: "main", Kind: syntax.FuncMethod},
				{Name: "main", Kind: syntax.FuncFunction, Nested: true},
			},
			want: false,
		},
		{
			name:      "main.dart without a main function",
			path:      "lib/main.dart",
			functions: []syntax.Function{{Name: "run", Kind: syntax.FuncFunction}},
			want:      false,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			files := map[string]*syntax.File{testCase.path: {Functions: testCase.functions}}
			stamp(files)
			if got := files[testCase.path].Entry; got != testCase.want {
				t.Fatalf("Entry = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestHelperEntry(t *testing.T) {
	t.Parallel()

	contents := map[string]string{
		"lib/main.dart":  "void main() {\n  runApp();\n}\nvoid runApp() {}\n",
		"lib/other.dart": "class A {\n  void main() {}\n}\n",
	}
	files := summarizeInline(t, contents)
	if file := files["lib/main.dart"]; file == nil || !file.Entry {
		t.Errorf("lib/main.dart = %+v, want Entry", file)
	}
	if file := files["lib/other.dart"]; file == nil || file.Entry {
		t.Errorf("lib/other.dart = %+v, want no Entry", file)
	}
}
