package hook

import (
	"encoding/json"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
)

const pySource = "def load_config(path):\n    return path\n"

type editStep struct {
	mode     string
	tool     string
	input    string
	want     string
	contains []string
	lacks    []string
}

type editCase struct {
	name    string
	fixture steerFixture
	steps   []editStep
}

func editInput(file, oldText, newText string) string {
	encoded, _ := json.Marshal(map[string]string{
		"file_path": file, "old_string": oldText, "new_string": newText,
	})
	return string(encoded)
}

func goEditProject(hooks hookcfg.Entry) steerFixture {
	files := goProject()
	files["main.go"] = "package main\n\nfunc Foo() int {\n\treturn 1\n}\n\n" +
		"func Compute(left int, right int) int {\n\treturn left + right\n}\n"
	return steerFixture{files: files, hooks: hooks}
}

func pyEditProject() steerFixture {
	files := map[string]string{
		"pyproject.toml": "[project]\nname = \"acme\"\n",
		"app/main.py":    pySource,
		".mcp.json":      `{"mcpServers":{"lsp":{"command":"agent-lsp"}}}`,
	}
	return steerFixture{files: files}
}

func runEditCases(t *testing.T, testCases []editCase) {
	t.Helper()
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ss := newSteerSession(t, testCase.fixture)
			for _, step := range testCase.steps {
				payload := steerPayload(ss.session, "", step.tool, step.input)
				ss.out.Reset()
				_ = ss.disp.Dispatch(step.mode, payload)
				assertSteer(t, steerCase{
					name: step.mode, want: step.want, contains: step.contains, lacks: step.lacks,
				}, ss.out.String())
			}
		})
	}
}

func TestPreEdit_BlocksRenamesAndUnlookedSignatures(t *testing.T) {
	t.Parallel()

	rename := editInput("main.go", "func Foo() int {", "func Bar() int {")
	signature := editInput("main.go",
		"func Compute(left int, right int) int {", "func Compute(left int) int {")
	refs := `{"symbol":"Compute","file":"main.go"}`
	testCases := []editCase{
		{
			name:    "a rename is denied once with the rename tool",
			fixture: goEditProject(hookcfg.Entry{}),
			steps: []editStep{
				{
					mode: "pre-edit", tool: "Edit", input: rename, want: "deny",
					contains: []string{"mcp__nav__go_rename_symbol", "Foo", "Bar"},
				},
				{mode: "pre-edit", tool: "Edit", input: rename, want: "none"},
			},
		},
		{
			name:    "a signature change without references is denied",
			fixture: goEditProject(hookcfg.Entry{}),
			steps: []editStep{{
				mode: "pre-edit", tool: "Edit", input: signature, want: "deny",
				contains: []string{"mcp__nav__go_symbol_references", "Compute"},
			}},
		},
		{
			name:    "a references lookup first lets the signature change pass",
			fixture: goEditProject(hookcfg.Entry{}),
			steps: []editStep{
				{
					mode:  "refs-mark",
					tool:  "mcp__nav__go_symbol_references",
					input: refs,
					want:  "none",
				},
				{mode: "pre-edit", tool: "Edit", input: signature, want: "none"},
			},
		},
		{
			name: "a plain body edit passes", fixture: goEditProject(hookcfg.Entry{}),
			steps: []editStep{{
				mode: "pre-edit", tool: "Edit", want: "none",
				input: editInput("main.go", "return 1", "return 2"),
			}},
		},
		{
			name: "misuse still denies a rename",
			fixture: goEditProject(hookcfg.Entry{
				Steering: hookcfg.Steering{Level: hookcfg.LevelMisuse},
			}),
			steps: []editStep{{mode: "pre-edit", tool: "Edit", input: rename, want: "deny"}},
		},
		{
			name: "off silences the rename check",
			fixture: goEditProject(hookcfg.Entry{
				Steering: hookcfg.Steering{Level: hookcfg.LevelOff},
			}),
			steps: []editStep{{mode: "pre-edit", tool: "Edit", input: rename, want: "none"}},
		},
		{
			name: "a python rename points to agent-lsp", fixture: pyEditProject(),
			steps: []editStep{
				{
					mode: "pre-edit",
					tool: "Edit",
					want: "deny",
					input: editInput(
						"app/main.py",
						"def load_config(path):",
						"def read_config(path):",
					),
					contains: []string{"mcp__lsp__rename_symbol"},
				},
			},
		},
	}
	runEditCases(t, testCases)
}

