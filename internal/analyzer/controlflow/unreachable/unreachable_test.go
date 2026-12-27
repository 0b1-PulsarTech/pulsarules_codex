package unreachable

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
)

func deadFinding(path string, line int, token string) finding.Finding {
	return finding.Finding{
		AnalyzerID: ID,
		Severity:   finding.SeverityWarning,
		Category:   finding.CatAST,
		File:       path,
		Line:       line,
		Message:    fmt.Sprintf("statement after %s never runs", token),
		Suggestion: "delete it, or move it above the exit",
	}
}

func checkFindings(t *testing.T, hits, want []finding.Finding) {
	t.Helper()

	slices.SortFunc(want, bySpot)
	got := slices.Clone(hits)
	slices.SortFunc(got, bySpot)
	if !slices.Equal(got, want) {
		t.Fatalf("findings = %+v, want %+v", got, want)
	}
}

func bySpot(left, right finding.Finding) int {
	if left.File != right.File {
		return strings.Compare(left.File, right.File)
	}
	if left.Line != right.Line {
		return cmp.Compare(left.Line, right.Line)
	}
	return strings.Compare(left.Message, right.Message)
}

type scriptVariant struct {
	name, path, prefix, suffix string
	base                       int
}

func scriptVariants() []scriptVariant {
	return []scriptVariant{
		{
			name: "typescript", path: "src/a.ts",
			prefix: "function run(on: any, total: any, failure: any, item: any) {\n",
			suffix: "}\n", base: 1,
		},
		{
			name: "javascript", path: "src/a.js",
			prefix: "function run(on, total, failure, item) {\n",
			suffix: "}\n", base: 1,
		},
	}
}

type scriptWant struct {
	line  int
	token string
}

type scriptCase struct {
	name  string
	body  string
	wants []scriptWant
}

func scriptCases() []scriptCase {
	return slices.Concat(scriptExitCases(), scriptQuietCases())
}

func scriptExitCases() []scriptCase {
	return []scriptCase{
		{
			name:  "return then call",
			body:  "  return total;\n  audit(total);",
			wants: []scriptWant{{line: 2, token: "return"}},
		},
		{
			name:  "throw then call",
			body:  "  throw failure;\n  log(failure);",
			wants: []scriptWant{{line: 2, token: "throw"}},
		},
		{
			name:  "continue then call",
			body:  "  while (on) {\n    continue;\n    log(item);\n  }",
			wants: []scriptWant{{line: 3, token: "continue"}},
		},
		{
			name:  "break then call",
			body:  "  while (on) {\n    break;\n    log(item);\n  }",
			wants: []scriptWant{{line: 3, token: "break"}},
		},
		{
			name:  "return ends statement at newline",
			body:  "  return\n  1;",
			wants: []scriptWant{{line: 2, token: "return"}},
		},
		{
			name:  "class does not hoist",
			body:  "  return 1;\n  class Late {}",
			wants: []scriptWant{{line: 2, token: "return"}},
		},
		{
			name: "case throw then call",
			body: "  switch (on) {\n    case 'b':\n      throw failure;\n" +
				"      log(failure);\n  }",
			wants: []scriptWant{{line: 4, token: "throw"}},
		},
		{
			name:  "two statements after return report the first",
			body:  "  return 1;\n  log(1);\n  log(2);",
			wants: []scriptWant{{line: 2, token: "return"}},
		},
		{
			name:  "call after hoisted function",
			body:  "  return helper();\n  function helper() {}\n  log();",
			wants: []scriptWant{{line: 3, token: "return"}},
		},
		{
			name: "two dead blocks",
			body: "  if (on) {\n    return 1;\n    log(1);\n  }\n" +
				"  while (on) {\n    break;\n    log(2);\n  }",
			wants: []scriptWant{{line: 3, token: "return"}, {line: 7, token: "break"}},
		},
	}
}

func scriptQuietCases() []scriptCase {
	return []scriptCase{
		{
			name: "hoisted function after return",
			body: "  return helper();\n  function helper() {}",
		},
		{
			name: "uninitialized var hoists",
			body: "  return 1;\n  var late;",
		},
		{
			name: "empty statement is calm",
			body: "  return 1;;",
		},
		{
			name: "break directly in case is calm",
			body: "  switch (on) {\n    case 'a':\n      return 1;\n" +
				"      break;\n  }",
		},
		{
			name: "comment after return is calm",
			body: "  return 1;\n  /* note */",
		},
		{
			name: "if else exits then call",
			body: "  if (on) { return 1 } else { return 2 }\n  log();",
		},
		{
			name: "single line if exits then call",
			body: "  if (on) return 1;\n  log();",
		},
	}
}

func TestAnalyzeScript(t *testing.T) {
	t.Parallel()

	for _, testCase := range scriptCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			for _, variant := range scriptVariants() {
				source := variant.prefix + testCase.body + "\n" + variant.suffix
				ctx := langfixture.Context(t, map[string]string{variant.path: source})
				hits := NewAnalyzer().Analyze(ctx)
				want := scriptFindings(variant, testCase.wants)
				checkFindings(t, hits, want)
			}
		})
	}
}

func scriptFindings(variant scriptVariant, wants []scriptWant) []finding.Finding {
	out := make([]finding.Finding, 0, len(wants))
	for _, want := range wants {
		out = append(out, deadFinding(variant.path, variant.base+want.line, want.token))
	}
	return out
}

func TestAnalyzeScriptCommentBetween(t *testing.T) {
	t.Parallel()

	for _, variant := range scriptVariants() {
		source := variant.prefix +
			"  return 1;\n  // note\n  log();\n" + variant.suffix
		ctx := langfixture.Context(t, map[string]string{variant.path: source})
		hits := NewAnalyzer().Analyze(ctx)
		want := []finding.Finding{deadFinding(variant.path, 4, "return")}
		checkFindings(t, hits, want)
	}
}

func TestAnalyzeTypeScriptTypes(t *testing.T) {
	t.Parallel()

	testCases := []scriptCase{
		{
			name: "type alias is calm",
			body: "  return 1;\n  type Local = string;",
		},
		{
			name: "interface is calm",
			body: "  return 1;\n  interface Local {}",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			variant := scriptVariants()[0]
			source := variant.prefix + testCase.body + "\n" + variant.suffix
			ctx := langfixture.Context(t, map[string]string{variant.path: source})
			hits := NewAnalyzer().Analyze(ctx)
			checkFindings(t, hits, scriptFindings(variant, testCase.wants))
		})
	}
}
