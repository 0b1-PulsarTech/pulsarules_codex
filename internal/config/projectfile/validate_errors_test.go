package projectfile

import "testing"

func TestValidateErrorsResultForm(t *testing.T) {
	t.Parallel()

	runValidateCases(t, []validateCase{
		{"named", "version: 1\nerrors: {result_form: named}\n", ""},
		{"positional spelled out", "version: 1\nerrors: {result_form: positional}\n", ""},
		{"unset", "version: 1\nerrors: {}\n", ""},
		{
			"unknown value",
			"version: 1\nerrors: {result_form: tuple}\n",
			`errors.result_form: unknown result_form "tuple" (want positional|named)`,
		},
	})
}

func TestParseErrorsResultForm(t *testing.T) {
	t.Parallel()

	file, err := Parse(Name, []byte("version: 1\nerrors: {result_form: named}\n"), testRules())
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if file.Errors.ResultForm != "named" {
		t.Fatalf("Errors.ResultForm = %q, want named", file.Errors.ResultForm)
	}
}

func TestParseErrorsRejectsUnknownKey(t *testing.T) {
	t.Parallel()

	_, err := Parse(Name, []byte("version: 1\nerrors: {result_forms: named}\n"), testRules())
	if err == nil {
		t.Fatal("Parse() error = nil, want the unknown key rejected")
	}
}
