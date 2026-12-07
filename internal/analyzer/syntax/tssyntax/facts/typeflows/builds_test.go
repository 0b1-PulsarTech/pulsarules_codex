package typeflows

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestCollect_Builds(t *testing.T) {
	t.Parallel()

	testCases := []flowCase{
		{
			name: "new expression",
			body: "function make(row: Row) { return new Order(row); }\n",
			want: []syntax.TypeFlow{
				{
					Func:   "make",
					Line:   3,
					Inputs: []syntax.TypeRef{mod("Row")},
					Builds: []syntax.TypeRef{mod("Order")},
				},
			},
		},
		{
			name: "new on a namespace import and a global",
			body: "function make() { new ns.Tag(); return new Map(); }\n",
			want: []syntax.TypeFlow{
				{Func: "make", Line: 3, Builds: []syntax.TypeRef{{Package: "lib", Name: "Tag"}}},
			},
		},
		{
			name: "satisfies and as on an object literal",
			body: "function make() {\n  const first = { a: 1 } satisfies Order;\n  return ({ b: 2 }) as Row;\n}\n",
			want: []syntax.TypeFlow{
				{Func: "make", Line: 3, Builds: []syntax.TypeRef{mod("Order"), mod("Row")}},
			},
		},
		{
			name: "typed variable",
			body: "function make() {\n  const value: Order = { a: 1 };\n  return value;\n}\n",
			want: []syntax.TypeFlow{
				{Func: "make", Line: 3, Builds: []syntax.TypeRef{mod("Order")}},
			},
		},
		{
			name: "declared return type",
			body: "function make(): Row {\n  return { a: 1 };\n}\n",
			want: []syntax.TypeFlow{
				{
					Func:    "make",
					Line:    3,
					Outputs: []syntax.TypeRef{mod("Row")},
					Builds:  []syntax.TypeRef{mod("Row")},
				},
			},
		},
		{
			name: "arrow expression body",
			body: "const toRow = (order: Order): Row => ({ a: order.a });\n",
			want: []syntax.TypeFlow{{
				Func: "toRow", Line: 3, Inputs: []syntax.TypeRef{mod("Order")},
				Outputs: []syntax.TypeRef{mod("Row")}, Builds: []syntax.TypeRef{mod("Row")},
			}},
		},
		{
			name: "an untyped literal builds nothing",
			body: "function make() {\n  return { a: 1 };\n}\n",
		},
		{
			name: "closures count for the enclosing function",
			body: "function make(rows: Row[]) {\n  return rows.map((row) => new Order(row));\n}\n",
			want: []syntax.TypeFlow{
				{
					Func:   "make",
					Line:   3,
					Inputs: []syntax.TypeRef{mod("Row")},
					Builds: []syntax.TypeRef{mod("Order")},
				},
			},
		},
	}
	runCases(t, testCases)
}
