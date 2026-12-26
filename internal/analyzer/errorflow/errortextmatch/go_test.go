package errortextmatch

import (
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
)

func goSource(body string) string {
	return "package acme\n\nimport (\n\t\"errors\"\n\t\"regexp\"\n\t\"strings\"\n)\n\n" +
		"func run(err error, other error, password string) {\n" + body + "\n}\n"
}

func analyzeGoAt(t *testing.T, path, source string, generated bool) []finding.Finding {
	t.Helper()

	cache := astcache.New()
	if _, err := cache.Parse(path, []byte(source)); err != nil {
		t.Fatal(err)
	}
	read := func(string) ([]byte, bool) { return []byte(source), true }
	units := syntax.NewCache(
		[]syntax.Provider{gosyntax.New(cache)},
		syntax.Corpus{
			Sources: []syntax.Source{{Path: path}},
			Read:    read,
			Module:  func() string { return "" },
		},
	)
	return NewAnalyzer().Analyze(&pass.Context{
		Syntax: units,
		ChangedFiles: []pass.FileChange{{
			Path: path, Extension: ".go", IsTest: strings.HasSuffix(path, "_test.go"),
			Generated: generated,
		}},
	})
}

func TestAnalyzeGo(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		body string
		want []int
	}{
		{
			name: "error text equality",
			body: "\tif err.Error() == \"not found\" { return }",
			want: []int{10},
		},
		{
			name: "strings containment",
			body: "\tif strings.Contains(err.Error(), \"missing\") { return }",
			want: []int{10},
		},
		{
			name: "switch over error text",
			body: "\tswitch err.Error() {\n\tcase \"gone\":\n\t\treturn\n\t}",
			want: []int{10},
		},
		{
			name: "local alias",
			body: "\tmsg := err.Error()\n\tif msg == \"not found\" { return }",
			want: []int{11},
		},
		{
			name: "const known text",
			body: "\tconst kind = \"not found\"\n\tif err.Error() == kind { return }",
			want: []int{11},
		},
		{
			name: "errors.Is is silent",
			body: "\tif errors.Is(err, other) { return }",
		},
		{
			name: "comparing two error texts is silent",
			body: "\tif err.Error() == other.Error() { return }",
		},
		{
			name: "parameter is not a known text",
			body: "\tif strings.Contains(err.Error(), password) { return }",
		},
		{
			name: "blank literal is silent",
			body: "\tif err.Error() == \"\" { return }",
		},
		{
			name: "out of scope helpers and regexp are silent",
			body: "\t_, _ = strings.CutPrefix(err.Error(), \"x\")\n" +
				"\t_ = strings.TrimPrefix(err.Error(), \"x\")\n" +
				"\t_ = strings.ReplaceAll(err.Error(), \"x\", \"y\")\n" +
				"\t_ = regexp.MustCompile(\"x\").MatchString(err.Error())",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			hits := analyzeGoAt(t, "acme.go", goSource(testCase.body), false)
			checkFindings(t, hits, "acme.go", testCase.want...)
		})
	}
}
