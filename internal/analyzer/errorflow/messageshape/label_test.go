package messageshape

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/dartfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
)

func TestLabelPython(t *testing.T) {
	t.Parallel()

	testCases := []shapeCase{
		{name: "acronym label", call: `ValidationError("Acme Tools | API name is taken")`},
		{name: "lower label", call: `ValidationError("Acme Tools | name is taken")`},
		{
			name: "capital label",
			call: `ValidationError("Acme Tools | Invalid name")`, want: wantCapital,
		},
		{
			name: "label capital and period",
			call: `ValidationError("Acme Tools | Invalid name.")`, want: wantBoth,
		},
		{
			name: "label punctuation",
			call: `ValidationError("Acme Tools | name is taken.")`, want: wantPunctuation,
		},
		{
			name: "label interpolation",
			call: `ValidationError(f"Acme Tools | {name}")`,
		},
		{
			name: "label interpolation silence",
			call: `ValidationError(f"Acme Tools | {name} missing")`,
		},
		{
			name: "last separator acronym",
			call: `ValidationError("Acme Tools | API | name is taken")`,
		},
		{
			name: "last separator capital",
			call: `ValidationError("Acme Tools | API | Invalid name")`, want: wantCapital,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			source := "def run(name):\n    " + testCase.call + "\n"
			ctx := langfixture.Context(t, map[string]string{"app/a.py": source})
			hits := NewAnalyzer().Analyze(ctx)
			checkShape(t, hits, "app/a.py", 2, testCase.want)
		})
	}
}

func TestLabelScript(t *testing.T) {
	t.Parallel()

	testCases := []shapeCase{
		{
			name: "acronym label",
			call: `new ValidationError("Acme Tools | API name is taken")`,
		},
		{name: "lower label", call: `new ValidationError("Acme Tools | name is taken")`},
		{
			name: "capital label",
			call: `new ValidationError("Acme Tools | Invalid name")`, want: wantCapital,
		},
		{
			name: "label capital and period",
			call: `new ValidationError("Acme Tools | Invalid name.")`, want: wantBoth,
		},
		{
			name: "label punctuation",
			call: `new ValidationError("Acme Tools | name is taken.")`, want: wantPunctuation,
		},
		{
			name: "label interpolation",
			call: "new ValidationError(`Acme Tools | ${name}`)",
		},
		{
			name: "label interpolation silence",
			call: "new ValidationError(`Acme Tools | ${name} missing`)",
		},
		{
			name: "last separator acronym",
			call: `new ValidationError("Acme Tools | API | name is taken")`,
		},
		{
			name: "last separator capital",
			call: `new ValidationError("Acme Tools | API | Invalid name")`, want: wantCapital,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			for _, variant := range scriptVariants() {
				source := variant.prefix + testCase.call + variant.suffix
				ctx := langfixture.Context(t, map[string]string{variant.path: source})
				hits := NewAnalyzer().Analyze(ctx)
				checkShape(t, hits, variant.path, 2, testCase.want)
			}
		})
	}
}

func TestLabelDart(t *testing.T) {
	t.Parallel()

	testCases := []shapeCase{
		{name: "acronym label", call: `ValidationError("Acme Tools | API name is taken")`},
		{name: "lower label", call: `ValidationError("Acme Tools | name is taken")`},
		{
			name: "capital label",
			call: `ValidationError("Acme Tools | Invalid name")`, want: wantCapital,
		},
		{
			name: "label capital and period",
			call: `ValidationError("Acme Tools | Invalid name.")`, want: wantBoth,
		},
		{
			name: "label punctuation",
			call: `ValidationError("Acme Tools | name is taken.")`, want: wantPunctuation,
		},
		{name: "label interpolation", call: `ValidationError("Acme Tools | $name")`},
		{
			name: "label interpolation silence",
			call: `ValidationError("Acme Tools | $name missing")`,
		},
		{
			name: "last separator acronym",
			call: `ValidationError("Acme Tools | API | name is taken")`,
		},
		{
			name: "last separator capital",
			call: `ValidationError("Acme Tools | API | Invalid name")`, want: wantCapital,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			source := "void run(String name) {\n  final failed = " + testCase.call + ";\n}\n"
			ctx := dartfixture.Context(t, map[string]string{"lib/a.dart": source})
			hits := NewAnalyzer().Analyze(ctx)
			checkShape(t, hits, "lib/a.dart", 2, testCase.want)
		})
	}
}
