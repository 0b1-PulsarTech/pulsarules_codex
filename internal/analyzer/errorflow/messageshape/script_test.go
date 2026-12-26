package messageshape

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
)

type scriptVariant struct {
	name, path, prefix, suffix string
}

func scriptVariants() []scriptVariant {
	return []scriptVariant{
		{
			name:   "typescript",
			path:   "src/a.ts",
			prefix: "function run(name: string) {\n  ",
			suffix: ";\n}\n",
		},
		{
			name:   "javascript",
			path:   "src/a.js",
			prefix: "function run(name) {\n  ",
			suffix: ";\n}\n",
		},
		{
			name:   "svelte",
			path:   "src/A.svelte",
			prefix: "<script lang=\"ts\">\n  ",
			suffix: ";\n</script>\n",
		},
	}
}

func TestScriptFamily(t *testing.T) {
	t.Parallel()

	testCases := []shapeCase{
		{
			name: "capital sentence",
			call: `new ValidationError("Invalid session")`,
			want: wantCapital,
		},
		{name: "capital phrase", call: `new ValidationError("Esse nome")`, want: wantCapital},
		{
			name: "one letter first word",
			call: `new ValidationError("A value is missing")`,
			want: wantCapital,
		},
		{name: "acronym GET", call: `new ValidationError("GET /search")`},
		{name: "acronym URL", call: `new ValidationError("URL is empty")`},
		{name: "mixed acronym OpenAI", call: `new ValidationError("OpenAI key")`},
		{name: "digit acronym A2A", call: `new ValidationError("A2A missing")`},
		{name: "slash acronym I/O", call: `new ValidationError("I/O failed")`},
		{name: "dotted word", call: `new ValidationError("Foo.bar failed")`},
		{name: "colon path", call: `new ValidationError("Agent::run")`},
		{name: "call path", call: `new ValidationError("Foo(bar failed")`},
		{name: "empty text", call: `new ValidationError("")`},
		{name: "empty lead", call: "new ValidationError(`${name} missing`)"},
		{name: "period", call: `new ValidationError("missing.")`, want: wantPunctuation},
		{name: "bang", call: `new ValidationError("missing!")`, want: wantPunctuation},
		{name: "question", call: `new ValidationError("missing?")`, want: wantPunctuation},
		{name: "ellipsis", call: `new ValidationError("missing...")`, want: wantPunctuation},
		{
			name: "trailing spaces after period",
			call: `new ValidationError("missing.  ")`,
			want: wantPunctuation,
		},
		{name: "no punctuation", call: `new ValidationError("missing")`},
		{name: "colon end", call: `new ValidationError("missing:")`},
		{
			name: "capital and period",
			call: `new ValidationError("Invalid session.")`,
			want: wantBoth,
		},
		{
			name: "capital and question",
			call: `new ValidationError("Invalid session?")`,
			want: wantBoth,
		},
		{
			name: "capital and colon",
			call: `new ValidationError("Invalid session:")`,
			want: wantCapital,
		},
		{
			name: "template capital",
			call: "new ValidationError(`Invalid ${name}`)",
			want: wantCapital,
		},
		{
			name: "template punctuation",
			call: "new ValidationError(`${name} missing.`)",
			want: wantPunctuation,
		},
		{name: "template silent middle", call: "new ValidationError(`at ${name} failed`)"},
		{name: "plus concatenation", call: `new ValidationError("Invalid " + name)`},
		{name: "object literal", call: `new ValidationError({ message: "Invalid session" })`},
		{name: "non text arg", call: `new ValidationError(name)`},
		{
			name: "timeout exception",
			call: `new TimeoutException("missing.")`,
			want: wantPunctuation,
		},
		{name: "storage failure", call: `new StorageFailure("Invalid")`, want: wantCapital},
		{name: "builtin error", call: `new Error("Invalid session")`, want: wantCapital},
		{name: "non error constructor", call: `new Builder("Invalid session")`},
		{name: "lowercase constructor", call: `new validationError("Invalid session")`},
		{name: "lowercase function", call: `validationError("Invalid session")`},
		{name: "method receiver", call: `runner.ValidationError("Invalid session")`},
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
