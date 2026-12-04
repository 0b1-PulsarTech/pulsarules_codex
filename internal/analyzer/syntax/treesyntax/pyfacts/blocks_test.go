package pyfacts

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestCollect_Blocks(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		lines []string
		want  []syntax.Block
	}{
		{name: "no blocks", lines: []string{"def f():", "    return 1"}},
		{
			name: "nested ifs",
			lines: []string{
				"def f(a, b):", "    if a:", "        if b:", "            pass",
			},
			want: []syntax.Block{{Line: 2, Depth: 1}, {Line: 3, Depth: 2}},
		},
		{
			name: "elif and else keep the depth of their if",
			lines: []string{
				"def f(a, b):", "    if a:", "        pass", "    elif b:", "        pass",
				"    else:", "        pass",
			},
			want: []syntax.Block{{Line: 2, Depth: 1}, {Line: 4, Depth: 1}, {Line: 6, Depth: 1}},
		},
		{
			name: "loops with and try",
			lines: []string{
				"def f(a):", "    for i in a:", "        pass", "    with a:", "        pass",
				"    try:", "        pass", "    except E:", "        pass", "    finally:",
				"        pass",
			},
			want: []syntax.Block{
				{Line: 2, Depth: 1},
				{Line: 4, Depth: 1},
				{Line: 6, Depth: 1},
				{Line: 8, Depth: 1},
				{Line: 10, Depth: 1},
			},
		},
		{
			name: "loop else and while",
			lines: []string{
				"def f(a):", "    while a:", "        pass", "    else:", "        pass",
			},
			want: []syntax.Block{{Line: 2, Depth: 1}, {Line: 4, Depth: 1}},
		},
		{
			name: "match adds one level for its cases",
			lines: []string{
				"def f(a):", "    match a:", "        case 1:", "            if a:",
				"                pass",
			},
			want: []syntax.Block{{Line: 2, Depth: 1}, {Line: 4, Depth: 2}},
		},
		{
			name: "nested def has its own depths",
			lines: []string{
				"def f(a):", "    if a:", "        def g(b):", "            if b:",
				"                pass",
			},
			want: []syntax.Block{{Line: 2, Depth: 1}, {Line: 4, Depth: 1}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := collect(t, testCase.lines...).Blocks
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("blocks %+v, want %+v", got, testCase.want)
			}
		})
	}
}
