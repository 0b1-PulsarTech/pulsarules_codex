package skillrank

import "testing"

func TestCatalogExcludesBaselineAndRouter(t *testing.T) {
	t.Parallel()
	catalog := fixtureRanker(t).catalog
	for _, ent := range catalog.entries {
		switch ent.id {
		case "go-style", "project-router":
			t.Fatalf("catalog holds excluded skill %q", ent.id)
		}
	}
	if len(catalog.entries) != 6 {
		t.Fatalf("entries = %d, want 6", len(catalog.entries))
	}
}

func TestNewToleratesNilIndex(t *testing.T) {
	t.Parallel()
	ranker := New(nil)
	picks := ranker.Rank(Signals{Prompt: "writing a commit message"}, Options{})
	if len(picks) != 0 {
		t.Fatalf("nil index ranked %v, want nothing", picks)
	}
}

func TestExtensionOf(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		field string
		want  string
		found bool
	}{
		{field: ".dart", want: ".dart", found: true},
		{field: "(.svelte)", want: ".svelte", found: true},
		{field: "_test.dart", want: "_test.dart", found: true},
		{field: "main()", want: "", found: false},
		{field: "go.mod", want: "", found: false},
	}
	for _, testCase := range testCases {
		got, found := extensionOf(testCase.field)
		if got != testCase.want || found != testCase.found {
			t.Fatalf(
				"extensionOf(%q) = %q, %v; want %q, %v",
				testCase.field,
				got,
				found,
				testCase.want,
				testCase.found,
			)
		}
	}
}
