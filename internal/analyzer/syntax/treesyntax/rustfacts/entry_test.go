package rustfacts

import "testing"

func TestIsEntry(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		path string
		want bool
	}{
		{name: "binary root", path: "src/main.rs", want: true},
		{name: "build script", path: "build.rs", want: true},
		{name: "extra binary", path: "crates/acme/src/bin/tool.rs", want: true},
		{name: "example", path: "examples/demo.rs", want: true},
		{name: "library root", path: "src/lib.rs", want: false},
		{name: "bin outside src", path: "bin/tool.rs", want: false},
		{name: "module under a binary", path: "src/bin/tool/helper.rs", want: false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := IsEntry(testCase.path); got != testCase.want {
				t.Fatalf("IsEntry(%q) = %v, want %v", testCase.path, got, testCase.want)
			}
		})
	}
}
