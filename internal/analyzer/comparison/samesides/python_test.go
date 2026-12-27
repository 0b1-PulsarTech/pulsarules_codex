package samesides

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
)

func TestAnalyzePython(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		source string
		want   []finding.Finding
	}{
		{
			name:   "property equality",
			source: "if user.id == user.id:\n    pass\n",
			want:   []finding.Finding{compareFinding("app/a.py", 1, "==", "user.id")},
		},
		{
			name:   "self inequality",
			source: "if self.total != self.total:\n    pass\n",
			want:   []finding.Finding{compareFinding("app/a.py", 1, "!=", "self.total")},
		},
		{
			name:   "identity",
			source: "node.parent is node.parent\n",
			want:   []finding.Finding{compareFinding("app/a.py", 1, "is", "node.parent")},
		},
		{
			name:   "negative identity",
			source: "node.parent is not node.parent\n",
			want:   []finding.Finding{compareFinding("app/a.py", 1, "is not", "node.parent")},
		},
		{
			name:   "assignment to parameter",
			source: "def rename(self, name):\n    name = name\n",
			want:   []finding.Finding{assignFinding("app/a.py", 2, "name")},
		},
		{
			name:   "property inside method",
			source: "class Box:\n    def same(self, other):\n        return self.id == self.id\n",
			want:   []finding.Finding{compareFinding("app/a.py", 3, "==", "self.id")},
		},
		{name: "different sides", source: "if user.id == other.id:\n    pass\n"},
		{
			name: "bare names are NaN checks",
			source: "def f(value, low):\n    a = value != value\n    b = value == value\n" +
				"    return low >= low\n",
		},
		{
			name:   "calls",
			source: "next() == next()\nuser.name() == user.name()\n",
		},
		{
			name:   "indexes",
			source: "row[0] == row[0]\nt[\" \"] > t[\"\"]\n",
		},
		{name: "literals", source: "1 == 1\n"},
		{name: "class scope", source: "class Box:\n    name = name\n"},
		{name: "module scope", source: "name = name\n"},
		{
			name:   "class inside function",
			source: "def f():\n    class Box:\n        name = name\n",
		},
		{name: "keyword argument", source: "make(name=name)\n"},
		{name: "default parameter", source: "def call(limit=limit):\n    pass\n"},
		{name: "annotated assignment", source: "total: int = total\n"},
		{name: "property assignment", source: "key.secret = key.secret\n"},
		{name: "chained comparison", source: "low < value < low\n"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := langfixture.Context(t, map[string]string{"app/a.py": testCase.source})
			checkFindings(t, NewAnalyzer().Analyze(ctx), testCase.want)
		})
	}
}
