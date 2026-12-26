package messageshape

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
)

func TestPython(t *testing.T) {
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
		{name: "empty lead", call: `ValidationError(f"{name} missing")`},
		{name: "period", call: `ValidationError("missing.")`, want: wantPunctuation},
		{name: "bang", call: `ValidationError("missing!")`, want: wantPunctuation},
		{name: "question", call: `ValidationError("missing?")`, want: wantPunctuation},
		{name: "ellipsis", call: `ValidationError("missing...")`, want: wantPunctuation},
		{
			name: "trailing spaces after period",
			call: `ValidationError("missing.  ")`,
			want: wantPunctuation,
		},
		{name: "no punctuation", call: `ValidationError("missing")`},
		{name: "colon end", call: `ValidationError("missing:")`},
		{name: "capital and period", call: `ValidationError("Invalid session.")`, want: wantBoth},
		{name: "capital and question", call: `ValidationError("Invalid session?")`, want: wantBoth},
		{name: "capital and colon", call: `ValidationError("Invalid session:")`, want: wantCapital},
		{
			name: "interpolated capital",
			call: `ValidationError(f"Invalid {name}")`,
			want: wantCapital,
		},
		{
			name: "interpolated punctuation",
			call: `ValidationError(f"{name} missing.")`,
			want: wantPunctuation,
		},
		{name: "interpolated silent middle", call: `ValidationError(f"at {name} failed")`},
		{
			name: "implicit concatenation",
			call: `ValidationError("Invalid " "session.")`,
			want: wantBoth,
		},
		{
			name: "implicit concatenation around hole",
			call: `ValidationError("Invalid " f"{name}" ".")`,
			want: wantBoth,
		},
		{name: "plus concatenation", call: `ValidationError("Invalid " + name)`},
		{
			name: "keyword message",
			call: `ValidationError(message="Invalid session")`,
			want: wantCapital,
		},
		{name: "keyword not message", call: `ValidationError(text="Invalid session")`},
		{name: "keyword message variable", call: `ValidationError(message=name)`},
		{name: "first positional not text", call: `ValidationError(name, "Invalid session")`},
		{
			name: "message after positional",
			call: `ValidationError(name, message="Invalid session")`,
			want: wantCapital,
		},
		{name: "timeout exception", call: `TimeoutException("missing.")`, want: wantPunctuation},
		{name: "storage failure", call: `StorageFailure("Invalid")`, want: wantCapital},
		{name: "non error constructor", call: `Builder("Invalid session")`},
		{name: "lowercase function", call: `validationError("Invalid session")`},
		{name: "method receiver", call: `runner.ValidationError("Invalid session")`},
		{name: "raised error", call: `raise ValidationError("Invalid session")`, want: wantCapital},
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
