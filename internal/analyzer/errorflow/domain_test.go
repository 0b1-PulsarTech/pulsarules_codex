package errorflow

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestDomainNames(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		classes [][]syntax.Class
		want    []string
	}{
		{name: "root alone", want: []string{"Root"}},
		{
			name: "chain across files, in any order",
			classes: [][]syntax.Class{
				{{Name: "Grand", Supers: []string{"Child"}}},
				{{Name: "Child", Supers: []string{"Root"}}},
			},
			want: []string{"Child", "Grand", "Root"},
		},
		{
			name: "implements counts as a parent",
			classes: [][]syntax.Class{
				{{Name: "Child", Supers: []string{"Other", "Root"}}},
			},
			want: []string{"Child", "Root"},
		},
		{
			name: "unrelated and cyclic classes stay out",
			classes: [][]syntax.Class{
				{{Name: "Other", Supers: []string{"Exception"}}},
				{{Name: "Loop", Supers: []string{"Loop"}}},
			},
			want: []string{"Root"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var files []scoped
			for _, classes := range testCase.classes {
				files = append(files, scoped{file: &syntax.File{Classes: classes}})
			}
			if got := sortedKeys(domainNames(files, "Root")); !slices.Equal(got, testCase.want) {
				t.Fatalf("names = %v, want %v", got, testCase.want)
			}
		})
	}
}
