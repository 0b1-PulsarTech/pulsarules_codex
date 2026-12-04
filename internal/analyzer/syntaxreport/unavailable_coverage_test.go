package syntaxreport

import (
	"errors"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func TestAnalyze_UnavailableProviderIsNotAlsoUncovered(t *testing.T) {
	t.Parallel()

	needs := []Need{
		{ID: "doc-comment", Caps: syntax.CapDocs},
		{ID: "single-letter-name", Caps: syntax.CapNames},
	}
	provider := stubProvider{fail: errors.New("no dart on PATH")}
	ctx := buildContext(provider, []string{"a.dart", "b.dart"}, "")

	got := summarise(NewAnalyzer(language.Dart, needs).Analyze(ctx))

	want := []row{{
		ID: "dart-syntax/unavailable", Severity: finding.SeverityInfo,
		Message: "2 dart files not analysed: no dart on PATH",
	}}
	if len(got) != len(want) || got[0] != want[0] {
		t.Fatalf("Analyze() = %+v, want %+v", got, want)
	}
	file, ok := ctx.Syntax.Get("a.dart")
	if !ok || !file.Caps.Has(syntax.CapComments) {
		t.Fatalf("lexer unit lost its comments: %+v, found %v", file, ok)
	}
}
