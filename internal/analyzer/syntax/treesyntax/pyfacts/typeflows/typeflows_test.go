package typeflows

import (
	"slices"
	"strings"
	"testing"

	ts "github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars/python"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax/pyfacts/shapes"
)

func local(name string) syntax.TypeRef {
	return syntax.TypeRef{Package: "acme.orders.models", Name: name}
}

func lib(name string) syntax.TypeRef { return syntax.TypeRef{Package: "acme.lib", Name: name} }

func collect(t *testing.T, lines ...string) []syntax.TypeFlow {
	t.Helper()

	source := []byte(strings.Join(lines, "\n") + "\n")
	lang := python.Language()
	tree, err := ts.NewParser(lang).ParseStrict(source)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	defer tree.Release()
	qual := shapes.NewQualifier(tree.RootNode(), lang, source, "acme/orders/models.py")
	return Collect(tree.RootNode(), qual)
}

type flowKey struct {
	Func string
	Line int
	Port bool
}

func equalFlows(got, want []syntax.TypeFlow) bool {
	return slices.EqualFunc(got, want, func(left, right syntax.TypeFlow) bool {
		leftKey := flowKey{left.Func, left.Line, left.Port}
		rightKey := flowKey{right.Func, right.Line, right.Port}
		return leftKey == rightKey && slices.Equal(left.Inputs, right.Inputs) &&
			slices.Equal(left.Outputs, right.Outputs) && slices.Equal(left.Builds, right.Builds)
	})
}

type testCase struct {
	name  string
	lines []string
	want  []syntax.TypeFlow
}

func runCases(t *testing.T, testCases []testCase) {
	t.Helper()

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := collect(t, testCase.lines...)
			if !equalFlows(got, testCase.want) {
				t.Fatalf("Collect() = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestCollect_FunctionsAndPorts(t *testing.T) {
	t.Parallel()

	testCases := []testCase{{
		name: "methods functions builds and ports",
		lines: []string{
			"from acme.lib import Row, Out",
			"from typing import Protocol, Optional",
			"from abc import ABC, abstractmethod",
			"",
			"class Order:",
			"    @classmethod",
			"    def from_row(cls, row: Row) -> \"Order\":",
			"        return Order(row.id)",
			"",
			"    def to_out(self, flag: bool = False) -> Optional[Out]:",
			"        return Out()",
			"",
			"    @staticmethod",
			"    def make(raw: Row) -> Out: ...",
			"",
			"def convert(row: Row, n: int) -> tuple[Order, Out]:",
			"    handler = lambda: Order()",
			"    return Order(), Out(), ValueError(\"x\")",
			"",
			"class Store(Protocol):",
			"    def save(self, item: Order) -> Out: ...",
			"",
			"class Base(ABC):",
			"    @abstractmethod",
			"    def load(self, key: str) -> Order: ...",
			"    def helper(self) -> None: ...",
		},
		want: []syntax.TypeFlow{
			{
				Func: "Order.from_row", Line: 7, Inputs: []syntax.TypeRef{lib("Row")},
				Outputs: []syntax.TypeRef{local("Order")}, Builds: []syntax.TypeRef{local("Order")},
			},
			{
				Func: "Order.to_out", Line: 10, Inputs: []syntax.TypeRef{local("Order")},
				Outputs: []syntax.TypeRef{lib("Out")}, Builds: []syntax.TypeRef{lib("Out")},
			},
			{
				Func: "Order.make", Line: 14, Inputs: []syntax.TypeRef{lib("Row")},
				Outputs: []syntax.TypeRef{lib("Out")},
			},
			{
				Func: "convert", Line: 16, Inputs: []syntax.TypeRef{lib("Row")},
				Outputs: []syntax.TypeRef{local("Order"), lib("Out")},
				Builds:  []syntax.TypeRef{local("Order"), lib("Out")},
			},
			{
				Func: "Store.save", Line: 21, Port: true,
				Inputs: []syntax.TypeRef{local("Order")}, Outputs: []syntax.TypeRef{lib("Out")},
			},
			{
				Func: "Base.load", Line: 25, Port: true, Outputs: []syntax.TypeRef{local("Order")},
			},
			{Func: "Base.helper", Line: 26, Inputs: []syntax.TypeRef{local("Base")}},
		},
	}}
	runCases(t, testCases)
}

func TestCollect_Resolution(t *testing.T) {
	t.Parallel()

	testCases := []testCase{
		{
			name: "relative imports cls call nested def and module attribute build",
			lines: []string{
				"import acme.store as store",
				"from .rows import Row",
				"",
				"class Order:",
				"    @classmethod",
				"    def from_row(cls, row: Row):",
				"        return cls()",
				"",
				"def run(repo: store.Repo) -> None:",
				"    def inner(item: Row) -> Row: ...",
				"    store.Receipt()",
			},
			want: []syntax.TypeFlow{
				{
					Func: "Order.from_row", Line: 6,
					Inputs: []syntax.TypeRef{{Package: "acme.orders.rows", Name: "Row"}},
					Builds: []syntax.TypeRef{local("Order")},
				},
				{
					Func: "run", Line: 9,
					Inputs: []syntax.TypeRef{{Package: "acme.store", Name: "Repo"}},
					Builds: []syntax.TypeRef{{Package: "acme.store", Name: "Receipt"}},
				},
			},
		},
		{
			name: "async method type variable and optional union",
			lines: []string{
				"from typing import TypeVar",
				"from acme.lib import Row",
				"",
				"T = TypeVar(\"T\")",
				"",
				"class Repo:",
				"    async def fetch(self, key: T, row: Row | None) -> \"Row\": ...",
			},
			want: []syntax.TypeFlow{{
				Func: "Repo.fetch", Line: 7,
				Inputs:  []syntax.TypeRef{local("Repo"), lib("Row")},
				Outputs: []syntax.TypeRef{lib("Row")},
			}},
		},
		{name: "no functions", lines: []string{"X = 1"}},
	}
	runCases(t, testCases)
}