func TestCapability_DeniesOnlyWhatTheServerTableSays(t *testing.T) {
	t.Parallel()

	files := map[string]string{
		"package.json": "{}\n", "tsconfig.json": "{}\n", "src/app.ts": "export const a = 1;\n",
		"pyproject.toml": "[project]\nname = \"acme\"\n", "app/main.py": pySource,
		".mcp.json": `{"mcpServers":{"agent-lsp":{"command":"agent-lsp"}}}`,
	}
	tsDiagnostics := `{"file_path":"src/app.ts"}`
	testCases := []editCase{
		{
			name:    "typescript preview is denied with the command",
			fixture: steerFixture{files: files},
			steps: []editStep{{
				mode: "tool-calls", tool: "mcp__agent-lsp__preview_edit", input: tsDiagnostics,
				want: "deny", contains: []string{"tsgo --noEmit"},
			}},
		},
		{
			name: "typescript diagnostics are allowed", fixture: steerFixture{files: files},
			steps: []editStep{{
				mode: "tool-calls", tool: "mcp__agent-lsp__get_diagnostics",
				input: tsDiagnostics, want: "none",
			}},
		},
		{
			name: "python diagnostics are allowed", fixture: steerFixture{files: files},
			steps: []editStep{{
				mode: "tool-calls", tool: "mcp__agent-lsp__get_diagnostics",
				input: `{"file_path":"app/main.py"}`, want: "none",
			}},
		},
		{
			name: "python preview is allowed", fixture: steerFixture{files: files},
			steps: []editStep{{
				mode: "tool-calls", tool: "mcp__agent-lsp__preview_edit",
				input: `{"file_path":"app/main.py"}`, want: "none",
			}},
		},
		{
			name: "a tool the table does not name is allowed", fixture: steerFixture{files: files},
			steps: []editStep{
				{
					mode:  "tool-calls",
					tool:  "mcp__agent-lsp__find_symbol",
					input: tsDiagnostics,
					want:  "none",
				},
			},
		},
		{
			name: "misuse still denies",
			fixture: steerFixture{files: files, hooks: hookcfg.Entry{
				Steering: hookcfg.Steering{Level: hookcfg.LevelMisuse},
			}},
			steps: []editStep{
				{
					mode:  "tool-calls",
					tool:  "mcp__agent-lsp__preview_edit",
					input: tsDiagnostics,
					want:  "deny",
				},
			},
		},
		{
			name: "off silences the deny",
			fixture: steerFixture{files: files, hooks: hookcfg.Entry{
				Steering: hookcfg.Steering{Level: hookcfg.LevelOff},
			}},
			steps: []editStep{
				{
					mode:  "tool-calls",
					tool:  "mcp__agent-lsp__preview_edit",
					input: tsDiagnostics,
					want:  "none",
				},
			},
		},
	}
	runEditCases(t, testCases)
}

func TestPostEdit_NamesTheRealDiagnosticsTool(t *testing.T) {
	t.Parallel()

	testCases := []editCase{
		{
			name: "go names the gopls diagnostics tool", fixture: goEditProject(hookcfg.Entry{}),
			steps: []editStep{
				{
					mode: "post-edit", tool: "Edit", want: "context",
					input:    editInput("main.go", "return 1", "return 2"),
					contains: []string{"mcp__nav__go_diagnostics"},
				},
				{
					mode: "post-edit", tool: "Edit", want: "none",
					input: editInput("main.go", "return 2", "return 3"),
				},
			},
		},
		{
			name: "python names the agent-lsp diagnostics tool", fixture: pyEditProject(),
			steps: []editStep{{
				mode: "post-edit", tool: "Edit", want: "context",
				input:    editInput("app/main.py", "return path", "return path.strip()"),
				contains: []string{"mcp__lsp__get_diagnostics"},
			}},
		},
		{
			name: "off silences the reminder",
			fixture: goEditProject(hookcfg.Entry{
				Steering: hookcfg.Steering{Level: hookcfg.LevelOff},
			}),
			steps: []editStep{{
				mode: "post-edit", tool: "Edit", want: "none",
				input: editInput("main.go", "return 1", "return 2"),
			}},
		},
	}
	runEditCases(t, testCases)
}

func TestCapability_DeniesPositionlessSymbolToolsOnlyWhenSvelteIsWired(t *testing.T) {
	t.Parallel()

	project := func(args string) steerFixture {
		return steerFixture{files: map[string]string{
			"package.json": "{}\n", "src/App.svelte": "<script>let count = 0;</script>\n",
			".mcp.json": `{"mcpServers":{"lsp":{"command":"agent-lsp","args":[` + args + `]}}}`,
		}}
	}
	const (
		svelteArgs = `"svelte:svelte-ls,--stdio"`
		tsArgs     = `"typescript:tsgo,--lsp,--stdio"`
	)
	query := `{"query":"NewServer"}`
	testCases := []editCase{
		{
			name: "find_symbol is denied with svelte wired", fixture: project(svelteArgs),
			steps: []editStep{{
				mode: "tool-calls", tool: "mcp__lsp__find_symbol", input: query, want: "deny",
				contains: []string{"mcp__lsp__find_references", "position_pattern"},
			}},
		},
		{
			name: "go_to_symbol is denied with svelte wired", fixture: project(svelteArgs),
			steps: []editStep{{
				mode: "tool-calls", tool: "mcp__lsp__go_to_symbol", input: query, want: "deny",
			}},
		},
		{
			name: "find_symbol passes without svelte", fixture: project(tsArgs),
			steps: []editStep{{
				mode: "tool-calls", tool: "mcp__lsp__find_symbol", input: query, want: "none",
			}},
		},
	}
	runEditCases(t, testCases)
}

func TestPreEdit_RemindsAfterTheSpan(t *testing.T) {
	t.Parallel()

	rename := editInput("main.go", "func Foo() int {", "func Bar() int {")
	ss := newSteerSession(t, goEditProject(hookcfg.Entry{}))
	run := func() string {
		ss.out.Reset()
		_ = ss.disp.Dispatch("pre-edit", steerPayload(ss.session, "", "Edit", rename))
		return ss.out.String()
	}
	assertSteer(t, steerCase{want: "deny"}, run())
	assertSteer(t, steerCase{want: "none"}, run())
	ss.ageReminders()
	assertSteer(t, steerCase{
		want: "context", contains: []string{"mcp__nav__go_rename_symbol", "Reminder"},
	}, run())
}
