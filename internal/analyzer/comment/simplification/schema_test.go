package simplification

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func TestSchema_Defaults(t *testing.T) {
	t.Parallel()

	got, problems := schema().Decode(nil)
	if len(problems) != 0 {
		t.Fatalf("problems = %q", problems)
	}
	if !slices.Equal(got.extensions, language.SourceExtensions()) {
		t.Fatalf("extensions = %q", got.extensions)
	}
	desc := Describe()
	if names := desc.ParamNames(); !slices.Equal(names, []string{pass.ParamExtensions}) {
		t.Fatalf("params = %q", names)
	}
	if desc.Summary == "" || desc.Severity == "" {
		t.Fatalf("descriptor = %+v", desc)
	}
}
