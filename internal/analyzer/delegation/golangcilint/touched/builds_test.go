package touched

import (
	"fmt"
	"slices"
	"testing"
)

func describeBuilds(builds []Build) []string {
	lines := make([]string, 0, len(builds))
	for _, build := range builds {
		lines = append(lines, fmt.Sprintf(
			"%q %v tags=%v isolated=%v", build.Dir, build.Patterns, build.Tags, build.IsIsolated,
		))
	}
	return lines
}

func TestSelect_Builds(t *testing.T) {
	t.Parallel()

	const (
		wholeWorkspace = `"" [./... ./mod/...] tags=[] isolated=false`
		rootModule     = `"" [./...] tags=[] isolated=false`
		nestedModule   = `"mod" [./...] tags=[] isolated=true`
	)
	workspace := []string{".", "./mod"}
	replacing := map[string]string{
		"mod/go.mod": "module acme/mod\n\nreplace acme => ../\n",
	}
	testCases := []selectCase{
		{
			name: "any change compiles every go.work module", uses: workspace,
			changed: []string{"dep/dep.go"}, want: []string{wholeWorkspace},
		},
		{
			name: "a file another module embeds compiles them too", uses: workspace,
			changed: []string{"dep/query.sql"}, want: []string{wholeWorkspace},
		},
		{
			name: "a file embedded from testdata alone", uses: workspace,
			changed: []string{"dep/testdata/page.html"}, want: []string{wholeWorkspace},
		},
		{
			name: "a vendored package alone", changed: []string{"vendor/acme.test/lib/lib.go"},
			want: []string{rootModule},
		},
		{
			name: "a go.work change", uses: workspace,
			changed: []string{"go.work"}, want: []string{wholeWorkspace},
		},
		{
			name: "a removed module", uses: workspace,
			changed: []string{"old/go.mod"}, want: []string{wholeWorkspace},
		},
		{
			name:    "a nested module that needs nothing changed stays out",
			changed: []string{"dep/dep.go"}, want: []string{rootModule},
		},
		{
			name: "a nested module that replaces the changed one joins", extra: replacing,
			changed: []string{"dep/dep.go"}, want: []string{rootModule, nestedModule},
		},
		{
			name:    "a module the go.work leaves out compiles alone",
			uses:    []string{"."},
			changed: []string{"mod/in/in.go"}, want: []string{nestedModule},
		},
		{
			name:    "a module the go.work above lists compiles with it",
			above:   []string{"mod"},
			changed: []string{"mod/in/in.go"},
			want:    []string{`"mod" [./...] tags=[] isolated=false`},
		},
		{
			name: "files behind a tag compile with it", uses: workspace,
			extra: map[string]string{
				"far/int_test.go": integrationFile,
				"dep/gen.go":      "//go:build ignore\n\npackage main\n",
				"dep/plan9.go":    "//go:build plan9\n\npackage dep\n",
			},
			changed: []string{"dep/dep.go"},
			want: []string{
				wholeWorkspace, `"" [./far] tags=[integration] isolated=false`,
			},
		},
		{
			name: "a tag the linter config sets needs no second build", uses: workspace,
			extra: map[string]string{
				"far/int_test.go": integrationFile,
				".golangci.yml":   "run:\n  build-tags: [integration]\n",
			},
			changed: []string{"dep/dep.go"},
			want:    []string{`"" [./... ./mod/...] tags=[integration] isolated=false`},
		},
		{name: "no change compiles nothing", uses: workspace},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := describeBuilds(testCase.run(testCase.context(t)).Builds)
			if !slices.Equal(got, testCase.want) {
				t.Errorf("builds = %q, want %q", got, testCase.want)
			}
		})
	}
}
