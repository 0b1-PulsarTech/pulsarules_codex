package identifier

import "testing"

func TestAnalyzePlainAssignmentSibling(t *testing.T) {
	t.Parallel()

	runScriptCases(t, []scriptCase{
		{
			name: "typescript assignment is a sibling", path: "src/a.ts",
			source: "let slot2 = 0;\nslot1 = 1;\nlet lone2 = 0;\n",
			want:   []string{`1 numbered name "slot2" suggests sequential naming`},
		},
		{
			name: "javascript member assignment is not a sibling", path: "src/a.js",
			source: "let slot2 = 0;\nbox.slot1 = 1;\n",
		},
		{
			name: "javascript compound assignment is not a sibling", path: "src/b.js",
			source: "let slot2 = 0;\nslot1 += 1;\n",
		},
	})
}
