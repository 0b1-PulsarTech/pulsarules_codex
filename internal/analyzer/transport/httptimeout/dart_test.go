package httptimeout

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/dartfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
)

func TestAnalyzeDart(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{
			name: "package level and client calls",
			files: map[string]string{"lib/a.dart": "import 'package:http/http.dart' as http;\n\n" +
				"Future<void> run(Uri u) async {\n  await http.get(u);\n  await http.post(u, body: 'x');\n" +
				"  final client = http.Client();\n  await client.get(u);\n  await other.get(u);\n}\n"},
			want: []string{"lib/a.dart:4", "lib/a.dart:5", "lib/a.dart:7"},
		},
		{
			name: "timeout chained",
			files: map[string]string{"lib/a.dart": "import 'package:http/http.dart' as http;\n\n" +
				"Future<void> run(Uri u) async {\n" +
				"  await http.get(u).timeout(const Duration(seconds: 3));\n" +
				"  final client = http.Client();\n  await client.get(u).timeout(const Duration(seconds: 3));\n}\n"},
		},
		{
			name: "test file and marker",
			files: map[string]string{
				"test/a_test.dart": "import 'package:http/http.dart' as http;\nFuture<void> f(Uri u) => http.get(u);\n",
				"lib/b.dart": "import 'package:http/http.dart' as http;\n\nFuture<void> f(Uri u) async {\n" +
					"  // pulsarules:streaming sse feed\n  await http.get(u);\n}\n",
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			ctx := dartfixture.Context(t, testCase.files)
			got := langfixture.Spots(NewAnalyzer().Analyze(ctx))
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("findings = %v, want %v", got, testCase.want)
			}
		})
	}
}
