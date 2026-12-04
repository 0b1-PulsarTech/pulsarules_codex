package pyfacts

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestCollect_Elses(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		lines []string
		want  []syntax.Else
	}{
		{
			name: "else after return holding a return",
			lines: []string{
				"def f(a):", "    if a:", "        return 1", "    else:", "        return 2",
			},
			want: []syntax.Else{{
				Line: 4, AfterExit: true,
				Exit: syntax.Exit{Kind: syntax.ExitReturn, Token: "return"},
			}},
		},
		{
			name: "else without an exit before it",
			lines: []string{
				"def f(a):", "    if a:", "        pass", "    else:", "        pass",
			},
			want: []syntax.Else{{Line: 4}},
		},
		{
			name: "elif after an exit has no body exit",
			lines: []string{
				"def f(a, b):", "    if a:", "        raise E", "    elif b:", "        pass",
				"    else:", "        pass",
			},
			want: []syntax.Else{{Line: 4, AfterExit: true}, {Line: 6}},
		},
		{
			name: "else body exits by kind",
			lines: []string{
				"def f(a):", "    if a:", "        pass", "    else:", "        raise E",
			},
			want: []syntax.Else{
				{Line: 4, Exit: syntax.Exit{Kind: syntax.ExitPanic, Token: "raise"}},
			},
		},
		{
			name: "else body with a loop",
			lines: []string{
				"def f(a):", "    if a:", "        pass", "    else:", "        x = 1",
				"        while a:", "            pass",
			},
			want: []syntax.Else{
				{Line: 4, Exit: syntax.Exit{Kind: syntax.ExitLoop, Token: "while"}},
			},
		},
		{
			name: "else body with continue",
			lines: []string{
				"def f(a):", "    for i in a:", "        if i:", "            pass",
				"        else:", "            continue",
			},
			want: []syntax.Else{
				{Line: 5, Exit: syntax.Exit{Kind: syntax.ExitBranch, Token: "continue"}},
			},
		},
		{
			name: "loop and try else are not if elses",
			lines: []string{
				"def f(a):", "    for i in a:", "        pass", "    else:", "        pass",
				"    try:", "        pass", "    except E:", "        pass", "    else:",
				"        pass",
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := collect(t, testCase.lines...).Elses
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("elses %+v, want %+v", got, testCase.want)
			}
		})
	}
}
