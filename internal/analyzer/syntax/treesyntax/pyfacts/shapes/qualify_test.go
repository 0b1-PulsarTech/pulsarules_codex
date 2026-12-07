package shapes

import (
	"slices"
	"strings"
	"testing"

	ts "github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars/python"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func local(name string) syntax.TypeRef {
	return syntax.TypeRef{Package: "acme.orders.models", Name: name}
}

func ref(pkg, name string) syntax.TypeRef { return syntax.TypeRef{Package: pkg, Name: name} }

func firstAnnotation(node *ts.Node, lang *ts.Language) *ts.Node {
	if node.Type(lang) == "assignment" {
		if annotation := node.ChildByFieldName("type", lang); annotation != nil {
			return annotation
		}
	}
	for idx := range node.NamedChildCount() {
		if found := firstAnnotation(node.NamedChild(idx), lang); found != nil {
			return found
		}
	}
	return nil
}

func classify(t *testing.T, lines ...string) (syntax.TypeKind, []syntax.TypeRef) {
	t.Helper()

	source := []byte(strings.Join(lines, "\n") + "\n")
	lang := python.Language()
	tree, err := ts.NewParser(lang).ParseStrict(source)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	defer tree.Release()
	qual := NewQualifier(tree.RootNode(), lang, source, "acme/orders/models.py")
	annotation := firstAnnotation(tree.RootNode(), lang)
	if annotation == nil {
		t.Fatalf("no annotation in %q", lines)
	}
	return qual.Kind(annotation), qual.Refs(annotation)
}

type testCase struct {
	name     string
	lines    []string
	wantKind syntax.TypeKind
	wantRefs []syntax.TypeRef
}

func runCases(t *testing.T, testCases []testCase) {
	t.Helper()

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			kind, refs := classify(t, testCase.lines...)
			if kind != testCase.wantKind || !slices.Equal(refs, testCase.wantRefs) {
				t.Fatalf("got %s %v, want %s %v", kind, refs, testCase.wantKind, testCase.wantRefs)
			}
		})
	}
}

func TestQualifier_KindsAndRefs(t *testing.T) {
	t.Parallel()

	lib := []syntax.TypeRef{ref("acme.lib", "Row")}
	testCases := []testCase{
		{name: "basic", lines: []string{"x: int"}, wantKind: syntax.KindBasic},
		{
			name:     "aliased from import",
			lines:    []string{"from acme.lib import Row as Alias", "x: Alias"},
			wantKind: syntax.KindNamed, wantRefs: lib,
		},
		{
			name: "optional strips",
			lines: []string{
				"from typing import Optional",
				"from acme.lib import Row",
				"x: Optional[Row]",
			},
			wantKind: syntax.KindNamed,
			wantRefs: lib,
		},
		{
			name:     "pipe none strips",
			lines:    []string{"from acme.lib import Row", "x: Row | None"},
			wantKind: syntax.KindNamed, wantRefs: lib,
		},
		{
			name: "callable",
			lines: []string{
				"from typing import Callable",
				"from acme.lib import Row",
				"x: Callable[[Row], str]",
			},
			wantKind: syntax.KindFunc,
			wantRefs: lib,
		},
		{
			name:     "collections keep only element refs",
			lines:    []string{"from acme.lib import Row", "x: dict[str, list[Row]]"},
			wantKind: syntax.KindCollection, wantRefs: lib,
		},
		{
			name:     "forward reference string",
			lines:    []string{"from acme.lib import Row", "x: \"Row\""},
			wantKind: syntax.KindNamed, wantRefs: lib,
		},
		{
			name:     "nested forward reference",
			lines:    []string{"from acme.lib import Row", "x: list[\"Row\"]"},
			wantKind: syntax.KindCollection, wantRefs: lib,
		},
		{
			name:     "single dot relative import",
			lines:    []string{"from .items import Item", "x: Item"},
			wantKind: syntax.KindNamed,
			wantRefs: []syntax.TypeRef{ref("acme.orders.items", "Item")},
		},
		{
			name:     "double dot relative import",
			lines:    []string{"from ..shared import Money", "x: Money"},
			wantKind: syntax.KindNamed, wantRefs: []syntax.TypeRef{ref("acme.shared", "Money")},
		},
		{
			name:     "submodule imported from a package",
			lines:    []string{"from . import types", "x: types.Kind"},
			wantKind: syntax.KindNamed,
			wantRefs: []syntax.TypeRef{ref("acme.orders.types", "Kind")},
		},
		{
			name:     "module alias",
			lines:    []string{"import acme.store as store", "x: store.Store"},
			wantKind: syntax.KindNamed, wantRefs: []syntax.TypeRef{ref("acme.store", "Store")},
		},
		{
			name:     "dotted import",
			lines:    []string{"import acme.lib", "x: acme.lib.Thing"},
			wantKind: syntax.KindNamed, wantRefs: []syntax.TypeRef{ref("acme.lib", "Thing")},
		},
	}
	runCases(t, testCases)
}

func TestQualifier_SpecialForms(t *testing.T) {
	t.Parallel()

	item := []syntax.TypeRef{ref("acme.lib", "Row")}
	testCases := []testCase{
		{
			name: "local protocol is an interface",
			lines: []string{
				"from typing import Protocol",
				"class Port(Protocol): ...",
				"x: Port",
			},
			wantKind: syntax.KindInterface,
			wantRefs: []syntax.TypeRef{local("Port")},
		},
		{
			name:     "type variable gives no ref",
			lines:    []string{"from typing import TypeVar", "T = TypeVar(\"T\")", "x: T"},
			wantKind: syntax.KindOther,
		},
		{
			name:     "any",
			lines:    []string{"from typing import Any", "x: Any"},
			wantKind: syntax.KindInterface,
		},
		{
			name:     "literal gives no ref",
			lines:    []string{"from typing import Literal", "x: Literal[\"a\"]"},
			wantKind: syntax.KindOther,
		},
		{
			name: "annotated keeps the first argument",
			lines: []string{
				"from typing import Annotated",
				"from acme.lib import Row",
				"x: Annotated[Row, \"m\"]",
			},
			wantKind: syntax.KindNamed, wantRefs: item,
		},
		{
			name:     "single member union strips none",
			lines:    []string{"from typing import Union", "x: Union[int, None]"},
			wantKind: syntax.KindBasic,
		},
		{
			name:     "wide union is other",
			lines:    []string{"from typing import Union", "x: Union[int, str]"},
			wantKind: syntax.KindOther,
		},
		{
			name:     "builtin exceptions give no ref",
			lines:    []string{"x: BaseException | None"},
			wantKind: syntax.KindNamed,
		},
		{
			name:     "parenthesised wrapped annotation",
			lines:    []string{"from acme.lib import Row", "x: (", "    Row | None", ") = None"},
			wantKind: syntax.KindNamed, wantRefs: item,
		},
	}
	runCases(t, testCases)
}

func TestPackagePath(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name, path, want string
	}{
		{name: "plain module", path: "acme/orders/models.py", want: "acme.orders.models"},
		{name: "package init", path: "acme/orders/__init__.py", want: "acme.orders"},
		{name: "src layout", path: "packages/acme/src/acme/db.py", want: "acme.db"},
		{name: "top level", path: "main.py", want: "main"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := PackagePath(testCase.path); got != testCase.want {
				t.Fatalf("PackagePath(%q) = %q, want %q", testCase.path, got, testCase.want)
			}
		})
	}
}
