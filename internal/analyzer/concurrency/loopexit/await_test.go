package loopexit

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/dartfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func fixture(t *testing.T, name string) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join("testdata", "await", name))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	return string(content)
}

func TestAnalyzer_Unawaited(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		build func(*testing.T, map[string]string) *pass.Context
		files map[string]string
		want  []string
	}{
		{
			name:  "Python",
			build: langfixture.Context,
			files: map[string]string{
				"app/feed.py": fixture(t, "feed.py"),
				"app/repo.py": "async def save():\n    pass\n",
			},
			want: []string{"app/feed.py:28", "app/feed.py:29", "app/feed.py:30", "app/feed.py:31"},
		},
		{
			name:  "TypeScript",
			build: langfixture.Context,
			files: map[string]string{
				"src/feed.ts": fixture(t, "feed.ts"),
				"src/repo.ts": "export async function save() {}\n",
			},
			want: []string{"src/feed.ts:12", "src/feed.ts:13", "src/feed.ts:14", "src/feed.ts:15"},
		},
		{
			name:  "Dart",
			build: dartfixture.Context,
			files: map[string]string{
				"lib/feed.dart": fixture(t, "feed.dart"),
				"lib/repo.dart": "Future<void> save() async {}\n",
			},
			want: []string{
				"lib/feed.dart:12",
				"lib/feed.dart:13",
				"lib/feed.dart:14",
				"lib/feed.dart:15",
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			hits := NewAnalyzer().Analyze(testCase.build(t, testCase.files))
			if got := langfixture.Spots(hits); !slices.Equal(got, testCase.want) {
				t.Fatalf("hits = %v, want %v", got, testCase.want)
			}
			isOther := func(hit finding.Finding) bool {
				return hit.AnalyzerID != "context-discipline/unawaited"
			}
			if slices.ContainsFunc(hits, isOther) {
				t.Fatalf("hits = %+v, want every one under the unawaited ID", hits)
			}
		})
	}
}
