package dartsyntax

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestStampEntry(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		path string
		want bool
	}{
		{name: "bin script", path: "packages/acme/bin/serve.dart", want: true},
		{name: "library file", path: "packages/acme/lib/src/serve.dart", want: false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			files := map[string]*syntax.File{testCase.path: {}}
			stamp(files)
			if got := files[testCase.path].Entry; got != testCase.want {
				t.Fatalf("Entry = %v, want %v", got, testCase.want)
			}
		})
	}
}
