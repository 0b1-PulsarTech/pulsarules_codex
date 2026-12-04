package hook

import (
	"encoding/json"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/dialect"
)

func codexEditProject() steerFixture {
	files := goEditProject(hookcfg.Entry{}).files
	delete(files, ".mcp.json")
	files[".codex/config.toml"] = "[mcp_servers.nav]\ncommand = \"gopls\"\nargs = [\"mcp\"]\n"
	return steerFixture{files: files, dialect: dialect.Codex}
}

func patchInput(patch string) string {
	encoded, _ := json.Marshal(map[string]string{"command": patch})
	return string(encoded)
}

func TestPreEdit_SteersCodexApplyPatch(t *testing.T) {
	t.Parallel()

	rename := "*** Begin Patch\n*** Update File: main.go\n@@\n package main\n \n" +
		"-func Foo() int {\n+func Bar() int {\n \treturn 1\n*** End Patch\n"
	signature := "*** Begin Patch\n*** Update File: main.go\n@@\n" +
		"-func Compute(left int, right int) int {\n+func Compute(left int) int {\n" +
		" \treturn left + right\n*** End Patch\n"
	added := "*** Begin Patch\n*** Update File: main.go\n@@\n \treturn left + right\n }\n+\n" +
		"+func Extra() int {\n+\treturn 3\n+}\n*** End Patch\n"
	newFile := "*** Begin Patch\n*** Add File: other.go\n+package main\n+\n+func Foo() int {\n" +
		"+\treturn 1\n+}\n*** End Patch\n"
	malformed := "*** Begin Patch\n*** Update File: main.go\n@@\nnot a hunk line\n" +
		"-func Foo() int {\n+func Bar() int {\n*** End Patch\n"
	testCases := []editCase{
		{
			name: "a rename is denied once", fixture: codexEditProject(),
			steps: []editStep{
				{
					mode: "pre-edit", tool: "apply_patch", input: patchInput(rename), want: "deny",
					contains: []string{"mcp__nav__go_rename_symbol", "Foo", "Bar"},
				},
				{mode: "pre-edit", tool: "apply_patch", input: patchInput(rename), want: "none"},
			},
		},
		{
			name: "a signature change is denied", fixture: codexEditProject(),
			steps: []editStep{{
				mode: "pre-edit", tool: "apply_patch", input: patchInput(signature), want: "deny",
				contains: []string{"mcp__nav__go_symbol_references", "Compute"},
			}},
		},
		{
			name: "an added function passes", fixture: codexEditProject(),
			steps: []editStep{{
				mode: "pre-edit", tool: "apply_patch", input: patchInput(added), want: "none",
			}},
		},
		{
			name: "a new file is never a rename", fixture: codexEditProject(),
			steps: []editStep{{
				mode: "pre-edit", tool: "apply_patch", input: patchInput(newFile), want: "none",
			}},
		},
		{
			name: "a malformed patch passes", fixture: codexEditProject(),
			steps: []editStep{{
				mode: "pre-edit", tool: "apply_patch", input: patchInput(malformed), want: "none",
			}},
		},
	}
	runEditCases(t, testCases)
}
