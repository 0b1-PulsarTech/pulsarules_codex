package unusedexport

import (
	"maps"
	"slices"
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

func TestAnalyze_MentionSources(t *testing.T) {
	t.Parallel()

	const orphan = "package in\n\ntype Reply struct{}\n"
	const lone = "def lone():\n    return 1\n"
	flagged := []string{"in/a.go:3"}
	mention := func(file, content string) map[string]string {
		return map[string]string{"in/a.go": orphan, file: content}
	}
	fixed := []exemptionCase{
		{
			"swag annotation",
			mention("in/b.go", "package in\n\n// @Success 200 {object} in.Reply\n"),
			nil,
		},
		{"prose comment", mention("in/b.go", "package in\n\n// Reply is the answer\n"), flagged},
		{"makefile", mention("Makefile", "x:\n\tgen Reply\n"), nil},
		{"included makefile", mention("make/gen.mk", "x:\n\tgen Reply\n"), nil},
		{"launch script", mention("bin/server", "#!/usr/bin/env python3\nReply\n"), nil},
		{"text without shebang", mention("NOTES", "Reply\n"), flagged},
		{
			"oversized declaring file",
			map[string]string{"mod.py": lone + strings.Repeat("value = 1\n", 1<<17)},
			nil,
		},
	}
	extensions := []string{"html", "gohtml", "tmpl", "templ", "toml", "jsonc", "yml", "css", "scss"}
	testCases := slices.Grow(fixed, len(extensions))
	for _, ext := range extensions {
		testCases = append(testCases, exemptionCase{ext, mention("web/x."+ext, "x: Reply\n"), nil})
	}
	runExemptionCases(t, testCases)
}
