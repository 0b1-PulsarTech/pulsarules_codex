package treesyntax

import (
	"strings"
	"testing"

	ts "github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars/python"
)

func TestGrammarQueryValidation(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		query   string
		wantErr string
	}{
		{name: "known kind", query: "(function_definition) @fn"},
		{name: "known field", query: "(function_definition name: (identifier) @name)"},
		{name: "unknown kind", query: "(function_declaration) @fn", wantErr: "unknown node type"},
		{
			name:    "unknown field",
			query:   "(function_definition nme: (identifier))",
			wantErr: "unknown field",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			_, err := ts.NewQuery(testCase.query, python.Language())
			if testCase.wantErr == "" && err != nil {
				t.Fatalf("query %q: %v", testCase.query, err)
			}
			if testCase.wantErr != "" &&
				(err == nil || !strings.Contains(err.Error(), testCase.wantErr)) {
				t.Fatalf("query %q error %v, want %q", testCase.query, err, testCase.wantErr)
			}
		})
	}
}
