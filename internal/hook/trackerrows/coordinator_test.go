package trackerrows

import "testing"

func TestFindFamily(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		servers []string
		want    Family
		found   bool
	}{
		{"one suffixed member", []string{"nav", "acme-ops"}, Family{"acme-ops", "ops"}, true},
		{
			"base and one member prefers the member",
			[]string{"acme", "acme-ops"},
			Family{"acme-ops", "ops"},
			true,
		},
		{"base alone", []string{"acme"}, Family{"acme", ""}, true},
		{
			"two members and the base pick the base",
			[]string{"acme-web", "acme", "acme-ops"},
			Family{"acme", ""},
			true,
		},
		{
			"two members pick the first by name",
			[]string{"acme-web", "acme-ops"},
			Family{"acme-ops", ""},
			true,
		},
		{"an invalid project key is no member", []string{"acme-a/b"}, Family{}, false},
		{"a dotted key the matcher cannot see is no member", []string{"acme-a.b"}, Family{}, false},
		{"no member", []string{"nav", "acmeish"}, Family{}, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got, found := FindFamily("acme", testCase.servers)
			if got != testCase.want || found != testCase.found {
				t.Fatalf(
					"FindFamily = %+v %v, want %+v %v",
					got,
					found,
					testCase.want,
					testCase.found,
				)
			}
		})
	}
}
