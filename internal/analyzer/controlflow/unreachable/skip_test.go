package unreachable

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
)

func TestAnalyzeSkipsGenerated(t *testing.T) {
	t.Parallel()

	const (
		scriptSource = "function run() {\n  return 1;\n  log();\n}\n"
		pythonSource = "def run():\n    return 1\n    log()\n"
		svelteSource = "<script>\n  function run() {\n    return 1;\n    log();\n  }\n</script>\n"
	)
	testCases := []struct {
		name   string
		path   string
		source string
	}{
		{name: "typescript", path: "src/a.ts", source: scriptSource},
		{name: "javascript", path: "src/a.js", source: scriptSource},
		{name: "python", path: "app/a.py", source: pythonSource},
		{name: "svelte", path: "src/A.svelte", source: svelteSource},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := langfixture.Context(t, map[string]string{testCase.path: testCase.source})
			ctx.ChangedFiles[0].Generated = true
			hits := NewAnalyzer().Analyze(ctx)
			if len(hits) != 0 {
				t.Fatalf("findings = %+v, want none for generated file", hits)
			}
		})
	}
}

func TestAnalyzeJudgesTestFiles(t *testing.T) {
	t.Parallel()

	const scriptSource = "function run() {\n  return 1;\n  log();\n}\n"
	testCases := []struct {
		name   string
		path   string
		source string
		want   []finding.Finding
	}{
		{
			name: "typescript test file", path: "src/a.test.ts", source: scriptSource,
			want: []finding.Finding{deadFinding("src/a.test.ts", 3, "return")},
		},
		{
			name: "javascript test file", path: "src/a.test.js", source: scriptSource,
			want: []finding.Finding{deadFinding("src/a.test.js", 3, "return")},
		},
		{
			name: "python test file", path: "tests/test_a.py",
			source: "def test_run():\n    return 1\n    log()\n",
			want:   []finding.Finding{deadFinding("tests/test_a.py", 3, "return")},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := langfixture.Context(t, map[string]string{testCase.path: testCase.source})
			checkFindings(t, NewAnalyzer().Analyze(ctx), testCase.want)
		})
	}
}

func TestAnalyzeGoCalms(t *testing.T) {
	t.Parallel()

	const source = "package p\n\nfunc run() int {\n\treturn 1\n\tlog()\n}\n"
	ctx := langfixture.Context(t, map[string]string{"pkg/a.go": source})
	hits := NewAnalyzer().Analyze(ctx)
	if len(hits) != 0 {
		t.Fatalf("findings = %+v, want none for Go", hits)
	}
}
