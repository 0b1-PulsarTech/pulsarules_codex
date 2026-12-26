package errortypes

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestErrorTypeParentsReported(t *testing.T) {
	t.Parallel()

	runParentCases(t, []parentCase{
		{
			name: "error class without parent",
			classes: [][]syntax.Class{
				{{Name: "LoginError"}},
			},
			lookups: []string{"LoginError"},
			want:    []string{"LoginError"},
		},
		{
			name: "Error parent",
			classes: [][]syntax.Class{
				{{Name: "LoginError", Supers: []string{"Error"}}},
			},
			lookups: []string{"LoginError"},
			want:    []string{"LoginError"},
		},
		{
			name: "Exception parent",
			classes: [][]syntax.Class{
				{{Name: "LoginError", Supers: []string{"Exception"}}},
			},
			lookups: []string{"LoginError"},
			want:    []string{"LoginError"},
		},
		{
			name: "DomainError parent",
			classes: [][]syntax.Class{
				{{Name: "LoginError", Supers: []string{"DomainError"}}},
			},
			lookups: []string{"LoginError"},
			want:    []string{"LoginError"},
		},
		{
			name: "implements Exception",
			classes: [][]syntax.Class{
				{{Name: "LoginError", Supers: []string{"Exception"}}},
			},
			lookups: []string{"LoginError"},
			want:    []string{"LoginError"},
		},
		{
			name: "Python BaseException parent",
			classes: [][]syntax.Class{
				{{Name: "LoginError", Supers: []string{"BaseException"}}},
			},
			lookups: []string{"LoginError"},
			want:    []string{"LoginError"},
		},
		{
			name: "deep chain reaches Exception",
			classes: [][]syntax.Class{
				{{Name: "BaseIssue", Supers: []string{"Exception"}}},
				{{Name: "LoginError", Supers: []string{"BaseIssue"}}},
			},
			lookups: []string{"LoginError", "BaseIssue"},
			want:    []string{"LoginError", "BaseIssue"},
		},
		{
			name: "duplicate name one without parent",
			classes: [][]syntax.Class{
				{{Name: "FormError"}},
				{{Name: "FormError", Supers: []string{"StatelessWidget"}}},
			},
			lookups: []string{"FormError"},
			want:    []string{"FormError"},
		},
		{
			name: "duplicate name one error parent",
			classes: [][]syntax.Class{
				{{Name: "FormError", Supers: []string{"StatelessWidget"}}},
				{{Name: "FormError", Supers: []string{"Exception"}}},
			},
			lookups: []string{"FormError"},
			want:    []string{"FormError"},
		},
	})
}
