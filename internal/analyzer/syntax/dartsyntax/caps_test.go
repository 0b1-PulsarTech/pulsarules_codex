package dartsyntax

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/dartsyntax/facts/calls"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/dartsyntax/facts/fingerprint"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/dartsyntax/facts/signatures"
)

func TestStamp(t *testing.T) {
	t.Parallel()

	const want = syntax.CapFunctions | syntax.CapParams | syntax.CapParamFlags | syntax.CapBlocks |
		syntax.CapElseAfterExit | syntax.CapElseBodyExit | syntax.CapNumbers | syntax.CapNames |
		syntax.CapDocs | syntax.CapImports | syntax.CapThrows | syntax.CapComparisons |
		syntax.CapDeclarations | syntax.CapNameRoles | syntax.CapTypeDerived | syntax.CapFields |
		syntax.CapScopes | syntax.CapConstants | syntax.CapShapes | syntax.CapTypeFlows |
		syntax.CapTypeEscapes | syntax.CapUnorderedLoops | syntax.CapErrorTexts | syntax.CapMarkup |
		syntax.CapSwallows | syntax.CapSettings | syntax.CapNilGuards | syntax.CapSelfPairs | syntax.CapHolds | syntax.CapTwins |
		calls.Caps | signatures.Caps | fingerprint.Caps
	files := map[string]*syntax.File{"lib/a.dart": {}, "lib/b.dart": {}}
	stamp(files)
	for path, file := range files {
		if file.Caps != want {
			t.Fatalf("%s Caps = %v, want %v", path, file.Caps.Names(), want.Names())
		}
		if file.Front != "dart-analyzer" {
			t.Fatalf("%s Front = %q, want dart-analyzer", path, file.Front)
		}
	}
}
