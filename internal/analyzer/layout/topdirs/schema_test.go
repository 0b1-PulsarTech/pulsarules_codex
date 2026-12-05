package topdirs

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
	if len(got.allowed) != 0 {
		t.Fatalf("settings = %+v", got)
	}
	desc := Describe()
	if names := desc.ParamNames(); !slices.Equal(names, []string{ParamAllowed}) {
		t.Fatalf("params = %q", names)
	}
	if desc.Summary == "" || desc.Severity == "" {
		t.Fatalf("descriptor = %+v", desc)
	}
}
