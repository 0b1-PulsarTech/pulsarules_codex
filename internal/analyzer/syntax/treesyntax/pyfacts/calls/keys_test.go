package calls

import (
	"slices"
	"testing"
)

func TestCollectKeys(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		lines []string
		want  []string
	}{
		{
			"keyword arguments",
			[]string{"import requests", "requests.get(u, timeout=3, verify=x)"},
			[]string{"timeout", "verify"},
		},
		{"positional only", []string{"import requests", "requests.get(u)"}, nil},
		{
			"dict splat is unknown",
			[]string{"import requests", "requests.get(u, **opts)"},
			[]string{"**"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := collect(t, testCase.lines...).Calls[0].Keys
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("keys = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestCollectArgKey(t *testing.T) {
	t.Parallel()

	args := collect(t, "import httpx", "httpx.get(u, timeout=None)").Calls[0].Args
	got := [2]string{args[0].Key, args[1].Key}
	if want := [2]string{"", "timeout"}; got != want || args[1].Text != "None" {
		t.Fatalf("arg keys = %v, text = %q", got, args[1].Text)
	}
}
