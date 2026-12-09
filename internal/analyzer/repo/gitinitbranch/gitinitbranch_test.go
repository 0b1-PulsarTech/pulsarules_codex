package gitinitbranch

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/corpustest"
)

func TestAnalyze(t *testing.T) {
	t.Parallel()

	const head = "package acme\n\nimport \"os/exec\"\n\nfunc run() {\n"
	testCases := []struct {
		name string
		path string
		body string
		want int
	}{
		{
			"exec init without branch",
			"/work/acme/a_test.go",
			`exec.Command("git", "init", "-q")`,
			1,
		},
		{
			"exec init with -b",
			"/work/acme/a_test.go",
			`exec.Command("git", "init", "-b", "main")`,
			0,
		},
		{
			"exec init with initial-branch",
			"/work/acme/a_test.go",
			`exec.Command("git", "init", "--initial-branch=main")`,
			0,
		},
		{"helper named git", "/work/acme/a_test.go", `gitIn("/work/acme", "init")`, 1},
		{"other git command", "/work/acme/a_test.go", `exec.Command("git", "status")`, 0},
		{"non-test file", "/work/acme/a.go", `exec.Command("git", "init")`, 0},
		{"init of another tool", "/work/acme/a_test.go", `exec.Command("npm", "init")`, 0},
		{
			"commit message init",
			"/work/acme/a_test.go",
			`exec.Command("git", "commit", "-m", "init")`,
			0,
		},
		{
			"helper commit message init",
			"/work/acme/a_test.go",
			`gitIn("/work/acme", "commit", "-m", "init")`,
			0,
		},
		{"bare init", "/work/acme/a_test.go", `exec.Command("git", "init", "--bare")`, 0},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			source := head + "\t_ = " + testCase.body + "\n\t_ = exec.Command(\"git\", \"branch\")\n" + tail
			if got := countFindings(t, testCase.path, source); got != testCase.want {
				t.Fatalf("findings = %d, want %d", got, testCase.want)
			}
		})
	}
}

func TestAnalyzeWithoutLaterBranch(t *testing.T) {
	t.Parallel()

	const head = "package acme\n\nimport \"os/exec\"\n\nfunc run() {\n"
	testCases := []struct {
		name string
		body string
		next string
		want int
	}{
		{"init alone", `exec.Command("git", "init", "-q")`, "", 0},
		{"unrelated call after", `exec.Command("git", "init")`, `exec.Command("git", "status")`, 0},
		{"branch named before", `exec.Command("git", "branch")`, `exec.Command("git", "init")`, 0},
		{"branch named after", `exec.Command("git", "init")`, `exec.Command("git", "branch")`, 1},
		{
			"main named after",
			`exec.Command("git", "init")`,
			`exec.Command("git", "checkout", "main")`,
			1,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			source := head + "\t_ = " + testCase.body + "\n"
			if testCase.next != "" {
				source += "\t_ = " + testCase.next + "\n"
			}
			source += tail
			if got := countFindings(t, "/work/acme/a_test.go", source); got != testCase.want {
				t.Fatalf("findings = %d, want %d", got, testCase.want)
			}
		})
	}
}

const tail = "}\n\nfunc gitIn(_ ...string) int { return 0 }\n"

func countFindings(t *testing.T, path, source string) int {
	t.Helper()

	corpus := corpustest.NewSyntheticCorpus(t, map[string]string{path: source})
	var got int
	for _, found := range NewAnalyzer().Analyze(corpus.Context()) {
		if found.File == path {
			got++
		}
	}
	return got
}
