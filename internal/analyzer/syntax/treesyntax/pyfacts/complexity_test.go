package pyfacts

import (
	"slices"
	"testing"
)

type complexityCase struct {
	name  string
	lines []string
	want  []int
}

func assertComplexity(t *testing.T, testCases []complexityCase) {
	t.Helper()

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			functions := collect(t, testCase.lines...).Functions
			got := make([]int, 0, len(functions))
			for _, fn := range functions {
				got = append(got, fn.Complexity)
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("complexity %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestCollect_Complexity(t *testing.T) {
	t.Parallel()

	testCases := []complexityCase{
		{name: "straight line", lines: []string{"def f():", "    return 1"}, want: []int{1}},
		{
			name: "if elif else",
			lines: []string{
				"def f(a, b):", "    if a:", "        return 1", "    elif b:", "        return 2",
				"    else:", "        return 3",
			},
			want: []int{3},
		},
		{
			name: "loops",
			lines: []string{
				"def f(a):", "    for i in a:", "        pass", "    while a:", "        pass",
			},
			want: []int{3},
		},
		{
			name: "try except clauses",
			lines: []string{
				"def f():", "    try:", "        pass", "    except A:", "        pass",
				"    except B:", "        pass", "    finally:", "        pass",
			},
			want: []int{3},
		},
		{
			name:  "boolean operators and ternary",
			lines: []string{"def f(a, b, c):", "    return a and b or (c if a else b)"},
			want:  []int{4},
		},
		{
			name:  "comprehension loop and filter",
			lines: []string{"def f(z):", "    return [y for y in z if y]"},
			want:  []int{3},
		},
		{
			name: "match cases without the wildcard",
			lines: []string{
				"def f(a):", "    match a:", "        case 1:", "            pass",
				"        case 2:", "            pass", "        case _:", "            pass",
			},
			want: []int{3},
		},
	}
	assertComplexity(t, testCases)
}

func TestCollect_ComplexityUnits(t *testing.T) {
	t.Parallel()

	testCases := []complexityCase{
		{
			name: "bound lambda counts for itself only",
			lines: []string{
				"def f(a):", "    pick = lambda q: 1 if q else 2", "    return pick(a)",
			},
			want: []int{1, 2},
		},
		{
			name: "loose lambda counts for the enclosing function",
			lines: []string{
				"def f(a):", "    return sorted(a, key=lambda q: 1 if q else 2)",
			},
			want: []int{2, 2},
		},
		{
			name: "nested def stays separate",
			lines: []string{
				"def f(a):", "    def g(b):", "        if b:", "            pass", "    return g",
			},
			want: []int{1, 2},
		},
	}
	assertComplexity(t, testCases)
}
