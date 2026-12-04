package config

import (
	"slices"
	"testing"
)

func TestErrorsResultForms(t *testing.T) {
	t.Parallel()

	want := []string{ResultFormPositional, ResultFormNamed}
	if got := ResultForms(); !slices.Equal(got, want) {
		t.Fatalf("ResultForms() = %v, want %v", got, want)
	}
}

func TestErrorsIsNamedResult(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		form string
		want bool
	}{
		{"unset is the positional default", "", false},
		{"positional", ResultFormPositional, false},
		{"named", ResultFormNamed, true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := (Errors{ResultForm: testCase.form}).IsNamedResult(); got != testCase.want {
				t.Fatalf("IsNamedResult() = %v, want %v", got, testCase.want)
			}
		})
	}
}
