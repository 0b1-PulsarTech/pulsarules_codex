package messageshape

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/dartfixture"
)

func TestDart(t *testing.T) {
	t.Parallel()

	testCases := []shapeCase{
		{name: "capital sentence", call: `ValidationError("Invalid session")`, want: wantCapital},
		{name: "capital phrase", call: `ValidationError("Esse nome")`, want: wantCapital},
		{
			name: "one letter first word",
			call: `ValidationError("A value is missing")`,
			want: wantCapital,
		},
		{name: "acronym GET", call: `ValidationError("GET /search")`},
		{name: "acronym URL", call: `ValidationError("URL is empty")`},
		{name: "mixed acronym OpenAI", call: `ValidationError("OpenAI key")`},
		{name: "digit acronym A2A", call: `ValidationError("A2A missing")`},
		{name: "slash acronym I/O", call: `ValidationError("I/O failed")`},
		{name: "dotted word", call: `ValidationError("Foo.bar failed")`},
		{name: "colon path", call: `ValidationError("Agent::run")`},
		{name: "call path", call: `ValidationError("Foo(bar failed")`},
		{name: "empty text", call: `ValidationError("")`},
		{name: "empty lead", call: `ValidationError("$name missing")`},
		{name: "period", call: `ValidationError("missing.")`, want: wantPunctuation},
		{name: "bang", call: `ValidationError("missing!")`, want: wantPunctuation},
		{name: "question", call: `ValidationError("missing?")`, want: wantPunctuation},
		{name: "ellipsis", call: `ValidationError("missing...")`, want: wantPunctuation},
		{
			name: "trailing spaces after period",
			call: `ValidationError("missing.  ")`, want: wantPunctuation,
		},
		{name: "no punctuation", call: `ValidationError("missing")`},
		{name: "colon end", call: `ValidationError("missing:")`},
		{name: "capital and period", call: `ValidationError("Invalid session.")`, want: wantBoth},
		{name: "capital and question", call: `ValidationError("Invalid session?")`, want: wantBoth},
		{name: "capital and colon", call: `ValidationError("Invalid session:")`, want: wantCapital},
		{name: "interpolated capital", call: `ValidationError("Invalid $name")`, want: wantCapital},
		{
			name: "interpolated punctuation",
			call: `ValidationError("${name} missing.")`, want: wantPunctuation,
		},
		{name: "interpolated silent middle", call: `ValidationError("at $name failed")`},
		{name: "adjacent strings", call: `ValidationError("Invalid " "session.")`, want: wantBoth},
		{
			name: "adjacent interpolated",
			call: `ValidationError("Invalid " "$name.")`,
			want: wantBoth,
		},
		{name: "plus concatenation", call: `ValidationError("Invalid " + name)`},
		{
			name: "const constructor",
			call: `const ValidationError("Invalid session")`, want: wantCapital,
		},
		{
			name: "const punctuation",
			call: `const ValidationError("missing.")`, want: wantPunctuation,
		},
		{name: "named only message", call: `ValidationError(message: "Invalid session")`},
		{
			name: "const named only message",
			call: `const ValidationError(message: "Invalid session")`,
		},
		{
			name: "mixed positional and named",
			call: `ValidationError("Invalid session", cause: name)`, want: wantCapital,
		},
		{
			name: "timeout exception",
			call: `TimeoutException("missing.")`, want: wantPunctuation,
		},
		{name: "storage failure", call: `StorageFailure("Invalid")`, want: wantCapital},
		{name: "non error constructor", call: `Builder("Invalid session")`},
		{name: "lowercase function", call: `validationError("Invalid session")`},
		{name: "method receiver", call: `runner.ValidationError("Invalid session")`},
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

func TestDartProjectTypes(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{
			name: "error parent in another file",
			files: map[string]string{
				"lib/domain.dart": "abstract class DomainIssue extends Exception {}\n",
				"lib/session.dart": "class SessionProblem extends DomainIssue {}\n" +
					"void run() {\n  SessionProblem(\"Invalid session\");\n}\n",
			},
			want: []string{"lib/session.dart:3: " + wantCapital},
		},
		{
			name: "ambiguous name with one non error class",
			files: map[string]string{
				"lib/domain.dart": "abstract class DomainIssue extends Exception {}\n",
				"lib/a.dart": "class SessionProblem extends DomainIssue {}\n" +
					"void run() {\n  SessionProblem(\"Invalid session\");\n}\n",
				"lib/b.dart": "class SessionProblem {}\n",
			},
		},
		{
			name: "ambiguous name when all classes are errors",
			files: map[string]string{
				"lib/domain.dart": "abstract class DomainIssue extends Exception {}\n",
				"lib/a.dart": "class SessionProblem extends DomainIssue {}\n" +
					"void run() {\n  SessionProblem(\"Invalid session\");\n}\n",
				"lib/b.dart": "class SessionProblem extends Exception {}\n",
			},
			want: []string{"lib/a.dart:3: " + wantCapital},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := dartfixture.Context(t, testCase.files)
			got := spotList(NewAnalyzer().Analyze(ctx))
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("findings = %v, want %v", got, testCase.want)
			}
		})
	}
}
