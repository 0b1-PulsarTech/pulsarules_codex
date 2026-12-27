package baseline

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func unitsWith(functions ...syntax.Function) Units {
	return func(string) (*syntax.File, bool) {
		return &syntax.File{Functions: functions}, true
	}
}

func methodScope(class, name string, line, end int) syntax.Function {
	return syntax.Function{
		Class: class, Name: name, Kind: syntax.FuncMethod, Line: line, BodyEnd: end,
	}
}

func closureScope(class, name string, line int) syntax.Function {
	return syntax.Function{
		Class: class, Name: name, Kind: syntax.FuncClosure, Line: line, BodyEnd: line,
	}
}

type closureFixtures struct {
	nested, lambdas, dartNested, plainToClosure, topClosures, namedClosures Units
}

func newClosureFixtures() closureFixtures {
	return closureFixtures{
		nested: unitsWith(
			methodScope("", "List", 1, 2), closureScope("", "closure", 2),
			methodScope("", "Remove", 3, 4), closureScope("", "closure", 4),
		),
		lambdas: unitsWith(
			methodScope("", "List", 1, 2), closureScope("", "lambda", 2),
			methodScope("", "Remove", 3, 4), closureScope("", "lambda", 4),
		),
		dartNested: unitsWith(
			methodScope("Box", "List", 1, 2), closureScope("Box", "closure", 2),
			methodScope("Box", "Remove", 3, 4), closureScope("Box", "closure", 4),
		),
		plainToClosure: unitsWith(
			methodScope("", "List", 1, 5), closureScope("", "closure", 4),
			methodScope("", "Remove", 6, 8), closureScope("", "closure", 7),
		),
		topClosures:   unitsWith(closureScope("", "closure", 1), closureScope("", "closure", 3)),
		namedClosures: unitsWith(closureScope("", "render", 1), closureScope("", "paint", 3)),
	}
}

func TestSince_Function(t *testing.T) {
	t.Parallel()

	fn := func(class, name string, line int) syntax.Function {
		return syntax.Function{Class: class, Name: name, Line: line, BodyEnd: line + 1}
	}
	source := fakeSource{"a.go": {"head", "panic(err)", "head", "panic(err)"}}
	both := unitsWith(fn("", "List", 1), fn("", "Remove", 3))
	fixtures := newClosureFixtures()
	testCases := []struct {
		name      string
		then, now Units
		past      []finding.Finding
		hits      []finding.Finding
		want      []finding.Finding
	}{
		{
			name: "another function that already existed", then: both, now: both,
			past: []finding.Finding{ctxHit("a.go", 2)}, hits: []finding.Finding{ctxHit("a.go", 4)},
			want: []finding.Finding{ctxHit("a.go", 4)},
		},
		{
			name: "the functions trade places", then: both,
			now:  unitsWith(fn("", "Remove", 1), fn("", "List", 3)),
			past: []finding.Finding{ctxHit("a.go", 2)}, hits: []finding.Finding{ctxHit("a.go", 4)},
		},
		{
			name: "one more in another function names that function", then: both, now: both,
			past: []finding.Finding{ctxHit("a.go", 4)},
			hits: []finding.Finding{ctxHit("a.go", 2), ctxHit("a.go", 4)},
			want: []finding.Finding{ctxHit("a.go", 2)},
		},
		{
			name: "a renamed function", then: unitsWith(fn("", "Old", 1)),
			now:  unitsWith(fn("", "New", 3)),
			past: []finding.Finding{ctxHit("a.go", 2)}, hits: []finding.Finding{ctxHit("a.go", 4)},
		},
		{
			name: "a part taken out to a new function",
			then: unitsWith(fn("", "List", 1)),
			now:  both,
			past: []finding.Finding{ctxHit("a.go", 2)},
			hits: []finding.Finding{ctxHit("a.go", 4)},
		},
		{
			name: "the same method of another type",
			then: unitsWith(fn("A", "Run", 1), fn("B", "Run", 3)),
			now:  unitsWith(fn("A", "Run", 1), fn("B", "Run", 3)),
			past: []finding.Finding{ctxHit("a.go", 2)},
			hits: []finding.Finding{ctxHit("a.go", 4)},
			want: []finding.Finding{ctxHit("a.go", 4)},
		},
		{
			name: "a tree without IR", then: both,
			now:  func(string) (*syntax.File, bool) { return nil, false },
			past: []finding.Finding{ctxHit("a.go", 2)}, hits: []finding.Finding{ctxHit("a.go", 4)},
		},
		{
			name: "the finding moves between closures of two methods",
			then: fixtures.nested,
			now:  fixtures.nested,
			past: []finding.Finding{ctxHit("a.go", 2)},
			hits: []finding.Finding{ctxHit("a.go", 4)},
			want: []finding.Finding{ctxHit("a.go", 4)},
		},
		{
			name: "the finding moves between lambdas of two methods",
			then: fixtures.lambdas,
			now:  fixtures.lambdas,
			past: []finding.Finding{ctxHit("a.go", 2)},
			hits: []finding.Finding{ctxHit("a.go", 4)},
			want: []finding.Finding{ctxHit("a.go", 4)},
		},
		{
			name: "the finding moves between closures of methods on a class",
			then: fixtures.dartNested, now: fixtures.dartNested,
			past: []finding.Finding{ctxHit("a.go", 2)}, hits: []finding.Finding{ctxHit("a.go", 4)},
			want: []finding.Finding{ctxHit("a.go", 4)},
		},
		{
			name: "a plain line moves into a closure of the same method",
			then: fixtures.plainToClosure, now: fixtures.plainToClosure,
			past: []finding.Finding{ctxHit("a.go", 2)}, hits: []finding.Finding{ctxHit("a.go", 4)},
		},
		{
			name: "a finding moves between top-level closures",
			then: fixtures.topClosures,
			now:  fixtures.topClosures,
			past: []finding.Finding{ctxHit("a.go", 1)},
			hits: []finding.Finding{ctxHit("a.go", 3)},
		},
		{
			name: "a named closure moves to another named closure",
			then: fixtures.namedClosures, now: fixtures.namedClosures,
			past: []finding.Finding{ctxHit("a.go", 1)}, hits: []finding.Finding{ctxHit("a.go", 3)},
			want: []finding.Finding{ctxHit("a.go", 3)},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			past := Past{Hits: testCase.past, Source: source, Units: testCase.then}
			now := Side{Hits: testCase.hits, Source: source, Units: testCase.now}
			if got := Since(past, now); !slices.Equal(got, testCase.want) {
				t.Errorf("Since() = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
