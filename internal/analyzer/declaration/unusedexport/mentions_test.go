package unusedexport

import (
	"maps"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

type mentionCase struct {
	name, path, content string
	wanted              map[string]bool
	want                mentions
}

func TestCountMentions(t *testing.T) {
	t.Parallel()

	large := strings.Repeat("value ", (1<<20)/6+1) + "Ghost"
	ghost := map[string]bool{"Ghost": true}
	wantedTwo := map[string]bool{"Ghost": true, "Other": true}
	empty := mentions{}
	one := mentions{"Ghost": 1}
	two := mentions{"Ghost": 2}
	both := mentions{"Ghost": 1, "Other": 1}
	testCases := []mentionCase{
		{"comment", "src/a.ts", "// Ghost\nexport const value = 1;\n", ghost, empty},
		{"directive", "a.go", "package a\n\n//go:linkname Ghost far.Other\n", ghost, one},
		{"export directive", "a.go", "package a\n\n//export Ghost\nfunc Ghost() {}\n", ghost, two},
		{"literal", "src/a.ts", "export const label = 'Ghost';\n", ghost, one},
		{"json", "data/a.json", "{\"name\": \"Ghost\"}\n", ghost, one},
		{"yaml comment", "conf/a.yaml", "name: Ghost\n# Ghost\n", ghost, one},
		{"syntax error", "src/a.ts", "export interface ??? Ghost\n", ghost, one},
		{"large file", "src/a.ts", large, ghost, empty},
		{"unknown extension", "docs/a.md", "Ghost\n", ghost, empty},
		{"whole words", "src/a.ts", "Ghostly Ghost_1 Ghost.Other wanted\n", wantedTwo, both},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mapFS := fstest.MapFS{
				testCase.path: &fstest.MapFile{Data: []byte(testCase.content)},
			}
			provider := source.NewFSProvider(mapFS, "", source.SkipSet{})
			got := countMentions(provider, testCase.wanted)
			if !maps.Equal(got, testCase.want) {
				t.Fatalf("countMentions = %v, want %v", got, testCase.want)
			}
		})
	}
}
