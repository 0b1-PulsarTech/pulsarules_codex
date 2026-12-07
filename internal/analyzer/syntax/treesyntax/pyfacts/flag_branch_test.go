package pyfacts

import "testing"

func TestCollect_ParamBranch(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		lines []string
		want  bool
	}{
		{"if", []string{"def f(on: bool):", "    if on:", "        pass"}, true},
		{"negated if", []string{"def f(on: bool):", "    if not on:", "        pass"}, true},
		{
			"elif",
			[]string{
				"def f(on: bool):",
				"    if 1:",
				"        pass",
				"    elif on:",
				"        pass",
			},
			true,
		},
		{"ternary", []string{"def f(on: bool):", "    return 1 if on else 2"}, true},
		{
			"match subject",
			[]string{"def f(on: bool):", "    match on:", "        case _:", "            pass"},
			true,
		},
		{
			"nested closure",
			[]string{"def f(on: bool):", "    def g():", "        if on:", "            pass"},
			true,
		},
		{
			"attribute named like it",
			[]string{"def f(on: bool):", "    if box.on:", "        pass"},
			false,
		},
		{"stored", []string{"def f(on: bool):", "    self.value = on"}, false},
		{"passed through", []string{"def f(on: bool):", "    use(on)"}, false},
		{"while only", []string{"def f(on: bool):", "    while on:", "        pass"}, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			flags := collect(t, testCase.lines...).Functions[0].Flags
			if len(flags) != 1 || flags[0].Branch != testCase.want {
				t.Fatalf("flags %+v, want one with Branch %v", flags, testCase.want)
			}
		})
	}
}

func TestCollect_ParamBranchThroughCall(t *testing.T) {
	t.Parallel()

	file := collect(t, "def f(on: bool):", "    if use(on):", "        pass")
	flags := file.Functions[0].Flags
	if len(flags) != 1 || flags[0].Branch {
		t.Fatalf("flags %+v, want one without Branch", flags)
	}
}
