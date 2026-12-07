package signatures

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
)

func TestCollect_ParamTypes(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		source string
		want   []syntax.ParamType
	}{
		{"no parameters", "package p\n\nfunc f() {}\n", nil},
		{
			"named and grouped",
			"package p\n\nfunc f(left, right int, ctx context.Context) {}\n",
			[]syntax.ParamType{
				{Name: "left", Type: "int"},
				{Name: "right", Type: "int"},
				{Name: "ctx", Type: "context.Context"},
			},
		},
		{
			"blank keeps its slot and variadic keeps its dots",
			"package p\n\nfunc f(_ context.Context, rest ...int) {}\n",
			[]syntax.ParamType{
				{Name: "_", Type: "context.Context"},
				{Name: "rest", Type: "...int"},
			},
		},
		{
			"unnamed parameters have no name",
			"package p\n\nfunc f(context.Context, string) {}\n",
			[]syntax.ParamType{{Type: "context.Context"}, {Type: "string"}},
		},
		{
			"pointer to testing",
			"package p\n\nfunc f(t *testing.T) {}\n",
			[]syntax.ParamType{{Name: "t", Type: "*testing.T"}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			funcs, _ := collect(t, testCase.source)
			if len(funcs) != 1 || !slices.Equal(funcs[0].ParamTypes, testCase.want) {
				t.Fatalf("funcs = %+v, want param types %+v", funcs, testCase.want)
			}
		})
	}
}

func TestCollect_SignatureParamTypes(t *testing.T) {
	t.Parallel()

	const source = "package p\n\n" +
		"type Loader interface{ Load(n int, ctx context.Context) }\n" +
		"type Handler func(n int, ctx context.Context)\n" +
		"var run = func(n int, ctx context.Context) {}\n" +
		"func bodiless(n int, ctx context.Context)\n"
	want := map[string]syntax.Signature{
		"Load": {
			Name: "Load",
			Line: 3,
			ParamTypes: []syntax.ParamType{
				{Name: "n", Type: "int"},
				{Name: "ctx", Type: "context.Context"},
			},
		},
		"Handler": {
			Name: "Handler",
			Line: 4,
			ParamTypes: []syntax.ParamType{
				{Name: "n", Type: "int"},
				{Name: "ctx", Type: "context.Context"},
			},
		},
		closureName: {
			Name:      closureName,
			Line:      5,
			Anonymous: true,
			ParamTypes: []syntax.ParamType{
				{Name: "n", Type: "int"},
				{Name: "ctx", Type: "context.Context"},
			},
		},
		"bodiless": {
			Name: "bodiless",
			Line: 6,
			ParamTypes: []syntax.ParamType{
				{Name: "n", Type: "int"},
				{Name: "ctx", Type: "context.Context"},
			},
		},
	}
	_, found := collect(t, source)
	if len(found) != len(want) {
		t.Fatalf("signatures = %+v, want %d", found, len(want))
	}
	for _, got := range found {
		wanted := want[got.Name]
		if got.Line != wanted.Line || got.Anonymous != wanted.Anonymous ||
			!slices.Equal(got.ParamTypes, wanted.ParamTypes) {
			t.Errorf("signature %s = %+v, want %+v", got.Name, got, wanted)
		}
	}
}

func TestClosures_ParamTypes(t *testing.T) {
	t.Parallel()

	cache := astcache.New()
	file, err := cache.Parse(
		"pkg.go",
		[]byte("package p\n\nvar run = func(ctx context.Context) {}\n"),
	)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	found := Closures(cache.FileSet(), file)
	want := []syntax.ParamType{{Name: "ctx", Type: "context.Context"}}
	if len(found) != 1 || !slices.Equal(found[0].ParamTypes, want) {
		t.Fatalf("closures = %+v, want param types %+v", found, want)
	}
}
