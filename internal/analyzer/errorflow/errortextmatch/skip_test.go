package errortextmatch

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/dartfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
)

const (
	goCounted = "package acme\n\nimport \"strings\"\n\n" +
		"func run(err error) bool { return strings.Contains(err.Error(), \"not found\") }\n"
)

func TestSkipsTestSupportAndGenerated(t *testing.T) {
	t.Parallel()

	analyzePython := func(path string, generated bool) []finding.Finding {
		const pythonCounted = "def run(exc):\n    if str(exc) == \"not found\":\n        pass\n"
		ctx := langfixture.Context(t, map[string]string{path: pythonCounted})
		if generated {
			ctx.ChangedFiles[0].Generated = true
		}
		return NewAnalyzer().Analyze(ctx)
	}
	analyzeScript := func(path string, generated bool) []finding.Finding {
		const scriptCounted = "function run(error: any) {\n" +
			"  if (error.message === \"not found\") {}\n}\n"
		ctx := langfixture.Context(t, map[string]string{path: scriptCounted})
		if generated {
			ctx.ChangedFiles[0].Generated = true
		}
		return NewAnalyzer().Analyze(ctx)
	}
	analyzeDart := func(path string, generated bool) []finding.Finding {
		const dartCounted = "void run(dynamic error) {\n" +
			"  if (error.message == 'not found') {}\n}\n"
		ctx := dartfixture.Context(t, map[string]string{path: dartCounted})
		if generated {
			ctx.ChangedFiles[0].Generated = true
		}
		return NewAnalyzer().Analyze(ctx)
	}
	testCases := []struct {
		name string
		want int
		run  func() []finding.Finding
	}{
		{name: "go production control", want: 1, run: func() []finding.Finding {
			return analyzeGoAt(t, "pkg/acme.go", goCounted, false)
		}},
		{name: "python production control", want: 1, run: func() []finding.Finding {
			return analyzePython("app/a.py", false)
		}},
		{name: "script production control", want: 1, run: func() []finding.Finding {
			return analyzeScript("src/a.ts", false)
		}},
		{name: "dart production control", want: 1, run: func() []finding.Finding {
			return analyzeDart("lib/a.dart", false)
		}},
		{name: "go test file", run: func() []finding.Finding {
			return analyzeGoAt(t, "pkg/acme_test.go", goCounted, false)
		}},
		{name: "go test support", run: func() []finding.Finding {
			return analyzeGoAt(t, "pkg/testutil/acme.go", goCounted, false)
		}},
		{name: "go generated", run: func() []finding.Finding {
			return analyzeGoAt(t, "pkg/acme.go", goCounted, true)
		}},
		{name: "python test file", run: func() []finding.Finding {
			return analyzePython("tests/test_a.py", false)
		}},
		{name: "python test support", run: func() []finding.Finding {
			return analyzePython("app/testutil/a.py", false)
		}},
		{name: "python generated", run: func() []finding.Finding {
			return analyzePython("app/a.py", true)
		}},
		{name: "script test file", run: func() []finding.Finding {
			return analyzeScript("src/a.test.ts", false)
		}},
		{name: "script test support", run: func() []finding.Finding {
			return analyzeScript("src/testutil/a.ts", false)
		}},
		{name: "script generated", run: func() []finding.Finding {
			return analyzeScript("src/a.ts", true)
		}},
		{name: "dart test file", run: func() []finding.Finding {
			return analyzeDart("test/a_test.dart", false)
		}},
		{name: "dart test support", run: func() []finding.Finding {
			return analyzeDart("lib/testutil/a.dart", false)
		}},
		{name: "dart generated", run: func() []finding.Finding {
			return analyzeDart("lib/a.dart", true)
		}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if hits := testCase.run(); len(hits) != testCase.want {
				t.Fatalf("findings = %+v, want %d", hits, testCase.want)
			}
		})
	}
}
