package samesides

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/dartfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
)

func TestAnalyzeDart(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		source string
		want   []finding.Finding
	}{
		{
			name:   "property equality",
			source: "bool same(A other) => other.id == other.id;\n",
			want:   []finding.Finding{compareFinding("lib/a.dart", 1, "==", "other.id")},
		},
		{
			name: "inside the equality operator",
			source: "class A {\n" +
				"  @override\n" +
				"  bool operator ==(Object other) => other.id == other.id;\n" +
				"}\n",
			want: []finding.Finding{compareFinding("lib/a.dart", 3, "==", "other.id")},
		},
		{
			name:   "assignment to parameter",
			source: "void rename(String name) {\n  name = name;\n}\n",
			want:   []finding.Finding{assignFinding("lib/a.dart", 2, "name")},
		},
		{
			name:   "local variable assignment",
			source: "void run() {\n  var count = 0;\n  count = count;\n}\n",
			want:   []finding.Finding{assignFinding("lib/a.dart", 3, "count")},
		},
		{name: "different sides", source: "bool same(A left, B right) => left.id == right.id;\n"},
		{
			name: "bare names are NaN checks",
			source: "void run(double value, int low) {\n  var first = value != value;\n" +
				"  var second = value == value;\n  var third = low >= low;\n}\n",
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
			name:   "field without a local",
			source: "class Box {\n  var _items;\n  void reset() {\n    _items = _items;\n  }\n}\n",
		},
		{
			name: "list length setter",
			source: "class Box {\n  void reset(List<int> list) {\n    list.length = list.length;\n" +
				"  }\n}\n",
		},
		{
			name:   "constructor initializer",
			source: "class User {\n  String name;\n  User(String name) : name = name;\n}\n",
		},
		{
			name:   "field formal parameter",
			source: "class User {\n  User(this.name) {\n    name = name;\n  }\n}\n",
		},
		{
			name:   "named argument",
			source: "void run(String name) {\n  show(name: name);\n}\n",
		},
		{
			name:   "this comparison",
			source: "class A {\n  bool same() => this.id == this.id;\n}\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := dartfixture.Context(t, map[string]string{"lib/a.dart": testCase.source})
			checkFindings(t, NewAnalyzer().Analyze(ctx), testCase.want)
		})
	}
}
