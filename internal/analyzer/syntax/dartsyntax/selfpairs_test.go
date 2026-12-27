package dartsyntax

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type dartSelfPairCase struct {
	name   string
	source string
	want   []syntax.SelfPair
}

func dartComparisonCases() []dartSelfPairCase {
	return []dartSelfPairCase{
		{
			name:   "property equality",
			source: "bool same(A other) => other.id == other.id;\n",
			want:   []syntax.SelfPair{{Line: 1, Op: "==", Text: "other.id"}},
		},
		{
			name: "inside the equality operator",
			source: "class A {\n" +
				"  @override\n" +
				"  bool operator ==(Object other) => other.id == other.id;\n" +
				"}\n",
			want: []syntax.SelfPair{{Line: 3, Op: "==", Text: "other.id"}},
		},
		{
			name:   "parenthesized sides",
			source: "bool same(A other) => (other.id) == other.id;\n",
			want:   []syntax.SelfPair{{Line: 1, Op: "==", Text: "other.id"}},
		},
		{
			name:   "order comparison",
			source: "bool low(double value) => value <= value;\n",
			want:   []syntax.SelfPair{{Line: 1, Op: "<=", Text: "value", Plain: true}},
		},
		{
			name: "bare name facts are recorded",
			source: "void run(double value, int low) {\n" +
				"  var first = value != value;\n" +
				"  var second = value == value;\n" +
				"  var third = low >= low;\n" +
				"}\n",
			want: []syntax.SelfPair{
				{Line: 2, Op: "!=", Text: "value", Plain: true},
				{Line: 3, Op: "==", Text: "value", Plain: true},
				{Line: 4, Op: ">=", Text: "low", Plain: true},
			},
		},
		{
			name:   "different property",
			source: "bool same(A left, B right) => left.id == right.id;\n",
		},
		{
			name: "calls",
			source: "bool one() => next() == next();\n" +
				"bool two(A user) => user.name() == user.name();\n",
		},
		{
			name: "indexes",
			source: "bool one(List<int> row) => row[0] == row[0];\n" +
				"bool two(Map<String, int> t) => t[\" \"] > t[\"\"];\n",
		},
		{name: "literals", source: "bool one() => 1 == 1;\n"},
		{
			name:   "this in comparison",
			source: "class A {\n  bool same() => this.id == this.id;\n}\n",
		},
	}
}

func dartAssignmentScopeCases() []dartSelfPairCase {
	return []dartSelfPairCase{
		{
			name:   "assignment to parameter",
			source: "void rename(String name) {\n  name = name;\n}\n",
			want:   []syntax.SelfPair{{Line: 2, Op: "=", Text: "name", Plain: true}},
		},
		{
			name:   "local variable assignment",
			source: "void run() {\n  var count = 0;\n  count = count;\n}\n",
			want:   []syntax.SelfPair{{Line: 3, Op: "=", Text: "count", Plain: true}},
		},
		{
			name: "for declaration variable",
			source: "void run() {\n" +
				"  for (var index = 0; index < 3; index++) {\n" +
				"    index = index;\n" +
				"  }\n" +
				"}\n",
			want: []syntax.SelfPair{{Line: 3, Op: "=", Text: "index", Plain: true}},
		},
		{
			name: "for each variable",
			source: "void run(List<String> items) {\n" +
				"  for (var item in items) {\n" +
				"    item = item;\n" +
				"  }\n" +
				"}\n",
			want: []syntax.SelfPair{{Line: 3, Op: "=", Text: "item", Plain: true}},
		},
		{
			name: "catch parameter",
			source: "void run() {\n" +
				"  try {\n" +
				"    work();\n" +
				"  } catch (error) {\n" +
				"    error = error;\n" +
				"  }\n" +
				"}\n",
			want: []syntax.SelfPair{{Line: 5, Op: "=", Text: "error", Plain: true}},
		},
		{
			name: "local function",
			source: "void run() {\n" +
				"  void helper() {}\n" +
				"  helper = helper;\n" +
				"}\n",
			want: []syntax.SelfPair{{Line: 3, Op: "=", Text: "helper", Plain: true}},
		},
		{
			name: "field named parameter is local",
			source: "class User {\n" +
				"  User(String name) {\n" +
				"    name = name;\n" +
				"  }\n" +
				"}\n",
			want: []syntax.SelfPair{{Line: 3, Op: "=", Text: "name", Plain: true}},
		},
	}
}

func dartAssignmentOtherCases() []dartSelfPairCase {
	return []dartSelfPairCase{
		{
			name:   "property assignment is recorded without plain",
			source: "class Box {\n  void reset() {\n    location.href = location.href;\n  }\n}\n",
			want:   []syntax.SelfPair{{Line: 3, Op: "=", Text: "location.href", Plain: false}},
		},
		{
			name:   "list length setter",
			source: "class Box {\n  void reset(List<int> list) {\n    list.length = list.length;\n  }\n}\n",
			want:   []syntax.SelfPair{{Line: 3, Op: "=", Text: "list.length", Plain: false}},
		},
		{
			name: "field without a local calm",
			source: "class Box {\n" +
				"  var _items;\n" +
				"  void reset() {\n" +
				"    _items = _items;\n" +
				"  }\n" +
				"}\n",
			want: []syntax.SelfPair{{Line: 4, Op: "=", Text: "_items", Plain: false}},
		},
		{
			name: "field formal parameter is not local",
			source: "class User {\n" +
				"  User(this.name) {\n" +
				"    name = name;\n" +
				"  }\n" +
				"}\n",
			want: []syntax.SelfPair{{Line: 3, Op: "=", Text: "name", Plain: false}},
		},
		{
			name: "constructor initializer",
			source: "class User {\n" +
				"  String name;\n" +
				"  User(String name) : name = name;\n" +
				"}\n",
		},
		{
			name:   "named argument",
			source: "void run(String name) {\n  show(name: name);\n}\n",
		},
		{
			name:   "assignment in a declaration",
			source: "void run(String name) {\n  var copy = (name = name);\n}\n",
		},
		{
			name: "pattern variable is not local",
			source: "void run() {\n" +
				"  var (name, other) = ('', '');\n" +
				"  name = name;\n" +
				"}\n",
			want: []syntax.SelfPair{{Line: 3, Op: "=", Text: "name", Plain: false}},
		},
		{
			name: "field calms",
			source: "class Box {\n" +
				"  var name = '';\n" +
				"  void run() {\n" +
				"    name = name;\n" +
				"  }\n" +
				"}\n",
			want: []syntax.SelfPair{{Line: 4, Op: "=", Text: "name", Plain: false}},
		},
	}
}

func dartSelfPairs(t *testing.T, source string) []syntax.SelfPair {
	t.Helper()

	file := summarizeInline(t, map[string]string{"lib/a.dart": source})["lib/a.dart"]
	if file == nil || file.ParseError != "" {
		t.Fatalf("file = %+v", file)
	}
	return file.SelfPairs
}

func TestCollectSelfPairs(t *testing.T) {
	t.Parallel()

	testCases := slices.Concat(
		dartComparisonCases(),
		dartAssignmentScopeCases(),
		dartAssignmentOtherCases(),
	)
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := dartSelfPairs(t, testCase.source)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("SelfPairs = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
