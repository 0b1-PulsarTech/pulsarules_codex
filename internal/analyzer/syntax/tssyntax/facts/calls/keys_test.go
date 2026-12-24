package calls

import (
	"slices"
	"testing"
)

func TestCollectKeys(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want []string
	}{
		{
			"object literal properties",
			"fetch(u, { method: 'GET', signal });\n",
			[]string{"method", "signal"},
		},
		{"no options", "fetch(u);\n", nil},
		{"spread is unknown", "fetch(u, { ...opts });\n", []string{"..."}},
		{"non literal options", "fetch(u, opts);\n", nil},
		{"computed key has no plain name", "f({ [k]: v, a: 1 });\n", []string{"*", "a"}},
		{"computed method has no plain name", "f({ [Symbol.iterator]() {} });\n", []string{"*"}},
		{
			"computed literal keys have no plain name",
			"f({ ['a']: 1, [`b`]: 2 });\n",
			[]string{"*", "*"},
		},
		{
			"quoted and numeric keys keep their text",
			"f({ 'a b': 1, 2: 3 });\n",
			[]string{"a b", "2"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := collect(t, testCase.text).Calls[0].Keys
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("keys = %v, want %v", got, testCase.want)
			}
		})
	}
}
