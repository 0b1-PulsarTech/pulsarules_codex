package shapes

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
)

const localPkg = "example.test/acme/svc/orders"

func fieldOf(t *testing.T, src string) syntax.ShapeField {
	t.Helper()

	cache := astcache.New()
	file, err := cache.Parse("pkg.go", []byte(src))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	found := Collect(cache.FileSet(), file, localPkg)
	if len(found) != 1 || len(found[0].Fields) == 0 {
		t.Fatalf("Collect() = %+v, want one shape with fields", found)
	}
	return found[0].Fields[0]
}

func local(name string) syntax.TypeRef { return syntax.TypeRef{Package: localPkg, Name: name} }

func lib(name string) syntax.TypeRef {
	return syntax.TypeRef{Package: "example.test/acme/lib", Name: name}
}

func TestCollect_KindAndRefs(t *testing.T) {
	t.Parallel()

	const head = "package p\n\nimport lib \"example.test/acme/lib\"\n\n"
	testCases := []kindCase{
		{
			name: "local type", src: "package p\n\ntype A struct{ F Local }\n",
			wantKind: syntax.KindNamed, wantRefs: []syntax.TypeRef{local("Local")},
		},
		{
			name: "default import name", src: head + "type A struct{ F lib.T }\n",
			wantKind: syntax.KindNamed, wantRefs: []syntax.TypeRef{lib("T")},
		},
		{
			name:     "import alias",
			src:      "package p\n\nimport other \"example.test/acme/lib\"\n\ntype A struct{ F other.T }\n",
			wantKind: syntax.KindNamed,
			wantRefs: []syntax.TypeRef{lib("T")},
		},
		{
			name:     "major version suffix is skipped",
			src:      "package p\n\nimport \"example.test/acme/lib/v2\"\n\ntype A struct{ F lib.T }\n",
			wantKind: syntax.KindNamed,
			wantRefs: []syntax.TypeRef{{Package: "example.test/acme/lib/v2", Name: "T"}},
		},
	}
	runKindCases(t, testCases)
}

func TestCollect_KindOfComposites(t *testing.T) {
	t.Parallel()

	const head = "package p\n\nimport lib \"example.test/acme/lib\"\n\n"
	testCases := []kindCase{
		{
			name: "pointer strips to the named kind", src: head + "type A struct{ F *lib.T }\n",
			wantKind: syntax.KindNamed, wantRefs: []syntax.TypeRef{lib("T")},
		},
		{
			name: "slice", src: head + "type A struct{ F []lib.T }\n",
			wantKind: syntax.KindCollection, wantRefs: []syntax.TypeRef{lib("T")},
		},
		{
			name:     "map keys and values are deduplicated",
			src:      head + "type A struct{ F map[Local]map[lib.K]Local }\n",
			wantKind: syntax.KindCollection,
			wantRefs: []syntax.TypeRef{local("Local"), lib("K")},
		},
		{
			name: "chan", src: head + "type A struct{ F chan lib.T }\n",
			wantKind: syntax.KindCollection, wantRefs: []syntax.TypeRef{lib("T")},
		},
		{
			name: "generic arguments", src: head + "type A struct{ F Box[lib.T] }\n",
			wantKind: syntax.KindNamed, wantRefs: []syntax.TypeRef{local("Box"), lib("T")},
		},
		{
			name: "func", src: head + "type A struct{ F func(lib.A) lib.B }\n",
			wantKind: syntax.KindFunc, wantRefs: []syntax.TypeRef{lib("A"), lib("B")},
		},
		{
			name:     "interface skips method names",
			src:      head + "type A struct{ F interface{ Run(lib.A) } }\n",
			wantKind: syntax.KindInterface, wantRefs: []syntax.TypeRef{lib("A")},
		},
		{
			name:     "basic",
			src:      "package p\n\ntype A struct{ F string }\n",
			wantKind: syntax.KindBasic,
		},
		{
			name:     "error",
			src:      "package p\n\ntype A struct{ F error }\n",
			wantKind: syntax.KindInterface,
		},
		{
			name: "type parameter", src: "package p\n\ntype A[K any] struct{ F K }\n",
			wantKind: syntax.KindOther,
		},
		{
			name: "anonymous struct", src: head + "type A struct{ F struct{ X lib.T } }\n",
			wantKind: syntax.KindOther, wantRefs: []syntax.TypeRef{lib("T")},
		},
		{
			name: "embedded selector", src: head + "type A struct{ lib.T }\n",
			wantKind: syntax.KindNamed, wantRefs: []syntax.TypeRef{lib("T")},
		},
	}
	runKindCases(t, testCases)
}

type kindCase struct {
	name     string
	src      string
	wantKind syntax.TypeKind
	wantRefs []syntax.TypeRef
}

func runKindCases(t *testing.T, testCases []kindCase) {
	t.Helper()

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := fieldOf(t, testCase.src)
			if got.Kind != testCase.wantKind || !slices.Equal(got.Refs, testCase.wantRefs) {
				t.Fatalf("Kind, Refs = %q %v, want %q %v",
					got.Kind, got.Refs, testCase.wantKind, testCase.wantRefs)
			}
		})
	}
}
