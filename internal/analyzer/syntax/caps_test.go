package syntax

import (
	"slices"
	"testing"
)

func TestCaps_Has(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		caps  Caps
		needs Caps
		want  bool
	}{
		{name: "no needs is always covered", caps: 0, needs: 0, want: true},
		{name: "exact set", caps: CapNames, needs: CapNames, want: true},
		{name: "superset", caps: CapNames | CapDocs, needs: CapDocs, want: true},
		{name: "one of two missing", caps: CapNames, needs: CapNames | CapDocs, want: false},
		{name: "empty front end", caps: 0, needs: CapImports, want: false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := testCase.caps.Has(testCase.needs); got != testCase.want {
				t.Fatalf("Has() = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestCaps_Missing(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		caps  Caps
		needs Caps
		want  Caps
	}{
		{name: "nothing missing", caps: CapNames | CapDocs, needs: CapDocs, want: 0},
		{name: "one missing", caps: CapNames, needs: CapNames | CapDocs, want: CapDocs},
		{name: "all missing", caps: 0, needs: CapImports | CapThrows, want: CapImports | CapThrows},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := testCase.caps.Missing(testCase.needs); got != testCase.want {
				t.Fatalf("Missing() = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestCaps_NamesCoverEveryBit(t *testing.T) {
	t.Parallel()

	every := CapLockedCalls<<1 - 1
	const wantLabels = 45
	if got := every.Names(); len(got) != wantLabels || got[len(got)-1] != "locked-calls" {
		t.Fatalf("Names() = %d labels ending %q, want %d ending locked-calls",
			len(got), got[len(got)-1], wantLabels)
	}
}

func TestCaps_Names(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		caps Caps
		want []string
	}{
		{name: "empty", caps: 0, want: nil},
		{name: "one", caps: CapFunctions, want: []string{"functions"}},
		{
			name: "bit order", caps: CapTypes | CapParams | CapComments,
			want: []string{"params", "comments", "types"},
		},
		{name: "type flows", caps: CapTypeFlows, want: []string{"type-flows"}},
		{name: "markup", caps: CapMarkup, want: []string{"markup"}},
		{
			name: "swallows, settings and nil guards",
			caps: CapSwallows | CapSettings | CapNilGuards,
			want: []string{"swallows", "settings", "nil-guards"},
		},
		{
			name: "every capability is named",
			caps: CapFunctions | CapParams | CapParamFlags | CapBlocks | CapElseAfterExit |
				CapElseBodyExit | CapNumbers | CapNames | CapDocs | CapImports | CapThrows |
				CapComments | CapTypes | CapResults | CapRest | CapCalls | CapRefs | CapFields |
				CapFingerprint | CapTestFuncs | CapTypeDerived | CapFirstStatement |
				CapClosures | CapNameRoles | CapSends,
			want: []string{
				"functions", "params", "param-flags", "blocks", "else-after-exit",
				"else-body-exit", "numbers", "names", "docs", "imports", "throws", "comments",
				"types", "results", "rest", "calls", "refs", "fields", "fingerprint",
				"test-funcs", "type-derived", "first-statement", "closures", "name-roles",
				"sends",
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := testCase.caps.Names(); !slices.Equal(got, testCase.want) {
				t.Fatalf("Names() = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestCaps_SurvivesParseError(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		caps Caps
		want bool
	}{
		{name: "none", caps: 0, want: false},
		{name: "comments", caps: CapComments, want: true},
		{name: "header", caps: CapHeader, want: true},
		{name: "header and imports", caps: CapHeader | CapImports, want: false},
		{name: "names", caps: CapNames, want: false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := testCase.caps.SurvivesParseError(); got != testCase.want {
				t.Fatalf("SurvivesParseError() = %v, want %v", got, testCase.want)
			}
		})
	}
}
