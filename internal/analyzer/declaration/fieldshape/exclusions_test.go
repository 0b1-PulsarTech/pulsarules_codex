package fieldshape

import (
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func typed(name string, line int, spec string) syntax.Shape {
	list := make([]syntax.ShapeField, 0, strings.Count(spec, ";")+1)
	for item := range strings.SplitSeq(spec, ";") {
		fieldName, typ, _ := strings.Cut(strings.TrimSpace(item), " ")
		list = append(list, field(fieldName, typ))
	}
	return shapeAt(name, line, list)
}

func contract(name string) syntax.Shape {
	shape := shapeAt(name, 1, fields("Run"))
	shape.Kind = syntax.ShapeInterface
	return shape
}

func TestAnalyze_SameNameInOtherPackages(t *testing.T) {
	t.Parallel()

	first := shapeAt("Row", 3, fields("ID", "Email", "Phone", "City", "Zip"))
	second := shapeAt("Row", 9, fields("ID", "Email", "Phone", "City", "Age"))
	apart := scenario{shapes: map[string][]syntax.Shape{
		"acme/one/row.go": {first}, "acme/two/row.go": {second},
	}}
	together := scenario{shapes: map[string][]syntax.Shape{
		"acme/one/a.go": {first}, "acme/one/b.go": {second},
	}}
	allowed := scenario{shapes: apart.shapes, params: pass.ParamSet{paramSkipSameName: false}}
	testCases := []struct {
		name  string
		scene scenario
		want  []string
	}{
		{"skipped by default", apart, nil},
		{
			"param off keeps the pair",
			allowed,
			[]string{
				"acme/one/row.go:3:Row repeats the fields ID, Email, Phone, City of Row (acme/two/row.go:9)",
			},
		},
		{
			"same package is never skipped",
			together,
			[]string{
				"acme/one/a.go:3:Row repeats the fields ID, Email, Phone, City of Row (acme/one/b.go:9)",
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

func TestAnalyze_DependencyOnlyOverlap(t *testing.T) {
	t.Parallel()

	deps := "projector Projector; tracer trace.Tracer; logger *slog.Logger; "
	picks := "pick Picker; load Loader; save Saver; "
	funcs := "a func() error; b func(int) bool; c func(); "
	plain := "tracer trace.Tracer; logger *slog.Logger; name string; "
	pair := func(path, spec string) scenario {
		return scenario{shapes: map[string][]syntax.Shape{path: {
			typed("Alpha", 3, spec+"x string"), typed("Beta", 9, spec+"y int"),
		}}}
	}
	byInterface := pair("acme/a.go", picks)
	byInterface.shapes["acme/c.go"] = []syntax.Shape{
		contract("Picker"), contract("Loader"), contract("Saver"),
	}
	off := pair("acme/a.go", deps)
	off.params = pass.ParamSet{paramSkipDependencies: false}
	testCases := []struct {
		name  string
		scene scenario
		want  []string
	}{
		{"role named types", pair("acme/a.go", deps), nil},
		{"param off keeps the pair", off, []string{
			"acme/a.go:3:Alpha repeats the fields projector, tracer, logger of Beta (acme/a.go:9)",
		}},
		{"declared interfaces", byInterface, nil},
		{"func types", pair("acme/a.go", funcs), nil},
		{"one plain field keeps the pair", pair("acme/a.go", plain), []string{
			"acme/a.go:3:Alpha repeats the fields tracer, logger, name of Beta (acme/a.go:9)",
		}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			assertFindings(t, testCase.scene, testCase.want)
		})
	}
}
