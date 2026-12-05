package filerole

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
	if got.minFiles != 2 || len(got.roles) != 0 {
		t.Fatalf("settings = %+v", got)
	}
	desc := Describe()
	wantNames := []string{paramRoles, paramMinFiles}
	if names := desc.ParamNames(); !slices.Equal(names, wantNames) {
		t.Fatalf("params = %q, want %q", names, wantNames)
	}
	if desc.Summary == "" || desc.Severity == "" {
		t.Fatalf("descriptor = %+v", desc)
	}
}
