package bodyheader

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
	if got.minLines != 2 {
		t.Fatalf("settings = %+v", got)
	}
	desc := Describe()
	if names := desc.ParamNames(); !slices.Equal(names, []string{paramMinLines}) {
		t.Fatalf("params = %q", names)
	}
	if desc.Summary == "" || desc.Severity == "" {
		t.Fatalf("descriptor = %+v", desc)
	}
}
