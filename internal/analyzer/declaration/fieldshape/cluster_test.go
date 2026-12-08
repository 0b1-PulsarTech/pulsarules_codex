package fieldshape

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/declaration/fieldshape/mirror"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func familyOf(names ...string) scenario {
	const envelope = "owner string; mode string; limit string; zone string"
	shapes := map[string][]syntax.Shape{}
	for idx, name := range names {
		file := "acme/" + string(rune('a'+idx)) + ".go"
		shapes[file] = []syntax.Shape{typed(name, 3+idx*6, envelope+"; extra"+name+" string")}
	}
	return scenario{shapes: shapes}
}

func TestAnalyze_ClusterOfThree(t *testing.T) {
	t.Parallel()

	const message = "acme/a.go:3:Alpha, Beta and Gamma repeat the fields " +
		"owner, mode, limit, zone (acme/b.go:9, acme/c.go:15)"
	testCases := []struct {
		name  string
		scene scenario
		want  []string
	}{
		{"one finding for three twins", familyOf("Alpha", "Beta", "Gamma"), []string{message}},
		{
			"changed file anchors the cluster",
			scenario{
				shapes:  familyOf("Alpha", "Beta", "Gamma").shapes,
				changed: []string{"acme/b.go"},
			},
			[]string{
				"acme/b.go:9:Beta, Alpha and Gamma repeat the fields " +
					"owner, mode, limit, zone (acme/a.go:3, acme/c.go:15)",
			},
		},
		{
			"param off restores the pairs",
			scenario{
				shapes: familyOf("Alpha", "Beta", "Gamma").shapes,
				params: pass.ParamSet{paramClusterFindings: false},
			},
			[]string{
				"acme/a.go:3:Alpha repeats the fields owner, mode, limit, zone of Beta (acme/b.go:9)",
				"acme/a.go:3:Alpha repeats the fields owner, mode, limit, zone of Gamma (acme/c.go:15)",
				"acme/b.go:9:Beta repeats the fields owner, mode, limit, zone of Gamma (acme/c.go:15)",
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			assertFindings(t, testCase.scene, testCase.want)
		})
	}
}

func TestAnalyze_ClusterHubIsTheMostConnected(t *testing.T) {
	t.Parallel()

	scene := scenario{shapes: map[string][]syntax.Shape{
		"acme/a.go": {typed("Beta", 3, "f1 string; f2 string; f3 string; x string")},
		"acme/b.go": {
			typed("Hub", 3, "f1 string; f2 string; f3 string; f4 string; f5 string; f6 string"),
		},
		"acme/c.go": {typed("Gamma", 3, "f4 string; f5 string; f6 string; y string")},
	}}
	want := "acme/b.go:3:Hub, Beta and Gamma repeat the fields f1, f2, f3 (acme/a.go:3, acme/c.go:3)"
	assertFindings(t, scene, []string{want})
}

func stamped(name string, line int, extra string) syntax.Shape {
	return typed(name, line, "ID string; CreatedAt string; UpdatedAt string; "+extra+" string")
}

func stampedFamily(names ...string) scenario {
	shapes := map[string][]syntax.Shape{}
	for idx, name := range names {
		file := "acme/" + string(rune('a'+idx)) + ".go"
		shapes[file] = []syntax.Shape{stamped(name, 3+idx*6, "own"+name)}
	}
	return scenario{shapes: shapes}
}

func TestAnalyze_BookkeepingGroups(t *testing.T) {
	t.Parallel()

	const grouped = "acme/a.go:3:CreatedAt, UpdatedAt repeat in 3 shapes: " +
		"Alpha (acme/a.go:3), Beta (acme/b.go:9), Gamma (acme/c.go:15)"
	three := stampedFamily("Alpha", "Beta", "Gamma")
	testCases := []struct {
		name  string
		scene scenario
		want  []string
	}{
		{"three shapes, one finding, no pairs", three, []string{grouped}},
		{"two shapes are no group", stampedFamily("Alpha", "Beta"), nil},
		{
			"group param off",
			scenario{
				shapes: three.shapes,
				params: pass.ParamSet{mirror.ParamBookkeepingGroups: false},
			},
			nil,
		},
		{
			"min members raised",
			scenario{shapes: three.shapes, params: pass.ParamSet{mirror.ParamMinBookkeeping: 4}},
			nil,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			assertFindings(t, testCase.scene, testCase.want)
		})
	}
}
