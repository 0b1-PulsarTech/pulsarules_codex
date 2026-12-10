package readnote

import (
	"os"
	"path/filepath"
	"testing"
)

func TestShellQuote(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		path string
		want string
	}{
		{name: "plain", path: "/w/a.go", want: "/w/a.go"},
		{name: "space", path: "/w/my file.go", want: "'/w/my file.go'"},
		{name: "quote", path: "/w/it's.go", want: `'/w/it'\''s.go'`},
		{name: "dollar", path: "/w/$x.go", want: "'/w/$x.go'"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := shellQuote(testCase.path); got != testCase.want {
				t.Fatalf("shellQuote(%q) = %q, want %q", testCase.path, got, testCase.want)
			}
		})
	}
}

func TestSourceLines_SmallFileIsSkipped(t *testing.T) {
	t.Parallel()

	file := filepath.Join(t.TempDir(), "a.go")
	if err := os.WriteFile(file, []byte("package a\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, ok := sourceLines(file, 300); ok {
		t.Fatal("a file under the limit in bytes was counted")
	}
}
