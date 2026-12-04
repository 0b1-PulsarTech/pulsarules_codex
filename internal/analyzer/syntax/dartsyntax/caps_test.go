package dartsyntax

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestStamp(t *testing.T) {
	t.Parallel()

	const want = syntax.CapFunctions | syntax.CapParams | syntax.CapParamFlags | syntax.CapBlocks |
		syntax.CapElseAfterExit | syntax.CapElseBodyExit | syntax.CapNumbers | syntax.CapNames |
		syntax.CapDocs | syntax.CapImports | syntax.CapThrows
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
