package messageshape

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/dartfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
)

func TestProperNamesPython(t *testing.T) {
	t.Parallel()

	for _, testCase := range properNameCases("") {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			source := "def run(name):\n    " + testCase.call + "\n"
			ctx := withParams(
				langfixture.Context(t, map[string]string{"app/a.py": source}), testCase.params,
			)
			hits := NewAnalyzer().Analyze(ctx)
			checkShape(t, hits, "app/a.py", 2, testCase.want)
		})
	}
}

func TestProperNamesScript(t *testing.T) {
	t.Parallel()

	for _, testCase := range properNameCases("new ") {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			for _, variant := range scriptVariants() {
				source := variant.prefix + testCase.call + variant.suffix
				ctx := withParams(
					langfixture.Context(
						t,
						map[string]string{variant.path: source},
					),
					testCase.params,
				)
				hits := NewAnalyzer().Analyze(ctx)
				checkShape(t, hits, variant.path, 2, testCase.want)
			}
		})
	}
}

func TestProperNamesDart(t *testing.T) {
	t.Parallel()

	for _, testCase := range properNameCases("") {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			source := "void run(String name) {\n  final failed = " + testCase.call + ";\n}\n"
			ctx := withParams(
				dartfixture.Context(t, map[string]string{"lib/a.dart": source}), testCase.params,
			)
			hits := NewAnalyzer().Analyze(ctx)
			checkShape(t, hits, "lib/a.dart", 2, testCase.want)
		})
	}
}
