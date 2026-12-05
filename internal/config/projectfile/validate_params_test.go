package projectfile

import "testing"

func TestValidateParamTypes(t *testing.T) {
	t.Parallel()

	const head = "version: 1\nanalyzers:\n  complexity:\n    params:\n      "
	const path = "analyzers.complexity.params."
	runValidateCases(t, []validateCase{
		{"number is accepted", head + "max_params: 7\n", ""},
		{"numeric string is accepted", head + "max_params: '7'\n", ""},
		{"text number", head + "max_params: lots\n", path + "max_params: want a whole number"},
		{"zero below range", head + "max_params: 0\n", path + "max_params: want a whole number"},
		{"list as number", head + "max_params: [1]\n", path + "max_params: want a whole number"},
		{"bool is accepted", head + "verbose: true\n", ""},
		{"bool string is accepted", head + "verbose: 'true'\n", ""},
		{"number as bool", head + "verbose: 3\n", path + "verbose: want true or false"},
		{"string is accepted", head + "label: x\n", ""},
		{"number as string", head + "label: 3\n", path + "label: want a string"},
	})
}

func TestValidateListParams(t *testing.T) {
	t.Parallel()

	const head = "version: 1\nanalyzers:\n  big-comment:\n    params:\n      allowed_numbers: "
	const want = "analyzers.big-comment.params.allowed_numbers: want a list of strings"
	runValidateCases(t, []validateCase{
		{"quoted list is accepted", head + "['0', '1']\n", ""},
		{"empty list is accepted", head + "[]\n", ""},
		{"unquoted numbers", head + "[0, 1]\n", want},
		{"mixed list", head + "['0', 1, '2']\n", want},
		{"boolean item", head + "['0', true]\n", want},
		{"nested item", head + "['0', ['1']]\n", want},
		{"scalar string is accepted", head + "'0,1'\n", ""},
		{"scalar number", head + "5\n", want},
	})
}

func TestValidateOpaqueParam(t *testing.T) {
	t.Parallel()

	const derived = "version: 1\nanalyzers:\n  commit-size:\n    params:\n      derived:\n" +
		"        - source: a.go\n          generated: [b.ts]\n"
	runValidateCases(t, []validateCase{
		{"commit-size derived takes maps", derived, ""},
		{
			"derived that is not a list",
			"version: 1\nanalyzers:\n  commit-size:\n    params:\n      derived: x\n",
			"analyzers.commit-size.params.derived: want a list",
		},
		{
			"another analyzer list of maps is rejected",
			"version: 1\nanalyzers:\n  file-size:\n    params:\n      extensions:\n" +
				"        - source: a.go\n",
			"analyzers.file-size.params.extensions: want a list of strings",
		},
	})
}

func TestValidateOverrideParamTypes(t *testing.T) {
	t.Parallel()

	const head = "version: 1\noverrides:\n  - files: [a]\n    analyzers:\n      complexity:\n"
	runValidateCases(t, []validateCase{
		{"per-path param accepted", head + "        params: {max_params: 6}\n", ""},
		{
			"per-path param wrong type",
			head + "        params: {max_params: lots}\n",
			"overrides[0].analyzers.complexity.params.max_params: want a whole number",
		},
	})
}
