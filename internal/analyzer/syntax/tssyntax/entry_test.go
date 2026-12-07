package tssyntax

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/sandbox"
)

func TestHandleRequestEntry(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		path string
		want bool
	}{
		{name: "bin script", path: "packages/acme/bin/serve.ts", want: true},
		{name: "library module", path: "packages/acme/src/serve.ts", want: false},
		{name: "svelte component is never an entry", path: "src/lib/bin/Serve.svelte", want: false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			source := syntax.Source{Path: testCase.path, Content: []byte("export const a = 1;\n")}
			file := handleRequest(sandbox.Request{Source: source})
			if file.Entry != testCase.want {
				t.Fatalf("Entry = %v, want %v", file.Entry, testCase.want)
			}
		})
	}
}
