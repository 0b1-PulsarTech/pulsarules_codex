package gitinitbranch

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
)

func TestAnalyzeScriptLanguages(t *testing.T) {
	t.Parallel()

	const tsSource = "test('a', () => {\n" +
		"  execSync('git init');\n" +
		"  execSync('git checkout main');\n" +
		"  spawnSync('git', ['init', '-b', 'main']);\n" +
		"  execFileSync('git', ['init']);\n" +
		"  execFileSync('git', ['checkout', 'main']);\n" +
		"  spawnSync('git', ['init', '--bare']);\n" +
		"});\n"
	const pySource = "def test_a():\n" +
		"    subprocess.run(['git', 'init'])\n" +
		"    subprocess.run('git init', shell=True)\n" +
		"    subprocess.run(['git', 'checkout', 'main'])\n" +
		"    subprocess.run(['git', 'init', '-b', 'main'])\n" +
		"    subprocess.run(['git', 'init', '--bare'])\n"
	testCases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{
			name:  "typescript test file",
			files: map[string]string{"src/repo.test.ts": tsSource, "src/repo.ts": tsSource},
			want:  []string{"src/repo.test.ts:2", "src/repo.test.ts:5"},
		},
		{
			name:  "javascript test file",
			files: map[string]string{"src/repo.test.js": tsSource},
			want:  []string{"src/repo.test.js:2", "src/repo.test.js:5"},
		},
		{
			name:  "python test file",
			files: map[string]string{"tests/test_repo.py": pySource, "app/repo.py": pySource},
			want:  []string{"tests/test_repo.py:2", "tests/test_repo.py:3"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := langfixture.Spots(NewAnalyzer().Analyze(langfixture.Context(t, testCase.files)))
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("findings = %v, want %v", got, testCase.want)
			}
		})
	}
}
