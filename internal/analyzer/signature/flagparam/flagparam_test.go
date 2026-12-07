package flagparam

import "testing"

func TestAnalyzeGo(t *testing.T) {
	t.Parallel()

	const goRender = "package pkg\n\nfunc Render(text string, compact bool) string {\n" +
		"\tif compact {\n\t\treturn text\n\t}\n\treturn text + \"\\n\"\n}\n"

	testCases := []spotCase{
		{
			name: "go branching bool with a literal caller",
			files: map[string]string{
				"pkg/a.go": goRender,
				"pkg/b.go": "package pkg\n\nfunc Use() string { return Render(\"x\", true) }\n",
			},
			want: []string{"pkg/a.go:3"},
		},
		{
			name: "go branching bool called only with variables",
			files: map[string]string{
				"pkg/a.go": goRender,
				"pkg/b.go": "package pkg\n\nfunc Use(on bool) string { return Render(\"x\", on) }\n",
			},
		},
		{
			name: "go branching bool called with a literal only from a test",
			files: map[string]string{
				"pkg/a.go":      goRender,
				"pkg/a_test.go": "package pkg\n\nfunc use() string { return Render(\"x\", true) }\n",
			},
		},
		{
			name: "go branching bool called with a literal at another arity",
			files: map[string]string{
				"pkg/a.go": goRender,
				"pkg/b.go": "package pkg\n\nfunc Use() string { return Render(\"x\", \"y\", true) }\n",
			},
		},
		{
			name: "go bool only passed through a call in the condition",
			files: map[string]string{
				"pkg/a.go": "package pkg\n\nfunc Signs(bool) bool { return true }\n\n" +
					"func Pick(on bool) int {\n\tif Signs(on) {\n\t\treturn 1\n\t}\n\treturn 0\n}\n",
				"pkg/b.go": "package pkg\n\nfunc Use() int { return Pick(true) }\n",
			},
		},
		{
			name: "go bool that is only stored or passed",
			files: map[string]string{
				"pkg/a.go": "package pkg\n\ntype Box struct{ on bool }\n\n" +
					"func New(on bool) Box { return Box{on: on} }\n\n" +
					"func (box *Box) SetOn(on bool) {\n\tif on != box.on {\n\t\tbox.on = on\n\t}\n}\n\n" +
					"func Wrap(on bool) Box { return New(on) }\n\n" +
					"func Use() Box { return Wrap(true) }\n",
			},
		},
	}
	runSpotCases(t, testCases)
}

func TestAnalyzeGoExempt(t *testing.T) {
	t.Parallel()

	testCases := []spotCase{
		{
			name: "go interface method implementation",
			files: map[string]string{
				"pkg/a.go": "package pkg\n\ntype Closer interface{ Close(force bool) error }\n",
				"pkg/b.go": "package pkg\n\ntype File struct{}\n\n" +
					"func (File) Close(force bool) error {\n\tif force {\n\t\treturn nil\n\t}\n\treturn nil\n}\n\n" +
					"func Use(file File) error { return file.Close(true) }\n",
			},
		},
		{
			name: "go func literal callback",
			files: map[string]string{
				"pkg/a.go": "package pkg\n\nfunc Each(visit func(bool)) { visit(true) }\n\n" +
					"var _ = Each(func(on bool) {\n\tif on {\n\t}\n})\n",
			},
		},
		{
			name: "go test file",
			files: map[string]string{
				"pkg/a_test.go": "package pkg\n\nfunc helper(on bool) {\n\tif on {\n\t}\n}\n\n" +
					"func use() { helper(true) }\n",
			},
		},
		{
			name: "go test support directory",
			files: map[string]string{
				"internal/testutil/a.go": "package testutil\n\nfunc Helper(on bool) {\n\tif on {\n\t}\n}\n\n" +
					"func use() { Helper(true) }\n",
			},
		},
	}
	runSpotCases(t, testCases)
}

func TestAnalyzeDart(t *testing.T) {
	t.Parallel()

	testCases := []spotCase{
		{
			name: "dart positional bool with a literal caller",
			files: map[string]string{
				"lib/a.dart": "String render(String text, bool compact) {\n" +
					"  if (compact) return text;\n  return '$text\\n';\n}\n\n" +
					"String named(String text, {required bool compact}) =>\n" +
					"    compact ? text : '$text\\n';\n\n" +
					"bool keep(bool on) => on;\n\n" +
					"void use() {\n  render('x', true);\n  named('x', compact: true);\n  keep(true);\n}\n",
			},
			want: []string{"lib/a.dart:1"},
		},
		{
			name: "dart positional bool called only with variables",
			files: map[string]string{
				"lib/a.dart": "String render(String text, bool compact) {\n" +
					"  if (compact) return text;\n  return '$text\\n';\n}\n\n" +
					"void use(bool on) {\n  render('x', on);\n}\n",
			},
		},
		{
			name: "dart constructor that stores, setter and override",
			files: map[string]string{
				"lib/a.dart": "abstract class Closer {\n  void close(bool force);\n}\n\n" +
					"class File implements Closer {\n  File(bool on) { stored = on; }\n  bool stored = false;\n" +
					"  int x = 0;\n  @override\n  void close(bool force) { if (force) { x = 2; } }\n" +
					"  set on(bool value) { if (value) { x = 3; } }\n}\n\n" +
					"void use(File file) {\n  file.close(true);\n  File(true);\n}\n",
			},
		},
	}
	runSpotCases(t, testCases)
}
