package unusedexport

import (
	"slices"
	"testing"
)

type exemptionCase struct {
	name  string
	files map[string]string
	want  []string
}

func runExemptionCases(t *testing.T, testCases []exemptionCase) {
	t.Helper()
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := spotsOf(t, fixtureSpec{files: testCase.files})
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("findings = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestAnalyze_FrameworkModules(t *testing.T) {
	t.Parallel()

	const load = "export function load() {}\n"
	runExemptionCases(t, []exemptionCase{
		{"route module", map[string]string{"src/routes/+page.server.ts": load}, nil},
		{
			"dart route module",
			map[string]string{"src/routes/+page.server.dart": "void load() {}\n"},
			nil,
		},
		{"server hooks", map[string]string{"web/src/hooks.server.ts": load}, nil},
		{"shared hooks", map[string]string{"src/hooks.js": load}, nil},
		{"param matcher", map[string]string{"src/params/hex.ts": load}, nil},
		{"hooks outside src", map[string]string{"lib/hooks.ts": load}, []string{"lib/hooks.ts:1"}},
		{
			"hooks folder",
			map[string]string{"src/hooks/index.ts": load},
			[]string{"src/hooks/index.ts:1"},
		},
		{
			"params outside src",
			map[string]string{"lib/params/hex.ts": load},
			[]string{"lib/params/hex.ts:1"},
		},
	})
}

func TestAnalyze_ReaderFacts(t *testing.T) {
	t.Parallel()

	runExemptionCases(t, []exemptionCase{
		{
			"nested python class",
			map[string]string{
				"mod.py": "class Form:\n    class Meta:\n        size = 1\n\n\nForm()\n",
			},
			nil,
		},
		{
			"default typescript export",
			map[string]string{"src/a.ts": "export default class Panel {}\n"},
			nil,
		},
		{
			"goverter interface",
			map[string]string{
				"in/a.go": "package in\n\n// goverter:converter\ntype Conv interface{ A() }\n",
			},
			nil,
		},
		{
			"goverter directive detached",
			map[string]string{
				"in/a.go": "package in\n\n// goverter:converter\n\ntype Conv interface{ A() }\n",
			},
			[]string{"in/a.go:5"},
		},
	})
}
