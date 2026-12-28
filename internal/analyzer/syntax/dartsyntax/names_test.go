package dartsyntax

import (
	"maps"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestNames_ExtensionIsImplicit(t *testing.T) {
	t.Parallel()

	const source = `class Orphan {}
class EntryTypeMarker {}
extension ContactJson on Contact {
  String get json => '';
}
@pragma('vm:entry-point')
void entryPoint() {}
@pragma('vm:entry-point')
class EntryType {}
`
	file := summarizeInline(t, map[string]string{"lib/a.dart": source})["lib/a.dart"]
	testCases := []struct {
		name     string
		target   string
		kind     syntax.NameKind
		implicit bool
	}{
		{name: "plain class", target: "Orphan", kind: syntax.NameType, implicit: false},
		{
			name: "named extension", target: "ContactJson", kind: syntax.NameType,
			implicit: true,
		},
		{
			name: "entry point function", target: "entryPoint", kind: syntax.NameFunction,
			implicit: true,
		},
		{
			name: "entry point class", target: "EntryType", kind: syntax.NameType, implicit: true,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			found := false
			for _, name := range file.Names {
				if name.Name != testCase.target || name.Kind != testCase.kind {
					continue
				}
				found = true
				if name.Implicit != testCase.implicit {
					t.Fatalf("%s Implicit = %v, want %v", testCase.target,
						name.Implicit, testCase.implicit)
				}
			}
			if !found {
				t.Fatalf("name %q not collected: %+v", testCase.target, file.Names)
			}
		})
	}
}

func TestNames_AliasTargets(t *testing.T) {
	t.Parallel()

	const source = "typedef Rows = List<Map<String, Object?>>;\ntypedef Pair = (int, String);\nclass Order {}\n"
	got := map[string]string{}
	for _, name := range summarizeInline(t, map[string]string{"lib/a.dart": source})["lib/a.dart"].Names {
		got[name.Name] = name.Target
	}
	want := map[string]string{"Rows": "List<Map<String, Object?>>", "Pair": "", "Order": ""}
	if !maps.Equal(got, want) {
		t.Fatalf("targets = %v, want %v", got, want)
	}
}
