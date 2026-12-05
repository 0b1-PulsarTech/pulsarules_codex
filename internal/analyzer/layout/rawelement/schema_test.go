package rawelement

import (
	"slices"
	"testing"
)

func TestSchema_Defaults(t *testing.T) {
	t.Parallel()

	got, problems := schema().Decode(nil)
	if len(problems) != 0 {
		t.Fatalf("problems = %q", problems)
	}
	if got.atomsDir != "src/lib/presentation/atoms" || len(got.elements) != 0 {
		t.Fatalf("settings = %+v", got)
	}
	desc := Describe()
	wantNames := []string{ParamElements, ParamAtomsDir}
	if names := desc.ParamNames(); !slices.Equal(names, wantNames) {
		t.Fatalf("params = %q, want %q", names, wantNames)
	}
	if desc.Summary == "" || desc.Severity == "" {
		t.Fatalf("descriptor = %+v", desc)
	}
}
