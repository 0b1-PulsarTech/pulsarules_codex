package calls

import "testing"

func TestPackageName(t *testing.T) {
	t.Parallel()

	testCases := []struct{ name, importPath, want string }{
		{"the last element", "example.test/app/store", "store"},
		{"a major version after it", "example.test/redis/v9", "redis"},
		{"a go prefix before it", "example.test/go-redis/v9", "redis"},
		{"a version after a dot", "gopkg.in/yaml.v3", "yaml"},
		{"a name that only starts with v", "example.test/app/vault", "vault"},
		{"a path of one element", "v2", "v2"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := packageName(testCase.importPath); got != testCase.want {
				t.Errorf("packageName = %q, want %q", got, testCase.want)
			}
		})
	}
}
