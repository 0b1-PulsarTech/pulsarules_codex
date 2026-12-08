package expiry

import (
	"strings"
	"testing"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type expiryCase struct {
	name       string
	path       string
	src        string
	isTest     bool
	wantLines  []int
	wantWaived int
}

func lexed(path, content string) *syntax.Cache {
	return syntax.NewCache(nil, syntax.Corpus{
		Sources: []syntax.Source{{Path: path}},
		Read:    func(string) ([]byte, bool) { return []byte(content), true },
	})
}

func contextAt(path, content string, test bool) *pass.Context {
	return &pass.Context{
		Now:    time.Date(2026, 12, 7, 15, 0, 0, 0, time.UTC),
		Syntax: lexed(path, content),
		ChangedFiles: []pass.FileChange{{
			Path: path, Extension: path[strings.LastIndex(path, "."):], IsTest: test,
		}},
	}
}

func runCases(t *testing.T, testCases []expiryCase) {
	t.Helper()
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := contextAt(testCase.path, testCase.src, testCase.isTest)
			got := NewAnalyzer().Analyze(ctx)
			if len(got) != len(testCase.wantLines) {
				t.Fatalf("got %v, want lines %v", got, testCase.wantLines)
			}
			for idx, line := range testCase.wantLines {
				if got[idx].Line != line {
					t.Errorf("finding %d line = %d, want %d", idx, got[idx].Line, line)
				}
			}
			if waived := ctx.Waived.Count(); waived != testCase.wantWaived {
				t.Errorf("waived = %d, want %d", waived, testCase.wantWaived)
			}
		})
	}
}

func TestAnalyzer_Analyze_go(t *testing.T) {
	t.Parallel()

	const head = "package a\n\n"
	const tail = "\nfunc run() {}\n"
	runCases(t, []expiryCase{
		{"no date", "a.go", head + "//nolint:gosec // why" + tail, false, nil, 0},
		{
			"expired", "a.go", head + "//nolint:gosec // until: 2026-12-06 legacy" + tail,
			false,
			[]int{3},
			0,
		},
		{
			"due today still waives", "a.go",
			head + "//nolint:gosec // until: 2026-12-07 legacy" + tail, false, nil, 1,
		},
		{
			"future", "a.go", head + "//nolint:gosec // until: 2027-01-01 legacy" + tail,
			false, nil, 1,
		},
		{"malformed", "a.go", head + "//nolint:gosec // until: soon" + tail, false, []int{3}, 0},
		{
			"impossible date", "a.go", head + "//nolint:gosec // until: 2026-02-31" + tail,
			false,
			[]int{3},
			0,
		},
		{
			"prose is not a marker", "a.go",
			head + "// until: 2020-01-01 is a plain note" + tail, false, nil, 0,
		},
		{
			"test file exempt", "a_test.go", head + "//nolint:gosec // until: 2020-01-01" + tail,
			true, nil, 0,
		},
		{
			"pulsarules marker expired", "a.go",
			head + "func run() {\n\t//pulsarules:process-lifetime until: 2020-01-01 daemon\n}\n",
			false,
			[]int{4},
			0,
		},
	})
}

func TestAnalyzer_Analyze_foreign(t *testing.T) {
	t.Parallel()

	runCases(t, []expiryCase{
		{
			"ts eslint expired", "a.ts",
			"// eslint-disable-next-line no-undef -- until: 2020-05-01 legacy\nlet x = 1\n",
			false,
			[]int{1},
			0,
		},
		{
			"ts expect error future", "a.ts",
			"// @ts-expect-error until: 2999-01-01 generated types\nlet x = 1\n", false, nil, 1,
		},
		{
			"ts biome expired", "a.ts",
			"// biome-ignore lint/style: why until: 2020-01-01\nlet x = 1\n", false,
			[]int{1},
			0,
		},
		{
			"py noqa expired", "a.py",
			"x = 1  # noqa: E501 # until: 2020-01-01 long line\n", false,
			[]int{1},
			0,
		},
		{
			"py type ignore malformed", "a.py",
			"x = 1  # type: ignore[attr] # until: 2020/01/01\n", false,
			[]int{1},
			0,
		},
		{
			"dart ignore expired", "a.dart",
			"// ignore: avoid_print, until: 2020-01-01\nvoid main() {}\n", false,
			[]int{1},
			0,
		},
		{
			"dart ignore for file future", "a.dart",
			"// ignore_for_file: avoid_print until:2999-01-01\nvoid main() {}\n", false, nil, 1,
		},
		{
			"directive without date counts nothing", "a.ts",
			"// eslint-disable-next-line no-undef -- legacy\nlet x = 1\n", false, nil, 0,
		},
	})
}

func TestAnalyzer_Analyze_noClock(t *testing.T) {
	t.Parallel()

	src := "package a\n\n//nolint:gosec // until: 2020-01-01\nfunc run() {}\n"
	ctx := contextAt("a.go", src, false)
	ctx.Now = time.Time{}
	if got := NewAnalyzer().Analyze(ctx); len(got) != 0 {
		t.Errorf("got %v with no clock, want none", got)
	}
}
