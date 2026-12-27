package staledoc

import "testing"

func TestDecodeOwners(t *testing.T) {
	t.Parallel()

	entry := func(code, docs any) any { return map[string]any{"code": code, "docs": docs} }
	list := func(items ...any) []any { return items }
	testCases := []struct {
		name string
		raw  any
		want string
	}{
		{"a valid entry", list(entry(list("cmd/**"), list("docs/a.md"))), ""},
		{"not a list", "cmd/**", "want a list of {code, docs} maps"},
		{"not a map", list("cmd/**"), "entry 0: want a {code, docs} map"},
		{"an unknown key", list(map[string]any{"page": list("a")}), `entry 0: unknown key "page"`},
		{
			"text for a list",
			list(entry("cmd/**", list("a.md"))),
			"entry 0: code: want a list of strings",
		},
		{
			"an empty text",
			list(entry(list("cmd/**"), list(" "))),
			"entry 0: docs: want a list of strings",
		},
		{
			"no page",
			list(entry(list("cmd/**"), list())),
			"entry 0: code and docs each need at least one entry",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if _, got := decodeOwners(testCase.raw); got != testCase.want {
				t.Errorf("decodeOwners() problem = %q, want %q", got, testCase.want)
			}
		})
	}
}
