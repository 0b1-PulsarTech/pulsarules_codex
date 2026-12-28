package loosedict

import (
	"fmt"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/dartfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func messages(ctx *pass.Context, shapes ...any) []string {
	ctx.Config = &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
		ID: {Enabled: true, Params: map[string]any{"shapes": shapes}},
	}}
	hits := NewAnalyzer().Analyze(ctx)
	found := make([]string, 0, len(hits))
	for _, hit := range hits {
		found = append(found, fmt.Sprintf("%d %s", hit.Line, hit.Message))
	}
	return found
}

type siteCase struct {
	name, path, content string
	want                []string
}

func goSiteCases() []siteCase {
	return []siteCase{
		{
			"go field, type, method and key", "a.go",
			"package a\n\ntype Order struct {\n\tExtra map[string]any `json:\"extra\"`\n" +
				"\tRows []map[string]any\n}\ntype Bag map[string]any\ntype Port interface {\n" +
				"\tSend(in map[string]any) error\n}\ntype ByID struct{ Rows map[int]any }\n" +
				"func Load(rows map[int]any) {}\n",
			[]string{
				"12 public Load takes or returns map[int]any",
				"4 field Order.Extra holds map[string]any",
				"5 field Order.Rows holds []map[string]any",
				"11 field ByID.Rows holds map[int]any",
				"7 type Bag stands for map[string]any",
				"9 interface method Port.Send takes or returns map[string]any",
			},
		},
		{
			"go look-alikes", "a.go",
			"package a\n\ntype Order struct {\n\textra map[string]any\n\tTags map[string]string\n" +
				"\tBag Bag\n\tValue any\n}\ntype order struct{ Extra map[string]any }\n" +
				"type bag map[string]any\ntype Bag map[string]string\ntype Port interface {\n" +
				"\tsend(in map[string]any) error\n\tToMap() map[string]any\n}\n" +
				"type port interface{ Send(in map[string]any) }\n" +
				"func run() {\n\ttype Bag map[string]any\n}\n",
			nil,
		},
	}
}

func scriptSiteCases() []siteCase {
	return []siteCase{
		{
			"typescript field, type and method", "a.ts",
			"export interface Order {\n  extra: Record<string, unknown>;\n" +
				"  send(row: Record<string, unknown>): void;\n}\n" +
				"export type Bag = Record<string, unknown>;\n" +
				"export abstract class Store {\n  abstract load(): Promise<Record<string, any>>;\n" +
				"  rows: Map<number, any> = new Map();\n}\n",
			[]string{
				"2 field Order.extra holds Record<string, unknown>",
				"8 field Store.rows holds Map<number, any>",
				"5 type Bag stands for Record<string, unknown>",
				"3 interface method Order.send takes or returns Record<string, unknown>",
				"7 interface method Store.load takes or returns Promise<Record<string, any>>",
			},
		},
		{
			"typescript look-alikes", "a.ts",
			"interface Order { extra: Record<string, unknown> }\n" +
				"export interface Tags { all: Record<string, string>; toJSON(): Record<string, unknown> }\n" +
				"export class Box {\n  private extra: Record<string, unknown> = {};\n" +
				"  #rows: Record<string, unknown> = {};\n  protected all: Record<string, any> = {};\n}\n",
			nil,
		},
		{
			"typescript parameter property is judged once",
			"a.ts",
			"export class Box {\n  constructor(\n    public extra: Record<string, unknown>,\n  ) {}\n}\n",
			[]string{"2 public Box takes or returns Record<string, unknown>"},
		},
		{
			"svelte exported type", "A.svelte",
			"<script lang=\"ts\" module>\n  export type Bag = Record<string, unknown>;\n" +
				"  interface Props { extra: Record<string, unknown> }\n</script>\n",
			[]string{"2 type Bag stands for Record<string, unknown>"},
		},
	}
}

