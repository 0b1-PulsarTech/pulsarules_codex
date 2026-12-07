package syntax

import "testing"

func TestInBinDir(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		path string
		want bool
	}{
		{name: "top level bin", path: "bin/serve.dart", want: true},
		{name: "nested bin", path: "packages/acme/bin/serve.ts", want: true},
		{name: "windows separators", path: `packages\acme\bin\serve.ts`, want: true},
		{name: "library dir", path: "lib/src/serve.dart", want: false},
		{name: "bin as a file stem", path: "src/bin.ts", want: false},
		{name: "bin as a name suffix", path: "src/robin/serve.ts", want: false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := InBinDir(testCase.path); got != testCase.want {
				t.Fatalf("InBinDir(%q) = %v, want %v", testCase.path, got, testCase.want)
			}
		})
	}
}
