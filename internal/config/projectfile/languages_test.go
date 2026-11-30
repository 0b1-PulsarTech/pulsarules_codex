package projectfile

import "testing"

func TestValidateLanguages(t *testing.T) {
	t.Parallel()

	runValidateCases(t, []validateCase{
		{"unset", "version: 1\n", ""},
		{"valid list", "version: 1\nlanguages: [go, dart]\nexclude_languages: [javascript]\n", ""},
		{"valid depth", "version: 1\nlanguage_depth: 5\n", ""},
		{
			"unknown language", "version: 1\nlanguages: [go, cobol]\n",
			`languages[1]: unknown language "cobol"`,
		},
		{
			"unknown excluded language", "version: 1\nexclude_languages: [cobol]\n",
			`exclude_languages[0]: unknown language "cobol"`,
		},
		{
			"empty languages", "version: 1\nlanguages: []\n",
			"languages: must not be empty (omit the key to use detection)",
		},
		{
			"empty exclusion list is harmless", "version: 1\nexclude_languages: []\n", "",
		},
		{
			"not normalised", "version: 1\nlanguages: [Go]\n",
			`languages[0]: "Go" is not normalised (want "go")`,
		},
		{
			"padded", "version: 1\nexclude_languages: [\" go\"]\n",
			`exclude_languages[0]: " go" is not normalised (want "go")`,
		},
		{
			"depth zero",
			"version: 1\nlanguage_depth: 0\n",
			"language_depth: 0 is out of range (want 1..5)",
		},
		{
			"depth six",
			"version: 1\nlanguage_depth: 6\n",
			"language_depth: 6 is out of range (want 1..5)",
		},
	})
}
