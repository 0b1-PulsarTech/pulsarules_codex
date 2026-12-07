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
