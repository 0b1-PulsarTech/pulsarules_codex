package testmirror

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func TestSchema_Defaults(t *testing.T) {
	t.Parallel()

	got, problems := schema().Decode(nil)
	if len(problems) != 0 {
		t.Fatalf("problems = %q", problems)
	}
	if len(got.exempt) != 0 || !slices.Equal(got.extensions, []string{".dart"}) {
		t.Fatalf("settings = %+v", got)
	}
	desc := Describe()
	wantNames := []string{paramExempt, pass.ParamExtensions}
	if names := desc.ParamNames(); !slices.Equal(names, wantNames) {
		t.Fatalf("params = %q, want %q", names, wantNames)
	}
	if desc.Summary == "" || desc.Severity == "" {
		t.Fatalf("descriptor = %+v", desc)
	}
}
