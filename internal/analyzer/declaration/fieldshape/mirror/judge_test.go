package mirror

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func allOn() Settings {
	return Settings{
		SkipConverted: true, SkipPort: true, SkipLayer: true, SkipBookkeeping: true,
		SkipRoleSuffix: true, Suffixes: []string{"Input", "Config"},
		Bookkeeping: []string{"createdat"},
	}
}

func side(file, name string, items ...string) Side {
	made := map[string]string{}
	for _, item := range items {
		made[item] = "string"
	}
	return Side{Path: file, Package: "acme", Name: name, Items: made}
}

func linkedFlows(first, second syntax.TypeRef) *Flows {
	wanted := map[syntax.TypeRef]bool{first: true, second: true}
	file := &syntax.File{PackagePath: "acme", TypeFlows: []syntax.TypeFlow{
		{Inputs: []syntax.TypeRef{first}, Outputs: []syntax.TypeRef{second}},
	}}
	return NewFlows(slices.Values([]*syntax.File{file}), wanted)
}

func TestJudge_Intended(t *testing.T) {
	t.Parallel()

	three := map[string]bool{"owner": true, "mode": true, "limit": true}
	idOnly := map[string]bool{"id": true, "createdat": true, "owner": true}
	flows := linkedFlows(side("a.go", "Alpha").Ref(), side("a.go", "Beta").Ref())
	testCases := []struct {
		name        string
		left, right Side
		shared      map[string]bool
		flows       *Flows
		want        bool
	}{
		{
			"plain twins",
			side("a/x.go", "Alpha", "owner"),
			side("b/y.go", "Beta", "owner"),
			three,
			nil,
			false,
		},
		{"converted", side("a/x.go", "Alpha"), side("b/y.go", "Beta"), three, flows, true},
		{
			"only record fields",
			side("a/x.go", "Alpha", "p"),
			side("a/y.go", "Beta", "q"),
			idOnly,
			nil,
			true,
		},
		{"stem", side("a/x.go", "Enricher"), side("a/y.go", "EnricherConfig"), three, nil, true},
		{
			"subset in one directory",
			side(
				"a/x.go",
				"Alpha",
				"owner",
				"mode",
			),
			side("a/y.go", "Beta", "owner", "mode", "limit"),
			idOnly,
			flows,
			false,
		},
		{
			"subset with a stem",
			side("a/x.go", "Enricher", "owner"), side("a/y.go", "EnricherConfig", "owner", "mode"),
			three, nil, true,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			judge := NewJudge(allOn(), testCase.flows, 3)
			if got := judge.Intended(
				testCase.left,
				testCase.right,
				testCase.shared,
			); got != testCase.want {
				t.Fatalf("Intended = %v, want %v", got, testCase.want)
			}
		})
	}
}
