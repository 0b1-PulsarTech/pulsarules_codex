package tssyntax

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestSummarize_Caps(t *testing.T) {
	t.Parallel()

	const want = syntax.CapFunctions | syntax.CapParams | syntax.CapParamFlags | syntax.CapBlocks |
		syntax.CapElseAfterExit | syntax.CapElseBodyExit | syntax.CapNumbers | syntax.CapNames |
		syntax.CapDocs | syntax.CapImports | syntax.CapThrows | syntax.CapCalls | syntax.CapRefs |
		syntax.CapFingerprint | syntax.CapResults | syntax.CapTestFuncs | syntax.CapNameRoles |
		syntax.CapTypeDerived | syntax.CapFields | syntax.CapDeclarations |
		syntax.CapRest | syntax.CapClosures | syntax.CapFirstStatement |
		syntax.CapComparisons | syntax.CapScopes | syntax.CapConstants | syntax.CapShapes |
		syntax.CapTypeFlows | syntax.CapTypeEscapes | syntax.CapErrorTexts |
		syntax.CapMarkup |
		syntax.CapSwallows | syntax.CapSettings | syntax.CapNilGuards | syntax.CapSelfPairs |
		syntax.CapDeadStatements | syntax.CapHolds | syntax.CapTwins
	testCases := []struct {
		name string
		path string
		text string
	}{
		{name: "typescript", path: "src/a.ts", text: "export function run(a: number) {}\n"},
		{name: "javascript", path: "src/a.js", text: "function run(a) {}\n"},
		{
			name: "svelte script", path: "src/A.svelte",
			text: "<script lang=\"ts\">\n\tfunction run(a: number) {}\n</script>\n<p>hi</p>\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := summarizeText(t, syntax.Source{Path: testCase.path}, testCase.text)
			if got.Caps != want {
				t.Fatalf("Caps = %v, want %v", got.Caps.Names(), want.Names())
			}
			if got.Front != "typescript-go" {
				t.Fatalf("Front = %q, want typescript-go", got.Front)
			}
		})
	}
}
