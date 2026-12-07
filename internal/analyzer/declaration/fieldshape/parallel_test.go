package fieldshape

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestAnalyze_RuleB(t *testing.T) {
	t.Parallel()

	moveInfo := fields("Name", "OldDir", "OldFull", "OldPkg", "NewDir", "NewFull", "NewPkg")
	mixed := append(fields("Name", "OldDir", "OldFull"), field("OldPkg", "string"))
	mixed = append(
		mixed,
		field("NewDir", "int"),
		field("NewFull", "int"),
		field("NewPkg", "string"),
	)
	withLast := append(
		fields("Name", "OldDir", "OldFull", "NewDir", "NewFull"),
		fields("LastAt", "LastBy", "LastTo")...,
	)
	bools := []syntax.ShapeField{
		field("Name", "string"), field("OldIsA", "bool"), field("OldIsB", "bool"),
		field("NewIsA", "bool"), field("NewIsB", "bool"),
	}
	testCases := []struct {
		name  string
		scene scenario
		want  []string
	}{
		{
			"parallel prefixes fold their A groups",
			one("acme/b.go", shapeAt("MoveInfo", 37, moveInfo)),
			[]string{"acme/b.go:37:Old and New repeat the fields Dir, Full, Pkg"},
		},
		{
			"two shared suffixes are enough", one("acme/b.go", shapeAt("Pair", 5,
				fields("Name", "OldDir", "OldFull", "NewDir", "NewFull"))),
			[]string{"acme/b.go:5:Old and New repeat the fields Dir, Full"},
		},
		{
			"types must match", one("acme/b.go", shapeAt("MoveInfo", 37, mixed)),
			[]string{
				"acme/b.go:37:NewDir, NewFull, NewPkg share the prefix New",
				"acme/b.go:37:OldDir, OldFull, OldPkg share the prefix Old",
			},
		},
		{
			"three prefixes form one finding", one("acme/b.go", shapeAt("Trio", 5,
				fields("Name", "AFoo", "ABar", "BFoo", "BBar", "CFoo", "CBar"))),
			[]string{"acme/b.go:5:A, B and C repeat the fields Foo, Bar"},
		},
		{
			"only the A group inside B is folded", one("acme/b.go", shapeAt("Mixed", 9, withLast)),
			[]string{
				"acme/b.go:9:LastAt, LastBy, LastTo share the prefix Last",
				"acme/b.go:9:Old and New repeat the fields Dir, Full",
			},
		},
		{"bool only parallels are skipped", one("acme/b.go", shapeAt("Flags", 5, bools)), nil},
		{
			"min_parallel raised",
			scenario{
				shapes: map[string][]syntax.Shape{"acme/b.go": {shapeAt("MoveInfo", 37, moveInfo)}},
				params: pass.ParamSet{paramMinParallel: 4},
			},
			[]string{
				"acme/b.go:37:NewDir, NewFull, NewPkg share the prefix New",
				"acme/b.go:37:OldDir, OldFull, OldPkg share the prefix Old",
			},
		},
		{
			"ignored prefix never links", scenario{
				shapes: map[string][]syntax.Shape{"acme/b.go": {shapeAt("Pair", 5,
					fields("Name", "WantDir", "WantFull", "GotDir", "GotFull"))}},
			}, nil,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			assertFindings(t, testCase.scene, testCase.want)
		})
	}
}
