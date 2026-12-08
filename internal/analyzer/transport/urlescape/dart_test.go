package urlescape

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
			name: "interpolated id into uri parse",
			files: map[string]string{
				"lib/a.dart": "Uri build(String id) {\n  return Uri.parse('https://h/v1/$id/x');\n}\n" +
					"Uri other(String id) => Uri.parse('${base}/v1/${id}');\n",
			},
			want: []string{"lib/a.dart:2", "lib/a.dart:4"},
		},
		{
			name: "escaped, numeric and query values",
			files: map[string]string{"lib/a.dart": "Uri build(String id, int num) {\n" +
				"  Uri.parse('https://h/v1/${Uri.encodeComponent(id)}');\n  Uri.parse('https://h/v1/$num');\n" +
				"  Uri.parse('https://h/v1?id=$id');\n  return Uri.parse('$base/v1');\n}\n"},
		},
		{
			name: "uri constructor path",
			files: map[string]string{
				"lib/a.dart": "Uri build(String id) {\n  return Uri(scheme: 'https', host: 'h', path: '/v1/$id');\n}\n",
			},
			want: []string{"lib/a.dart:2"},
		},
		{
			name: "test file",
			files: map[string]string{
				"test/a_test.dart": "Uri build(String id) => Uri.parse('https://h/v1/$id');\n",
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
