package treesyntax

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
		{name: "package main module", path: "packages/acme/src/acme/__main__.py", want: true},
		{name: "library module", path: "packages/acme/src/acme/_client.py", want: false},
		{name: "similar stem", path: "packages/acme/src/acme/__main__helper.py", want: false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			source := syntax.Source{Path: testCase.path, Content: []byte("VALUE = 1\n")}
			file := handleRequest(sandbox.Request{Source: source})
			if file.Entry != testCase.want {
				t.Fatalf("Entry = %v, want %v", file.Entry, testCase.want)
			}
		})
	}
}
