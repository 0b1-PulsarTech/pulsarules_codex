package errortypes

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type parentCase struct {
	name    string
	classes [][]syntax.Class
	lookups []string
	want    []string
}

func runParentCases(t *testing.T, testCases []parentCase) {
	t.Helper()
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			names := ErrorTypeNames(filesOf(testCase.classes))
			got := make([]string, 0, len(testCase.lookups))
			for _, name := range testCase.lookups {
				if IsErrorType(name, names) {
					got = append(got, name)
				}
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("error types = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestErrorTypeParentsSilent(t *testing.T) {
	t.Parallel()

	runParentCases(t, []parentCase{
		{
			name: "framework parents stay silent",
			classes: [][]syntax.Class{
				{{Name: "FormError", Supers: []string{"StatelessWidget"}}},
				{{Name: "ShowError", Supers: []string{"Component"}}},
			},
			lookups: []string{"FormError", "ShowError"},
		},
		{
			name: "undeclared non error parent stays silent",
			classes: [][]syntax.Class{
				{{Name: "LoginError", Supers: []string{"BaseIssue"}}},
			},
			lookups: []string{"LoginError"},
		},
		{
			name: "deep chain reaches non error",
			classes: [][]syntax.Class{
				{{Name: "BaseIssue", Supers: []string{"StatelessWidget"}}},
				{{Name: "LoginError", Supers: []string{"BaseIssue"}}},
			},
			lookups: []string{"LoginError", "BaseIssue"},
		},
		{
			name: "duplicate name every parent non error",
			classes: [][]syntax.Class{
				{{Name: "FormError", Supers: []string{"StatelessWidget"}}},
				{{Name: "FormError", Supers: []string{"Component"}}},
			},
			lookups: []string{"FormError"},
		},
		{
			name: "child of non error suffix class",
			classes: [][]syntax.Class{
				{{Name: "FormError", Supers: []string{"StatelessWidget"}}},
				{{Name: "ChildError", Supers: []string{"FormError"}}},
			},
			lookups: []string{"ChildError", "FormError"},
		},
		{
			name: "failure class with non error parent",
			classes: [][]syntax.Class{
				{{Name: "SaveFailure", Supers: []string{"StatelessWidget"}}},
			},
			lookups: []string{"SaveFailure"},
		},
	})
}
