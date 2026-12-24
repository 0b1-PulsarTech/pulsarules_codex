package nolint

import (
	"os"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func TestMain(m *testing.M) {
	vcstest.Scrub()
	os.Exit(m.Run())
}

func lexed(path string, content []byte) *syntax.Cache {
	return syntax.NewCache(nil, syntax.Corpus{
		Sources: []syntax.Source{{Path: path}},
		Read:    func(string) ([]byte, bool) { return content, true },
	})
}

func TestAnalyzer_Analyze(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		src       string
		wantLines []int
	}{
		{"no directive", "package a\n\nfunc run() {}\n", nil},
		{
			"named linter with reason",
			"package a\n\n//nolint:gosec // fixed path\nfunc run() {}\n",
			nil,
		},
		{"bare directive", "package a\n\n//nolint\nfunc run() {}\n", []int{3}},
		{"bare directive with a reason", "package a\n\n//nolint // why\nfunc run() {}\n", []int{3}},
		{"all linters", "package a\n\n//nolint:all // why\nfunc run() {}\n", []int{3}},
		{"all linters upper case", "package a\n\n//nolint:ALL // why\nfunc run() {}\n", []int{3}},
		{
			"all linters mixed case",
			"package a\n\n//nolint:gosec,All // why\nfunc run() {}\n",
			[]int{3},
		},
		{"prose after the word", "package a\n\n//nolint is banned here\nfunc run() {}\n", nil},
		{"bare directive then a comment", "package a\n\n//nolint //why\nfunc run() {}\n", []int{3}},
		{"empty linter list", "package a\n\n//nolint: // why\nfunc run() {}\n", []int{3}},
		{"blank linter list", "package a\n\n//nolint:  // why\nfunc run() {}\n", []int{3}},
		{"empty name in a list", "package a\n\n//nolint:gosec, // why\nfunc run() {}\n", []int{3}},
		{"missing reason", "package a\n\n//nolint:gosec\nfunc run() {}\n", []int{3}},
		{"empty reason", "package a\n\n//nolint:gosec //\nfunc run() {}\n", []int{3}},
		{
			"trailing directive without reason",
			"package a\n\nfunc run() {} //nolint:unused\n",
			[]int{3},
		},
		{
			"several linters with reason",
			"package a\n\n//nolint:gosec,unparam // generated shape\nfunc run() {}\n", nil,
		},
		{"similar word is not a directive", "package a\n\n//nolintfoo\nfunc run() {}\n", nil},
		{"spaced comment is not a directive", "package a\n\n// nolint\nfunc run() {}\n", nil},
		{"directive in a string", "package a\n\nvar text = \"//nolint\"\n", nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := &pass.Context{
				Syntax:       lexed("a.go", []byte(testCase.src)),
				ChangedFiles: []pass.FileChange{{Path: "a.go", Extension: ".go"}},
			}
			got := NewAnalyzer().Analyze(ctx)
			if len(got) != len(testCase.wantLines) {
				t.Fatalf("got %v, want lines %v", got, testCase.wantLines)
			}
			for idx, line := range testCase.wantLines {
				if got[idx].Line != line {
					t.Errorf("finding %d line = %d, want %d", idx, got[idx].Line, line)
				}
			}
		})
	}
}

func TestProblem(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		comment string
		want    string
	}{
		{"not a directive", "// hello", ""},
		{"complete", "//nolint:gosec // reason", ""},
		{"bare", "//nolint", "bare //nolint names no linter"},
		{"all", "//nolint:all // reason", "//nolint:all disables every linter"},
		{"no reason", "//nolint:gosec", "//nolint:gosec has no reason after a second //"},
		{"blank reason", "//nolint:gosec //  ", "//nolint:gosec has no reason after a second //"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := problem(testCase.comment); got != testCase.want {
				t.Errorf("problem(%q) = %q, want %q", testCase.comment, got, testCase.want)
			}
		})
	}
}
