package gosyntax

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestSummarizeFile_Caps(t *testing.T) {
	t.Parallel()

	const want = syntax.CapFunctions | syntax.CapParams | syntax.CapParamFlags | syntax.CapBlocks |
		syntax.CapElseBodyExit | syntax.CapNumbers | syntax.CapNames | syntax.CapDocs |
		syntax.CapImports | syntax.CapThrows | syntax.CapCalls | syntax.CapRefs | syntax.CapFields |
		syntax.CapResults | syntax.CapTestFuncs | syntax.CapClosures | syntax.CapFirstStatement |
		syntax.CapRest | syntax.CapNameRoles | syntax.CapTypeDerived |
		syntax.CapFingerprint | syntax.CapSends | syntax.CapConstants |
		syntax.CapShapes | syntax.CapTypeFlows | syntax.CapTypeEscapes |
		syntax.CapLifetimes | syntax.CapScopes | syntax.CapComparisons |
		syntax.CapHeader | syntax.CapDeferredCommits |
		syntax.CapErrorTexts |
		syntax.CapSettings | syntax.CapNilGuards | syntax.CapLockedCalls |
		syntax.CapHolds | syntax.CapTwins | syntax.CapEarlyUses
	testCases := []struct {
		name string
		body string
	}{
		{name: "file with functions", body: "package x\n\nfunc run(a int) {}\n"},
		{name: "file without functions", body: "package x\n\nvar _ = 1\n"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := summarizeSource(t, testCase.body, plainSource(), "example.com/app")
			if got.Caps != want {
				t.Fatalf("Caps = %v, want %v", got.Caps.Names(), want.Names())
			}
			if got.Front != "go/ast" {
				t.Fatalf("Front = %q, want go/ast", got.Front)
			}
		})
	}
}

func TestSummarizeFile_Closures(t *testing.T) {
	t.Parallel()

	got := summarizeSource(
		t,
		"package x\n\nfunc run() {\n\tfn := func() {}\n\tfn()\n}\n",
		plainSource(),
		"example.com/app",
	)
	if len(got.Closures) != 1 || got.Closures[0].Line != 4 || len(got.Functions) != 1 {
		t.Fatalf("Closures = %+v, Functions = %d", got.Closures, len(got.Functions))
	}
}
