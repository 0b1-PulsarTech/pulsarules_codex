package errortypes

import (
	"maps"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func sortedKeys(values map[string]bool) []string {
	return slices.Sorted(maps.Keys(values))
}

func filesOf(classes [][]syntax.Class) []*syntax.File {
	files := make([]*syntax.File, 0, len(classes))
	for _, group := range classes {
		files = append(files, &syntax.File{Classes: group})
	}
	return files
}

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
		{
			name: "duplicate name keeps any root parent",
			classes: [][]syntax.Class{
				{{Name: "Shared", Supers: []string{"Root"}}},
				{{Name: "Shared", Supers: []string{"Other"}}},
			},
			want: []string{"Root", "Shared"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := sortedKeys(DomainNames(filesOf(testCase.classes), "Root"))
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("names = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestAnyIn(t *testing.T) {
	t.Parallel()

	names := map[string]bool{"Root": true}
	if !AnyIn(names, []string{"Other", "Root"}) || AnyIn(names, []string{"Other"}) {
		t.Fatal("AnyIn did not follow the names set")
	}
}

func TestErrorTypeNames(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		classes [][]syntax.Class
		lookups []string
		want    []string
	}{
		{
			name: "suffix names need no class",
			lookups: []string{
				"ValidationError",
				"TimeoutException",
				"StorageFailure",
				"Error",
				"Validation",
			},
			want: []string{"ValidationError", "TimeoutException", "StorageFailure", "Error"},
		},
		{
			name: "chain across files in any order",
			classes: [][]syntax.Class{
				{{Name: "Grand", Supers: []string{"Child"}}},
				{{Name: "Child", Supers: []string{"RootError"}}},
			},
			lookups: []string{"Child", "Grand", "Other"},
			want:    []string{"Child", "Grand"},
		},
		{
			name: "implements counts as a parent",
			classes: [][]syntax.Class{
				{{Name: "Child", Supers: []string{"Other", "RootException"}}},
			},
			lookups: []string{"Child", "Other"},
			want:    []string{"Child"},
		},
		{
			name: "unrelated and cyclic classes stay out",
			classes: [][]syntax.Class{
				{{Name: "Other", Supers: []string{"Object"}}},
				{{Name: "Loop", Supers: []string{"Loop"}}},
			},
			lookups: []string{"Other", "Loop"},
		},
		{
			name: "ambiguous name counts only when every class is an error",
			classes: [][]syntax.Class{
				{{Name: "Ambiguous", Supers: []string{"ValidationError"}}},
				{{Name: "Ambiguous"}},
			},
			lookups: []string{"Ambiguous"},
		},
		{
			name: "ambiguous name with every class an error counts",
			classes: [][]syntax.Class{
				{{Name: "Ambiguous", Supers: []string{"ValidationError"}}},
				{{Name: "Ambiguous", Supers: []string{"StorageFailure"}}},
			},
			lookups: []string{"Ambiguous"},
			want:    []string{"Ambiguous"},
		},
		{
			name: "suffix duplicate stays an error by name",
			classes: [][]syntax.Class{
				{{Name: "BrokenError"}},
				{{Name: "BrokenError", Supers: []string{"Object"}}},
			},
			lookups: []string{"BrokenError"},
			want:    []string{"BrokenError"},
		},
		{
			name: "deep project chain reaches a suffixed parent",
			classes: [][]syntax.Class{
				{{Name: "Job", Supers: []string{"Task"}}},
				{{Name: "Task", Supers: []string{"Issue"}}},
				{{Name: "Issue", Supers: []string{"Exception"}}},
			},
			lookups: []string{"Job", "Task", "Issue"},
			want:    []string{"Job", "Task", "Issue"},
		},
	}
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
