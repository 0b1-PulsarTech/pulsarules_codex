package samesides

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/dartfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
)

func TestSkipsTestSupportAndGenerated(t *testing.T) {
	t.Parallel()

	analyzePython := func(t *testing.T, path string, generated bool) []finding.Finding {
		t.Helper()
		const pythonCounted = "def run(user):\n    if user.id == user.id:\n        pass\n"
		ctx := langfixture.Context(t, map[string]string{path: pythonCounted})
		if generated {
			ctx.ChangedFiles[0].Generated = true
		}
		return NewAnalyzer().Analyze(ctx)
	}
	analyzeScript := func(t *testing.T, path string, generated bool) []finding.Finding {
		t.Helper()
		const scriptCounted = "function run(user: any) {\n" +
			"  if (user.id === user.id) {}\n}\n"
		ctx := langfixture.Context(t, map[string]string{path: scriptCounted})
		if generated {
			ctx.ChangedFiles[0].Generated = true
		}
		return NewAnalyzer().Analyze(ctx)
	}
	analyzeDart := func(t *testing.T, path string, generated bool) []finding.Finding {
		t.Helper()
		const dartCounted = "bool run(dynamic user) => user.id == user.id;\n"
		ctx := dartfixture.Context(t, map[string]string{path: dartCounted})
		if generated {
			ctx.ChangedFiles[0].Generated = true
		}
		return NewAnalyzer().Analyze(ctx)
	}
	analyzeGo := func(t *testing.T, path string, generated bool) []finding.Finding {
		t.Helper()
		const goCounted = "package acme\n\ntype User struct{ ID int }\n\n" +
			"func run(user User) bool { return user.ID == user.ID }\n"
		ctx := langfixture.Context(t, map[string]string{path: goCounted})
		if generated {
			ctx.ChangedFiles[0].Generated = true
		}
		return NewAnalyzer().Analyze(ctx)
	}
	testCases := []struct {
		name      string
		analyze   func(t *testing.T, path string, generated bool) []finding.Finding
		path      string
		generated bool
		want      int
	}{
		{name: "go production control", analyze: analyzeGo, path: "pkg/acme.go", want: 0},
		{name: "python production control", analyze: analyzePython, path: "app/a.py", want: 1},
		{name: "script production control", analyze: analyzeScript, path: "src/a.ts", want: 1},
		{name: "dart production control", analyze: analyzeDart, path: "lib/a.dart", want: 1},
		{name: "go test file", analyze: analyzeGo, path: "pkg/acme_test.go"},
		{name: "go test support", analyze: analyzeGo, path: "pkg/testutil/acme.go"},
		{name: "go generated", analyze: analyzeGo, path: "pkg/acme.go", generated: true},
		{name: "python test file", analyze: analyzePython, path: "tests/test_a.py"},
		{name: "python test support", analyze: analyzePython, path: "app/testutil/a.py"},
		{name: "python generated", analyze: analyzePython, path: "app/a.py", generated: true},
		{name: "script test file", analyze: analyzeScript, path: "src/a.test.ts"},
		{name: "script test support", analyze: analyzeScript, path: "src/testutil/a.ts"},
		{name: "script generated", analyze: analyzeScript, path: "src/a.ts", generated: true},
		{name: "dart test file", analyze: analyzeDart, path: "test/a_test.dart"},
		{name: "dart test support", analyze: analyzeDart, path: "lib/testutil/a.dart"},
		{name: "dart generated", analyze: analyzeDart, path: "lib/a.dart", generated: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			hits := testCase.analyze(t, testCase.path, testCase.generated)
			if len(hits) != testCase.want {
				t.Fatalf("findings = %+v, want %d", hits, testCase.want)
			}
		})
	}
}