func pythonSiteCases() []siteCase {
	return []siteCase{
		{
			"python field and type", "a.py",
			"from dataclasses import dataclass\nfrom typing import Any, TypedDict\n\n" +
				"Bag = dict[str, Any]\ntype Row = dict[int, Any]\n\n@dataclass\nclass Order:\n" +
				"    extra: dict[str, Any]\n\nclass Wire(TypedDict):\n    rows: list[dict[str, Any]]\n",
			[]string{
				"9 field Order.extra holds dict[str, Any]",
				"12 field Wire.rows holds list[dict[str, Any]]",
				"4 type Bag stands for dict[str, Any]",
				"5 type Row stands for dict[int, Any]",
			},
		},
		{
			"python look-alikes", "a.py",
			"from dataclasses import dataclass\nfrom typing import Any\n\n_Bag = dict[str, Any]\n" +
				"Tags = dict[str, str]\nrows = table[0]\n\n@dataclass\nclass Order:\n" +
				"    _extra: dict[str, Any]\n    tags: dict[str, str]\n",
			nil,
		},
	}
}

func TestAnalyze_Sites(t *testing.T) {
	t.Parallel()

	for _, testCase := range slices.Concat(goSiteCases(), scriptSiteCases(), pythonSiteCases()) {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := langfixture.Context(t, map[string]string{testCase.path: testCase.content})
			if got := messages(ctx); !slices.Equal(got, testCase.want) {
				t.Fatalf("Analyze() =\n%q\nwant\n%q", got, testCase.want)
			}
		})
	}
}

func TestAnalyze_ChosenShapes(t *testing.T) {
	t.Parallel()

	const source = "package a\n\ntype Order struct{ Extra map[string]any }\ntype Bag map[string]any\n" +
		"type Port interface{ Send(in map[string]any) }\nfunc Load(rows map[int]any) {}\n" +
		"func Save(rows map[string]any) {}\ntype ByID struct{ Rows map[int]any }\n"
	const save = "7 public Save takes or returns map[string]any"
	testCases := []struct {
		name   string
		shapes []any
		want   []string
	}{
		{"only signatures", []any{"none"}, []string{save}},
		{"field", []any{"field"}, []string{save, "3 field Order.Extra holds map[string]any"}},
		{"type", []any{"type"}, []string{save, "4 type Bag stands for map[string]any"}},
		{
			"method",
			[]any{"method"},
			[]string{save, "5 interface method Port.Send takes or returns map[string]any"},
		},
		{"key", []any{"key"}, []string{"6 public Load takes or returns map[int]any", save}},
		{
			"key widens the chosen places",
			[]any{"field", "key"},
			[]string{
				"6 public Load takes or returns map[int]any", save,
				"3 field Order.Extra holds map[string]any", "8 field ByID.Rows holds map[int]any",
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := langfixture.Context(t, map[string]string{"a.go": source})
			if got := messages(ctx, testCase.shapes...); !slices.Equal(got, testCase.want) {
				t.Fatalf("Analyze() =\n%q\nwant\n%q", got, testCase.want)
			}
		})
	}
}

func TestAnalyze_DartSites(t *testing.T) {
	t.Parallel()

	const source = `typedef Bag = Map<String, Object?>;
typedef _Row = Map<String, Object?>;
class Order {
  Order(this.extra);
  final Map<String, Object?> extra;
  final Map<String, Object?> _own = const {};
  final Map<String, String> tags = const {};
}
abstract interface class Store {
  Future<void> save(Map<String, dynamic> row);
  Map<String, dynamic> toMap();
  void _keep(Map<String, dynamic> row);
}
abstract class Child extends Store {
  @override
  Future<void> save(Map<String, dynamic> row);
}
`
	ctx := dartfixture.Context(t, map[string]string{"lib/a.dart": source})
	want := []string{
		"5 field Order.extra holds Map<String, Object?>",
		"1 type Bag stands for Map<String, Object?>",
		"10 interface method Store.save takes or returns Map<String, dynamic>",
	}
	if got := messages(ctx); !slices.Equal(got, want) {
		t.Fatalf("Analyze() =\n%q\nwant\n%q", got, want)
	}
}
