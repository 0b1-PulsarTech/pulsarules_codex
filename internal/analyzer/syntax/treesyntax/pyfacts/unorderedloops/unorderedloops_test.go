package unorderedloops

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	ts "github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars/python"
)

func describe(t *testing.T, lines []string) []string {
	t.Helper()

	source := []byte(strings.Join(lines, "\n") + "\n")
	lang := python.Language()
	tree, err := ts.NewParser(lang).ParseStrict(source)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	defer tree.Release()
	var out []string
	for _, loop := range Collect(tree.RootNode(), lang, source) {
		for _, app := range loop.Appends {
			out = append(out, fmt.Sprintf("%d %s %s %s sorted=%t leak=%s",
				loop.Line, loop.Ranged, loop.Container, app.Target, app.Sorted, app.Leak))
		}
	}
	return out
}

func TestCollect_Containers(t *testing.T) {
	t.Parallel()

	tail := []string{"        out.append(item)", "    return out"}
	build := func(head string) []string {
		return append([]string{head, "    out = []", "    for item in items:"}, tail...)
	}
	testCases := []struct {
		name  string
		lines []string
		want  []string
	}{
		{
			name:  "annotated parameter",
			lines: build("def f(items: set[str]):"),
			want:  []string{"3 items set out sorted=false leak=return"},
		},
		{
			name:  "typing Set parameter",
			lines: build("def f(items: typing.Set[str]):"),
			want:  []string{"3 items set out sorted=false leak=return"},
		},
		{
			name:  "frozenset parameter",
			lines: build("def f(items: frozenset[str]):"),
			want:  []string{"3 items set out sorted=false leak=return"},
		},
		{
			name:  "list parameter is ordered",
			lines: build("def f(items: list[str]):"),
		},
		{name: "untyped parameter is unknown", lines: build("def f(items):")},
	}
	runCases(t, testCases)
}

func TestCollect_Sources(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		lines []string
		want  []string
	}{
		{
			name: "set literal",
			lines: []string{
				"def f():", "    out = []", "    for item in {1, 2, 3}:",
				"        out.append(item)", "    return out",
			},
			want: []string{"3 {1, 2, 3} set out sorted=false leak=return"},
		},
		{
			name: "set call",
			lines: []string{
				"def f(rows):", "    out = []", "    for item in set(rows):",
				"        out.append(item)", "    return out",
			},
			want: []string{"3 set(rows) set out sorted=false leak=return"},
		},
		{
			name: "frozenset call",
			lines: []string{
				"def f(rows):", "    out = []", "    for item in frozenset(rows):",
				"        out.append(item)", "    return out",
			},
			want: []string{"3 frozenset(rows) set out sorted=false leak=return"},
		},
		{
			name: "local bound to set call",
			lines: []string{
				"def f(rows):", "    seen = set()", "    out = []", "    for item in seen:",
				"        out.append(item)", "    return out",
			},
			want: []string{"4 seen set out sorted=false leak=return"},
		},
		{
			name: "local rebound to a list",
			lines: []string{
				"def f(rows):", "    seen = set()", "    seen = list(rows)", "    out = []",
				"    for item in seen:", "        out.append(item)", "    return out",
			},
		},
		{
			name: "set algebra",
			lines: []string{
				"def f(left: set[str], right):", "    out = []", "    for item in left | right:",
				"        out.append(item)", "    return out",
			},
			want: []string{"3 left | right set out sorted=false leak=return"},
		},
		{
			name: "dict is insertion ordered",
			lines: []string{
				"def f(rows):", "    out = []", "    for item in {1: 2}:",
				"        out.append(item)", "    return out",
			},
		},
		{
			name: "list literal",
			lines: []string{
				"def f():", "    out = []", "    for item in [1, 2]:",
				"        out.append(item)", "    return out",
			},
		},
	}
	runCases(t, testCases)
}

func runCases(t *testing.T, testCases []struct {
	name  string
	lines []string
	want  []string
},
) {
	t.Helper()

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := describe(t, testCase.lines); !slices.Equal(got, testCase.want) {
				t.Fatalf("got %q, want %q", got, testCase.want)
			}
		})
	}
}
