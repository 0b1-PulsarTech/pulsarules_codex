package fieldshape

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/declaration/fieldshape/mirror"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func tagged(shape syntax.Shape, key string) syntax.Shape {
	for idx := range shape.Fields {
		shape.Fields[idx].Tags = []string{key}
	}
	return shape
}

func pairOf(first, second syntax.Shape) scenario {
	return scenario{shapes: map[string][]syntax.Shape{"acme/a.go": {first, second}}}
}

func TestAnalyze_GenericNamesOnly(t *testing.T) {
	t.Parallel()

	generic := pairOf(
		typed("Alpha", 3, "id string; name string; description string; x int"),
		typed("Beta", 9, "id string; name string; description string; y int"),
	)
	specific := pairOf(
		typed("Alpha", 3, "id string; name string; owner string; region string; x int"),
		typed("Beta", 9, "id string; name string; owner string; region string; y int"),
	)
	off := scenario{shapes: generic.shapes, params: pass.ParamSet{
		paramSkipGeneric: false, mirror.ParamSkipBookkeeping: false,
	}}
	testCases := []struct {
		name  string
		scene scenario
		want  []string
	}{
		{"only generic names", generic, nil},
		{"param off keeps the pair", off, []string{
			"acme/a.go:3:Alpha repeats the fields id, name, description of Beta (acme/a.go:9)",
		}},
		{"one specific name keeps the pair", specific, []string{
			"acme/a.go:3:Alpha repeats the fields id, name, owner, region of Beta (acme/a.go:9)",
		}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			assertFindings(t, testCase.scene, testCase.want)
		})
	}
}

func TestAnalyze_TaggedMirror(t *testing.T) {
	t.Parallel()

	plain := typed("Alpha", 3, "owner string; mode string; limit int; x int")
	mirror := typed("Beta", 9, "owner string; mode string; limit int; y int")
	repeats := "acme/a.go:3:Alpha repeats the fields owner, mode, limit of Beta (acme/a.go:9)"
	off := pairOf(plain, tagged(mirror, "yaml"))
	off.params = pass.ParamSet{paramSkipTagged: false}
	testCases := []struct {
		name  string
		scene scenario
		want  []string
	}{
		{
			"untagged pair",
			pairOf(plain, typed("Beta", 9, "owner string; mode string; limit int; y int")),
			[]string{repeats},
		},
		{"one side tagged", pairOf(plain, tagged(mirror, "yaml")), nil},
		{"param off keeps the pair", off, []string{repeats}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			assertFindings(t, testCase.scene, testCase.want)
		})
	}
}

func TestAnalyze_ProjectionPairs(t *testing.T) {
	t.Parallel()

	fieldList := "owner string; mode string; limit int; x int"
	runtime := typed("Beta", 9, fieldList)
	deps := pairOf(typed("Alpha", 3, fieldList), typed("BetaDeps", 9, fieldList))
	off := pairOf(typed("Alpha", 3, fieldList), typed("BetaDeps", 9, fieldList))
	off.params = pass.ParamSet{paramSkipProjections: false}
	testCases := []struct {
		name  string
		scene scenario
		want  []string
	}{
		{"projection named shape", deps, nil},
		{"plain named shape", pairOf(typed("Alpha", 3, fieldList), runtime), []string{
			"acme/a.go:3:Alpha repeats the fields owner, mode, limit, x of Beta (acme/a.go:9)",
		}},
		{"param off keeps the pair", off, []string{
			"acme/a.go:3:Alpha repeats the fields owner, mode, limit, x of BetaDeps (acme/a.go:9)",
		}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			assertFindings(t, testCase.scene, testCase.want)
		})
	}
}

func TestAnalyze_GenericNamesIncludeCodeAndType(t *testing.T) {
	t.Parallel()

	scene := pairOf(
		typed("Alpha", 3, "code string; type string; line int; x int"),
		typed("Beta", 9, "code string; type string; line int; y int"),
	)
	assertFindings(t, scene, nil)
}

func TestAnalyze_TaggedGroups(t *testing.T) {
	t.Parallel()

	keys := "trackerServer string; trackerURL string; trackerToken string; x int"
	plain := scenario{shapes: map[string][]syntax.Shape{"acme/a.go": {typed("Entry", 3, keys)}}}
	formatted := scenario{shapes: map[string][]syntax.Shape{
		"acme/a.go": {tagged(typed("Entry", 3, keys), "yaml")},
	}}
	off := scenario{shapes: formatted.shapes, params: pass.ParamSet{paramSkipTagged: false}}
	group := "acme/a.go:3:trackerServer, trackerURL, trackerToken share the prefix tracker"
	testCases := []struct {
		name  string
		scene scenario
		want  []string
	}{
		{"untagged group", plain, []string{group}},
		{"tagged group is a format key", formatted, nil},
		{"param off keeps the group", off, []string{group}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			assertFindings(t, testCase.scene, testCase.want)
		})
	}
}

func TestAnalyze_FuncAndBoundGroups(t *testing.T) {
	t.Parallel()

	hooks := "newCatalog func() int; newLoader func() int; newLogger func() int; x int"
	bounds := "maxDepth int; maxLines int; maxParams int; x int"
	shapeOf := func(fieldList string) scenario {
		return scenario{
			shapes: map[string][]syntax.Shape{"acme/a.go": {typed("Hooks", 3, fieldList)}},
		}
	}
	hooksOff := shapeOf(hooks)
	hooksOff.params = pass.ParamSet{paramSkipFuncGroups: false}
	boundsOff := shapeOf(bounds)
	boundsOff.params = pass.ParamSet{paramSkipBounds: false}
	testCases := []struct {
		name  string
		scene scenario
		want  []string
	}{
		{"callback table", shapeOf(hooks), nil},
		{"param off keeps the table", hooksOff, []string{
			"acme/a.go:3:newCatalog, newLoader, newLogger share the prefix new",
		}},
		{"bounds are not a group", shapeOf(bounds), nil},
		{"param off keeps the bounds", boundsOff, []string{
			"acme/a.go:3:maxDepth, maxLines, maxParams share the prefix max",
		}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			assertFindings(t, testCase.scene, testCase.want)
		})
	}
}
