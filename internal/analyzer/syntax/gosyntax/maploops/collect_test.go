package maploops

import (
	"fmt"
	"go/ast"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
)

type collectCase struct {
	name string
	src  string
	want []string
}

func collect(t *testing.T, src string) []syntax.UnorderedLoop {
	t.Helper()

	cache := astcache.New()
	file, err := cache.Parse("pkg.go", []byte("package p\n\n"+src))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	return Collect(cache.FileSet(), file, NewIndex([]*ast.File{file}))
}

func describe(loops []syntax.UnorderedLoop) []string {
	var out []string
	for _, loop := range loops {
		for _, app := range loop.Appends {
			out = append(out, fmt.Sprintf("%d %s %s %s sorted=%t leak=%s",
				loop.Line, loop.Ranged, loop.Container, app.Target, app.Sorted, app.Leak))
		}
	}
	return out
}

func runCollect(t *testing.T, testCases []collectCase) {
	t.Helper()

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := describe(collect(t, testCase.src)); !slices.Equal(got, testCase.want) {
				t.Fatalf("got %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestCollect_Sorts(t *testing.T) {
	t.Parallel()

	const head = "func keysOf(m map[string]int) []string {\n\tvar out []string\n" +
		"\tfor k := range m {\n\t\tout = append(out, k)\n\t}\n"
	const want = "5 m map out sorted=%t leak=return"
	runCollect(t, []collectCase{
		{
			name: "map param keys returned unsorted",
			src:  head + "\treturn out\n}\n",
			want: []string{fmt.Sprintf(want, false)},
		},
		{
			name: "sort.Strings before the return",
			src:  head + "\tsort.Strings(out)\n\treturn out\n}\n",
			want: []string{fmt.Sprintf(want, true)},
		},
		{
			name: "slices.Sort before the return",
			src:  head + "\tslices.Sort(out)\n\treturn out\n}\n",
			want: []string{fmt.Sprintf(want, true)},
		},
		{
			name: "sort inside a helper named for sorting",
			src:  head + "\tsortKeys(out)\n\treturn out\n}\n",
			want: []string{fmt.Sprintf(want, true)},
		},
		{
			name: "sort after the return does not help",
			src: head + "\tif len(out) > 3 {\n\t\treturn out\n\t}\n\tsort.Strings(out)\n" +
				"\treturn out\n}\n",
			want: []string{fmt.Sprintf(want, false)},
		},
	})
}
