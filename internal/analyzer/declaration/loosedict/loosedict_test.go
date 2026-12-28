package loosedict

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/dartfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func TestAnalyze(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		path    string
		content string
		want    []string
	}{
		{
			"go loose maps", "a.go",
			"package a\n\nfunc Load(extra map[string]any) error { return nil }\n" +
				"func List() ([]map[string]interface{}, error) { return nil, nil }\n" +
				"func (store *Store) Put(row map[string]any) {}\n",
			[]string{"a.go:3", "a.go:4", "a.go:5"},
		},
		{
			"go typed, private and serializer",
			"a.go",
			"package a\n\nfunc Load(extra map[string]string) {}\nfunc load(extra map[string]any) {}\n" +
				"func (store *store) Put(row map[string]any) {}\n" +
				"func (row Row) ToMap() map[string]any { return nil }\n" +
				"func Print(value any, rest ...any) {}\n",
			nil,
		},
		{
			"go boundary",
			"internal/transport/a.go",
			"package a\n\nfunc Load(extra map[string]any) {}\n",
			nil,
		},
		{
			"go codec verbs", "a.go",
			"package a\n\nfunc DecodeMap(text string) map[string]any { return nil }\n" +
				"func Unmarshal(text string) map[string]any { return nil }\n" +
				"func Encoder(row map[string]any) {}\n",
			[]string{"a.go:5"},
		},
		{
			"names that end in json", "a.go",
			"package a\n\nfunc RowJSON(row map[string]any) {}\n" +
				"func Json() map[string]any { return nil }\n" +
				"func JsonStore(row map[string]any) {}\n",
			[]string{"a.go:5"},
		},
		{
			"python name that ends in json", "a.py",
			"def error_json(row: dict) -> dict:\n    return {}\n", nil,
		},
		{
			"route module", "web/src/routes/chat/thread.ts",
			"export function load(extra: Record<string, any>): void {}\n", nil,
		},
		{"go test", "a_test.go", "package a\n\nfunc Load(extra map[string]any) {}\n", nil},
		{
			"python loose dicts", "a.py",
			"def load(extra: dict) -> int:\n    return 1\n" +
				"def rows(limit: int) -> list[dict[str, Any]]:\n    return []\n" +
				"class Repo:\n    def __init__(self, conf: Mapping[str, object] | None):\n        pass\n" +
				"    def put(self, row: Optional[Dict]):\n        pass\n" +
				"def late(row: \"dict[str, typing.Any]\"):\n    pass\n",
			[]string{"a.py:1", "a.py:10", "a.py:3", "a.py:6", "a.py:8"},
		},
		{
			"python typed, private, nested and serializer",
			"a.py",
			"def load(extra: dict[str, int], row: OrderDict, **rest: Any) -> dict[str, list[Any]]:\n" +
				"    def inner(row: dict):\n        pass\n    return {}\n" +
				"def _load(extra: dict):\n    pass\nclass _Repo:\n    def put(self, row: dict):\n        pass\n" +
				"class Row:\n    def to_dict(self) -> dict[str, Any]:\n        return {}\n",
			nil,
		},
		{
			"typescript loose records", "a.ts",
			"export function load(extra: Record<string, any>): void {}\n" +
				"export async function rows(): Promise<Record<string, unknown>[]> { return []; }\n" +
				"export const save = (row: { [key: string]: unknown }): void => {};\n" +
				"export class Repo {\n  put(row: Map<string, any>): void {}\n}\n",
			[]string{"a.ts:1", "a.ts:2", "a.ts:3", "a.ts:5"},
		},
		{
			"typescript typed and private",
			"a.ts",
			"export function load(extra: Record<string, Row>): Map<string, any[]> { return rows; }\n" +
				"function hide(row: Record<string, any>): void {}\n" +
				"class Hidden {\n  put(row: Record<string, any>): void {}\n}\n" +
				"export class Repo {\n  private put(row: Record<string, any>): void {}\n" +
				"  toJSON(): Record<string, unknown> { return {}; }\n}\n",
			nil,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := langfixture.Context(t, map[string]string{testCase.path: testCase.content})
			hits := NewAnalyzer().Analyze(ctx)
			got := langfixture.Spots(hits)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("Analyze() = %v, want %v", got, testCase.want)
			}
			for _, hit := range hits {
				if hit.Severity != finding.SeverityReminder || !hit.IsReminder {
					t.Errorf("finding = %+v, want a reminder", hit)
				}
			}
		})
	}
}

func TestAnalyze_Dart(t *testing.T) {
	t.Parallel()

	const source = `Map<String, dynamic> load(String id) => {};
void put(Map row, Map<String, int> counts) {}
Map<String, int> counts() => {};
void _hide(Map<String, dynamic> row) {}
class Repo {
  Future<List<Map<String, Object?>>> rows() async => [];
  @override
  void replace(Map row) {}
  void _drop(Map row) {}
  factory Repo.fromJson(Map<String, dynamic> json) => Repo();
}
class _Hidden {
  void put(Map row) {}
}
Map<String, Object?> rosterCellJson(Row row) => {};
Map<String, Object?> jsonOrder(Row row) => {};
`
	ctx := dartfixture.Context(t, map[string]string{"lib/a.dart": source})
	got := langfixture.Spots(NewAnalyzer().Analyze(ctx))
	want := []string{"lib/a.dart:1", "lib/a.dart:16", "lib/a.dart:2", "lib/a.dart:6"}
	if !slices.Equal(got, want) {
		t.Fatalf("Analyze() = %v, want %v", got, want)
	}
}

func TestAnalyze_SkipsGenerated(t *testing.T) {
	t.Parallel()

	ctx := langfixture.Context(t, map[string]string{
		"a.py": "def load(extra: dict) -> int:\n    return 1\n",
	})
	ctx.ChangedFiles = []pass.FileChange{{Path: "a.py", Extension: ".py", Generated: true}}
	if got := NewAnalyzer().Analyze(ctx); len(got) != 0 {
		t.Fatalf("Analyze() = %v, want none", got)
	}
}
