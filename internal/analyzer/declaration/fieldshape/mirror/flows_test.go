package mirror

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestFlows_PortAndConversions(t *testing.T) {
	t.Parallel()

	one := syntax.TypeRef{Package: "acme/one", Name: "Booking"}
	two := syntax.TypeRef{Package: "acme/two", Name: "Slot"}
	other := syntax.TypeRef{Package: "acme/two", Name: "Stray"}
	wanted := map[syntax.TypeRef]bool{one: true, two: true}
	files := []*syntax.File{{PackagePath: "acme/one", TypeFlows: []syntax.TypeFlow{
		{Port: true, Inputs: []syntax.TypeRef{one, other}},
		{Inputs: []syntax.TypeRef{one}, Builds: []syntax.TypeRef{two, other}},
	}}}
	index := NewFlows(slices.Values(files), wanted)
	testCases := []struct {
		name string
		got  bool
		want bool
	}{
		{"port declared in its own package", index.Port(one, two), true},
		{"port of a foreign package ref", index.Port(two, other), false},
		{"input builds output", index.Converted(one, two), true},
		{"link is symmetric", index.Converted(two, one), true},
		{"unwanted refs are not indexed", index.Converted(one, other), false},
		{"nil index", (*Flows)(nil).Converted(one, two), false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if testCase.got != testCase.want {
				t.Fatalf("got %v, want %v", testCase.got, testCase.want)
			}
		})
	}
}
