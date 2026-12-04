package fanoutsend

import (
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
)

func TestAnalyze(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		body string
		want []int
	}{
		{
			name: "blocking send to each channel in a slice",
			body: "func emit() {\n\tfor _, ch := range subs {\n\t\tch <- evt\n\t}\n}\n",
			want: []int{5},
		},
		{
			name: "blocking send to a struct channel field in a map",
			body: "func emit() {\n\tfor _, sub := range h.subs {\n\t\tsub.events <- evt\n\t}\n}\n",
			want: []int{5},
		},
		{
			name: "blocking send to an indexed channel by key",
			body: "func emit() {\n\tfor id := range subs {\n\t\tsubs[id] <- evt\n\t}\n}\n",
			want: []int{5},
		},
		{
			name: "send in a select with default is non-blocking",
			body: "func emit() {\n\tfor _, ch := range subs {\n\t\tselect {\n\t\tcase ch <- evt:\n\t\tdefault:\n\t\t}\n\t}\n}\n",
		},
		{
			name: "send in a select with a ctx arm is cancellable",
			body: "func emit() {\n\tfor _, ch := range subs {\n\t\tselect {\n\t\tcase ch <- evt:\n\t\tcase <-ctx.Done():\n\t\t}\n\t}\n}\n",
		},
		{
			name: "send outside a loop",
			body: "func emit() {\n\tout <- evt\n}\n",
		},
		{
			name: "pipeline copy to one fixed channel",
			body: "func pump() {\n\tfor evt := range in {\n\t\tout <- evt\n\t}\n}\n",
		},
		{
			name: "send from a goroutine per subscriber",
			body: "func emit() {\n\tfor _, ch := range subs {\n\t\tgo func() { ch <- evt }()\n\t}\n}\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := analyzeSource(t, "foo.go", "package p\n\n"+testCase.body)
			lines := make([]int, 0, len(got))
			for _, found := range got {
				lines = append(lines, found.Line)
			}
			if !slices.Equal(lines, testCase.want) {
				t.Fatalf("lines got %v, want %v: %v", lines, testCase.want, got)
			}
		})
	}
}

func TestAnalyzeSkipsTestFiles(t *testing.T) {
	t.Parallel()

	source := "package p\n\nfunc emit() {\n\tfor _, ch := range subs {\n\t\tch <- evt\n\t}\n}\n"
	if got := analyzeSource(t, "foo_test.go", source); len(got) != 0 {
		t.Fatalf("got %v, want none in a test file", got)
	}
}

func TestAnalyzeMessageNamesTheChannel(t *testing.T) {
	t.Parallel()

	got := analyzeSource(
		t, "foo.go",
		"package p\n\nfunc emit() {\n\tfor _, sub := range subs {\n\t\tsub.events <- evt\n\t}\n}\n",
	)
	if len(got) != 1 || !strings.Contains(got[0].Message, "sub.events") ||
		!strings.Contains(got[0].Suggestion, "default") {
		t.Fatalf("finding = %v", got)
	}
}

func analyzeSource(t *testing.T, path, source string) []finding.Finding {
	t.Helper()

	cache := astcache.New()
	if _, err := cache.Parse(path, []byte(source)); err != nil {
		t.Fatal(err)
	}
	read := func(string) ([]byte, bool) { return nil, true }
	summaries := syntax.NewCache(
		[]syntax.Provider{gosyntax.New(cache)},
		syntax.Corpus{
			Sources: []syntax.Source{{Path: path}}, Read: read,
			Module: func() string { return "" },
		},
	)
	return NewAnalyzer().Analyze(&pass.Context{
		Syntax:       summaries,
		ChangedFiles: []pass.FileChange{{Path: path, Extension: ".go"}},
	})
}
