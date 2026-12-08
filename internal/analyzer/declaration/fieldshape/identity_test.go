package fieldshape

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func refField(name, typ, pkg string) syntax.ShapeField {
	return syntax.ShapeField{
		Name: name, Type: typ, Line: 1, Kind: syntax.KindNamed,
		Refs: []syntax.TypeRef{{Package: pkg, Name: typ}},
	}
}

func withKind(item syntax.ShapeField, kind syntax.TypeKind) syntax.ShapeField {
	item.Kind = kind
	return item
}

func identityPair(left, right []syntax.ShapeField) scenario {
	return scenario{shapes: map[string][]syntax.Shape{
		"acme/a.go": {shapeAt("Alpha", 3, left)}, "acme/b.go": {shapeAt("Beta", 9, right)},
	}}
}

func TestAnalyze_TypeIdentityByRefs(t *testing.T) {
	t.Parallel()

	same := []syntax.ShapeField{
		refField("Mode", "Kind", "acme/one"), refField("Owner", "Actor", "acme/one"),
		refField("Limit", "Cap", "acme/one"),
	}
	elsewhere := []syntax.ShapeField{
		refField("Mode", "Kind", "acme/two"), refField("Owner", "Actor", "acme/one"),
		refField("Limit", "Cap", "acme/one"),
	}
	testCases := []struct {
		name  string
		scene scenario
		want  []string
	}{
		{
			"one type declaration in both",
			identityPair(same, same),
			[]string{
				"acme/a.go:3:Alpha repeats the fields Mode, Owner, Limit of Beta (acme/b.go:9)",
			},
		},
		{"same type text from another package", identityPair(same, elsewhere), nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			assertFindings(t, testCase.scene, testCase.want)
		})
	}
}

func TestAnalyze_FuncKindIsADependency(t *testing.T) {
	t.Parallel()

	callbacks := []syntax.ShapeField{
		withKind(field("OnStart", "() => void"), syntax.KindFunc),
		withKind(field("OnStop", "() => void"), syntax.KindFunc),
		withKind(field("OnFail", "(err: Error) => void"), syntax.KindFunc),
	}
	assertFindings(t, identityPair(callbacks, callbacks), nil)
}
