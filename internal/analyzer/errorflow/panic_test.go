package errorflow

import (
	"maps"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func panicFile() *syntax.File {
	return &syntax.File{
		Throws: []syntax.Throw{{Line: 3, Kind: syntax.ThrowPanic, Type: "panic"}},
	}
}

func entryFile() *syntax.File {
	file := panicFile()
	file.Entry = true
	return file
}

func sanctionedFile() *syntax.File {
	file := panicFile()
	file.Throws[0].Sanctioned = true
	return file
}

func TestAnalyze_PanicFacts(t *testing.T) {
	t.Parallel()

	runCases(t, []analyzeCase{
		{
			name:  "a panic kind is judged whatever the extension",
			files: map[string]fixture{"lib/a.dart": {file: panicFile()}},
			want:  []string{"lib/a.dart:3: panic outside an entry point"},
		},
		{
			name:  "an entry point file may panic",
			files: map[string]fixture{"bin/serve.dart": {file: entryFile()}},
		},
		{
			name:  "a sanctioned panic is not judged",
			files: map[string]fixture{"lib/a.dart": {file: sanctionedFile()}},
		},
		{
			name:  "a test file may panic",
			files: map[string]fixture{"lib/a.dart": {file: panicFile(), isTest: true}},
		},
	})
}

func TestAnalyze_PanicWithoutEdges(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		files map[string]fixture
		want  []string
	}{
		{
			name:  "judged in a non-go file",
			files: map[string]fixture{"lib/a.dart": {file: panicFile()}},
			want:  []string{"lib/a.dart:3"},
		},
		{
			name:  "entry point file",
			files: map[string]fixture{"bin/serve.dart": {file: entryFile()}},
		},
		{
			name:  "sanctioned panic",
			files: map[string]fixture{"lib/a.dart": {file: sanctionedFile()}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var got []string
			for _, hit := range NewAnalyzer().Analyze(contextOf(testCase.files, nil)) {
				got = append(got, hit.File+":"+strconv.Itoa(hit.Line))
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("findings = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestAnalyze_PanicHintNamesTheTag(t *testing.T) {
	t.Parallel()

	files := map[string]fixture{"lib/a.dart": {file: panicFile()}}
	found := NewAnalyzer().Analyze(contextOf(files, pass.ParamSet{"edges": []any{}}))
	if len(found) != 1 || !strings.Contains(found[0].Suggestion, "// panic: <invariant>") {
		t.Fatalf("findings = %+v, want a hint naming // panic: <invariant>", found)
	}
}

func TestAnalyze_PanicTestSupport(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		path   string
		params pass.ParamSet
		want   int
	}{
		{name: "dbtest helper by default", path: "internal/dbtest/a.dart", want: 0},
		{name: "fixtures tree by default", path: "tests/fixtures/a.dart", want: 0},
		{name: "production code", path: "internal/orders/a.dart", want: 1},
		{
			name: "configured list replaces the defaults",
			path: "internal/dbtest/a.dart", want: 1,
			params: pass.ParamSet{"test_support": []any{"**/harness/**"}},
		},
		{
			name: "configured glob", path: "internal/harness/a.dart", want: 0,
			params: pass.ParamSet{"test_support": []any{"**/harness/**"}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			params := pass.ParamSet{"edges": []any{}}
			maps.Copy(params, testCase.params)
			files := map[string]fixture{testCase.path: {file: panicFile()}}
			if got := len(NewAnalyzer().Analyze(contextOf(files, params))); got != testCase.want {
				t.Fatalf("findings = %d, want %d", got, testCase.want)
			}
		})
	}
}
