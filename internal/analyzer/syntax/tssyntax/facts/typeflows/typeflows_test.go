package typeflows

import (
	"slices"
	"testing"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/core"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/tsparse"
)

func local(name string) syntax.TypeRef { return syntax.TypeRef{Name: name} }

func mod(name string) syntax.TypeRef { return syntax.TypeRef{Package: "./m", Name: name} }

func collect(t *testing.T, body string) []syntax.TypeFlow {
	t.Helper()

	text := "import { Order, Row } from './m';\nimport * as ns from 'lib';\n" + body
	return Collect(tsparse.Parse(text, core.ScriptKindTS), text)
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

type flowCase struct {
	name string
	body string
	want []syntax.TypeFlow
}

func runCases(t *testing.T, testCases []flowCase) {
	t.Helper()

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := collect(t, testCase.body)
			if !equalFlows(got, testCase.want) {
				t.Fatalf("Collect() = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestCollect_Signatures(t *testing.T) {
	t.Parallel()

	testCases := []flowCase{
		{
			name: "function params and return",
			body: "export function pay(order: Order, n: number): Row { return load(n); }\n",
			want: []syntax.TypeFlow{
				{
					Func:    "pay",
					Line:    3,
					Inputs:  []syntax.TypeRef{mod("Order")},
					Outputs: []syntax.TypeRef{mod("Row")},
				},
			},
		},
		{
			name: "a promise return exposes its argument",
			body: "async function pay(): Promise<Row> { return load(); }\n",
			want: []syntax.TypeFlow{{Func: "pay", Line: 3, Outputs: []syntax.TypeRef{mod("Row")}}},
		},
		{
			name: "method has the class as its receiver",
			body: "class Svc {\n  load(id: string): Order { return get(id); }\n  static make(row: Row): Svc { return get(row); }\n}\n",
			want: []syntax.TypeFlow{
				{
					Func:    "Svc.load",
					Line:    4,
					Inputs:  []syntax.TypeRef{local("Svc")},
					Outputs: []syntax.TypeRef{mod("Order")},
				},
				{
					Func:    "Svc.make",
					Line:    5,
					Inputs:  []syntax.TypeRef{mod("Row")},
					Outputs: []syntax.TypeRef{local("Svc")},
				},
			},
		},
		{
			name: "constructor builds its class",
			body: "class Svc {\n  constructor(row: Row) {}\n}\n",
			want: []syntax.TypeFlow{
				{
					Func:   "Svc.constructor",
					Line:   4,
					Inputs: []syntax.TypeRef{mod("Row")},
					Builds: []syntax.TypeRef{local("Svc")},
				},
			},
		},
		{
			name: "arrow bound to a const",
			body: "const toRow = (order: Order): Row => load(order);\n",
			want: []syntax.TypeFlow{
				{
					Func:    "toRow",
					Line:    3,
					Inputs:  []syntax.TypeRef{mod("Order")},
					Outputs: []syntax.TypeRef{mod("Row")},
				},
			},
		},
		{
			name: "a flow with no named type is dropped",
			body: "function id<Item>(value: Item): Item { return value; }\nfunction n(a: number) {}\n",
		},
		{
			name: "overloads and anonymous callbacks are not flows",
			body: "function f(a: Order): void;\nfunction f(a: Row): void {}\nrun((order: Order) => order);\n",
			want: []syntax.TypeFlow{{Func: "f", Line: 4, Inputs: []syntax.TypeRef{mod("Row")}}},
		},
	}
	runCases(t, testCases)
}

func TestCollect_Ports(t *testing.T) {
	t.Parallel()

	testCases := []flowCase{
		{
			name: "interface method signatures are ports",
			body: "interface Repo {\n  find(id: string): Order;\n  save(order: Row): void;\n  field: { inner(a: Order): Row };\n}\n",
			want: []syntax.TypeFlow{
				{Func: "Repo.find", Line: 4, Port: true, Outputs: []syntax.TypeRef{mod("Order")}},
				{Func: "Repo.save", Line: 5, Port: true, Inputs: []syntax.TypeRef{mod("Row")}},
			},
		},
	}
	runCases(t, testCases)
}
