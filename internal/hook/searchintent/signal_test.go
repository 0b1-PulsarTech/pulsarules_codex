package searchintent

import "testing"

func TestClassify_SymbolStrength(t *testing.T) {
	t.Parallel()

	hit := Intent{Language: "go", Explicit: true}
	nudge := Intent{Language: "go"}
	grepTool := Request{Tool: "Grep", Pattern: "Bearer", Type: "go"}
	testCases := []classifyCase{
		{"Deprecated", goModule(), bash("rg -t go Deprecated"), nudge, true},
		{"Copyright", goModule(), bash("rg -t go Copyright"), nudge, true},
		{"Bearer", goModule(), bash("rg -t go Bearer"), nudge, true},
		{"Authorization", goModule(), bash("rg -t go Authorization"), nudge, true},
		{"humped", goModule(), bash("rg -t go NewServer"), hit, true},
		{"underscore", goModule(), bash("rg -t go Err_Found"), hit, true},
		{"humped error", goModule(), bash("rg -t go ErrNotFound"), hit, true},
		{"qualified", goModule(), bash("rg -t go server.Deprecated"), hit, true},
		{"declared func", goModule(), bash("rg -t go 'func Deprecated'"), hit, true},
		{"declared type", goModule(), bash("rg -t go 'type Bearer'"), hit, true},
		{"grep tool", goModule(), grepTool, nudge, true},
		{"env key", goModule(), bash("rg -t go ACMEAPP_TOKEN"), Intent{}, false},
		{"env prefix", goModule(), bash("rg -t go 'ACMEAPP_'"), Intent{}, false},
		{"env port", goModule(), bash("rg -t go HTTP_PORT"), Intent{}, false},
	}
	runClassify(t, testCases)
}
