package fieldchain

import (
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
)

const header = `package p

type Stamp struct{ Unix int }

func (stamp Stamp) Equal(other Stamp) bool { return stamp == other }

type Event struct {
	ID, Kind, Note string
	Count          int
	At             Stamp
	Inner          struct{ A, B, C string }
}

`

type checkCase struct {
	name      string
	body      string
	minFields int
	want      int
}

func TestCheck(t *testing.T) {
	t.Parallel()

	for _, testCase := range append(flaggedCases(), cleanCases()...) {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := checkSource(t, header+testCase.body+"\n", testCase.minFields)
			if len(got) != testCase.want {
				t.Fatalf("got %d findings, want %d: %v", len(got), testCase.want, got)
			}
		})
	}
}

func flaggedCases() []checkCase {
	return []checkCase{
		{
			"or chain of three",
			`func f(got Event) bool { return got.ID != "a" || got.Kind != "k" || got.Count != 1 }`,
			3,
			1,
		},
		{
			"and chain against another value",
			`func f(left, right Event) bool { return left.ID == right.ID && left.Kind == right.Kind && left.Note == right.Note }`,
			3,
			1,
		},
		{
			"negated Equal counts",
			`func f(got Event, at Stamp) bool { return !got.At.Equal(at) || got.ID != "a" || got.Kind != "k" }`,
			3,
			1,
		},
		{
			"Equal in an and chain counts",
			`func f(got Event, at Stamp) bool { return got.At.Equal(at) && got.ID == "a" && got.Kind == "k" }`,
			3,
			1,
		},
		{
			"value on the left side",
			`func f(got Event) bool { return "a" != got.ID || "k" != got.Kind || 1 != got.Count }`,
			3,
			1,
		},
		{
			"parenthesised chain reported once",
			`func f(got Event) bool { return (got.ID != "a" || got.Kind != "k") || got.Count != 1 }`,
			3,
			1,
		},
		{
			"nested root path",
			`func f(got Event) bool { return got.Inner.A != "a" || got.Inner.B != "b" || got.Inner.C != "c" }`,
			3,
			1,
		},
		{
			"two fields at a lowered threshold",
			`func f(got Event) bool { return got.ID != "a" || got.Kind != "k" }`,
			2,
			1,
		},
	}
}

func cleanCases() []checkCase {
	return []checkCase{
		{
			"two fields under the default",
			`func f(got Event) bool { return got.ID != "a" || got.Kind != "k" }`,
			3,
			0,
		},
		{
			"raised threshold",
			`func f(got Event) bool { return got.ID != "a" || got.Kind != "k" || got.Count != 1 }`,
			4,
			0,
		},
		{
			"zero-value presence checks",
			`func f(got Event) bool { return got.ID == "" || got.Kind == "" || got.Count == 0 }`,
			3,
			0,
		},
		{
			"repeated field counts once",
			`func f(got Event) bool { return got.ID != "a" || got.ID != "b" || got.Kind != "k" }`,
			3,
			0,
		},
		{
			"separate locals against one table row",
			`func f(row Event, id, kind string, count int) bool { return id != row.ID || kind != row.Kind || count != row.Count }`,
			3,
			0,
		},
		{
			"call results against one table row",
			`func f(row Event, ids []string) bool { return string(rune(len(ids))) != row.ID || string(rune(cap(ids))) != row.Kind || len(ids) != row.Count }`,
			3,
			0,
		},
		{
			"different roots",
			`func f(one, two, three Event) bool { return one.ID != "a" || two.ID != "a" || three.ID != "a" }`,
			3,
			0,
		},
		{
			"inequality in an and chain",
			`func f(got Event) bool { return got.ID != "a" && got.Kind != "k" && got.Count != 1 }`,
			3,
			0,
		},
		{
			"equality in an or chain",
			`func f(got Event) bool { return got.ID == "a" || got.Kind == "k" || got.Count == 1 }`,
			3,
			0,
		},
		{
			"negated Equal in an and chain",
			`func f(got Event, at Stamp) bool { return !got.At.Equal(at) && got.ID == "a" && got.Kind == "k" }`,
			3,
			0,
		},
		{
			"Equal in an or chain",
			`func f(got Event, at Stamp) bool { return got.At.Equal(at) || got.ID != "a" || got.Kind != "k" }`,
			3,
			0,
		},
		{
			"method results are not fields",
			`func f(at, other Stamp) bool { return at.Equal(other) && at.Unix == 1 && Stamp{}.Unix == 2 }`,
			3,
			0,
		},
		{"whole value compare", `func f(got, want Event) bool { return got != want }`, 3, 0},
	}
}

func TestCheck_MessageNamesRootAndCount(t *testing.T) {
	t.Parallel()

	got := checkSource(
		t,
		header+`func f(got Event) bool { return got.ID != "a" || got.Kind != "k" || got.Count != 1 }`+"\n",
		3,
	)
	if len(got) != 1 || !strings.Contains(got[0].Message, "3 fields of got") {
		t.Fatalf("findings = %v, want one naming 3 fields of got", got)
	}
}

func TestAnalyze(t *testing.T) {
	t.Parallel()

	source := header + `func f(got Event) bool { return got.ID != "a" || got.Kind != "k" }` + "\n"
	testCases := []struct {
		name   string
		fc     pass.FileChange
		params pass.ParamSet
		want   int
	}{
		{"default threshold", pass.FileChange{Path: "p.go", Extension: ".go"}, nil, 0},
		{
			"configured threshold",
			pass.FileChange{Path: "p.go", Extension: ".go"},
			pass.ParamSet{paramMinFields: 2},
			1,
		},
		{
			"generated file skipped",
			pass.FileChange{Path: "p.go", Extension: ".go", Generated: true},
			pass.ParamSet{paramMinFields: 2},
			0,
		},
		{
			"test file checked",
			pass.FileChange{Path: "p_test.go", Extension: ".go", IsTest: true},
			pass.ParamSet{paramMinFields: 2},
			1,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := NewAnalyzer().Analyze(goContext(t, source, testCase.fc, testCase.params))
			if len(got) != testCase.want {
				t.Fatalf("got %d findings, want %d: %v", len(got), testCase.want, got)
			}
		})
	}
}

func checkSource(t *testing.T, src string, minFields int) []finding.Finding {
	t.Helper()

	fc := pass.FileChange{Path: "p.go", Extension: ".go"}
	params := pass.ParamSet{paramMinFields: minFields}
	return NewAnalyzer().Analyze(goContext(t, src, fc, params))
}

func goContext(
	t *testing.T, source string, fc pass.FileChange, params pass.ParamSet,
) *pass.Context {
	t.Helper()

	cache := astcache.New()
	if _, err := cache.Parse(fc.Path, []byte(source)); err != nil {
		t.Fatal(err)
	}
	units := syntax.NewCache(
		[]syntax.Provider{gosyntax.New(cache)},
		syntax.Corpus{
			Sources: []syntax.Source{{Path: fc.Path}},
			Read:    func(string) ([]byte, bool) { return []byte(source), true },
			Module:  func() string { return "" },
		},
	)
	return &pass.Context{
		Syntax:       units,
		ChangedFiles: []pass.FileChange{fc},
		Config: &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
			ID: {Enabled: true, Params: params},
		}},
	}
}
