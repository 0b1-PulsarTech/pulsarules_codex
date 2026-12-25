package flagparam

import "testing"

func TestAnalyzeTypeScript(t *testing.T) {
	t.Parallel()

	testCases := []spotCase{
		{
			name: "typescript branching bool with literal callers, bound arrow and plain bool",
			files: map[string]string{
				"src/a.ts": "export function render(text: string, compact: boolean) {\n" +
					"  if (compact) { return text; }\n  return text + '\\n';\n}\n" +
					"export const pick = (on: boolean) => (on ? 1 : 2);\n" +
					"export function choose(on: boolean) { return on ? 1 : 2; }\n" +
					"export function keep(on: boolean) { return { on }; }\n",
				"src/b.ts": "render('x', true);\npick(true);\nchoose(false);\nkeep(true);\n",
			},
			want: []string{"src/a.ts:1", "src/a.ts:6"},
		},
		{
			name: "typescript branching bool called only with variables",
			files: map[string]string{
				"src/a.ts": "export function render(text: string, compact: boolean) {\n" +
					"  if (compact) { return text; }\n  return text;\n}\n",
				"src/b.ts": "export const go = (on: boolean) => render('x', on);\n",
			},
		},
		{
			name: "typescript constructor that stores, setter and override",
			files: map[string]string{
				"src/a.ts": "export class Box extends Base {\n" +
					"  constructor(on: boolean) { super(); this.on = on; }\n" +
					"  setOn(on: boolean) { if (on) { this.x = 1; } }\n" +
					"  override run(on: boolean) { if (on) { this.x = 2; } }\n  x = 0;\n  on = false;\n}\n",
				"src/b.ts": "const box = new Box(true);\nbox.setOn(true);\nbox.run(true);\n",
			},
		},
		{
			name: "typescript interface method implementation",
			files: map[string]string{
				"src/a.ts": "export interface Closer { close(force: boolean): void }\n" +
					"export class File implements Closer {\n" +
					"  close(force: boolean) { if (force) { return; } }\n}\n",
				"src/b.ts": "new File().close(true);\n",
			},
		},
	}
	runSpotCases(t, testCases)
}

func TestAnalyzePython(t *testing.T) {
	t.Parallel()

	testCases := []spotCase{
		{
			name: "python branching bool with a literal caller, keyword-only bool and plain bool",
			files: map[string]string{
				"pkg/a.py": "def render(text: str, compact: bool) -> str:\n" +
					"    if compact:\n        return text\n    return text + '\\n'\n\n\n" +
					"def named(text: str, *, compact: bool) -> str:\n" +
					"    return text if compact else text + '\\n'\n\n\n" +
					"def keep(on: bool):\n    return on\n",
				"pkg/b.py": "render('x', True)\nnamed('x', compact=True)\nkeep(True)\n",
			},
			want: []string{"pkg/a.py:1"},
		},
		{
			name: "python named only parameters still count towards the matched signature",
			files: map[string]string{
				"pkg/a.py": "def render(compact: bool, *, sep: str):\n" +
					"    if compact:\n        return sep\n    return ''\n",
				"pkg/b.py": "render(True, sep='x')\n",
			},
		},
		{
			name: "python branching method with a literal caller",
			files: map[string]string{
				"pkg/a.py": "class Box:\n    def run(self, on: bool):\n        if on:\n            pass\n",
				"pkg/b.py": "box = Box()\nbox.run(False)\n",
			},
			want: []string{"pkg/a.py:2"},
		},
		{
			name: "python branching bool called only with variables",
			files: map[string]string{
				"pkg/a.py": "def render(text: str, compact: bool) -> str:\n    if compact:\n        return text\n    return text\n",
				"pkg/b.py": "def go(on):\n    return render('x', on)\n",
			},
		},
		{
			name: "python constructor that stores, override and test file",
			files: map[string]string{
				"pkg/a.py": "class Box(Base):\n    def __init__(self, on: bool):\n        self.on = on\n\n" +
					"    @override\n    def run(self, on: bool):\n        if on:\n            pass\n",
				"pkg/b.py":      "Box(True).run(True)\n",
				"pkg/a_test.py": "def helper(on: bool):\n    if on:\n        pass\n\n\nhelper(True)\n",
			},
		},
	}
	runSpotCases(t, testCases)
}
