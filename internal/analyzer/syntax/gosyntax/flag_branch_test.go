package gosyntax

import (
	"testing"
)

func TestFlagBranch(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		body string
		want bool
	}{
		{"if condition", "if on {\n\t\treturn\n\t}", true},
		{"negated if condition", "if !on {\n\t\treturn\n\t}", true},
		{"else if condition", "if false {\n\t} else if on {\n\t}", true},
		{"if init then condition", "if v := 1; on && v > 0 {\n\t}", true},
		{"switch tag", "switch on {\n\tcase true:\n\t}", true},
		{"tagless switch case", "switch {\n\tcase on:\n\t}", true},
		{"nested literal branch", "run := func() {\n\t\tif on {\n\t\t}\n\t}\n\trun()", true},
		{"stored in a field", "box.value = on", false},
		{"passed through", "use(on)", false},
		{"returned", "_ = !on", false},
		{"loop condition only", "for on {\n\t}", false},
		{"other name in condition", "if other {\n\t}", false},
		{"field named like the parameter", "if box.on {\n\t}", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			source := "package x\n\nvar box struct{ value, on bool }\nvar other bool\n\n" +
				"func use(bool) {}\n\nfunc run(on bool) {\n\t" + testCase.body + "\n}\n"
			fns := summarizeSource(t, source, plainSource(), "").Functions
			var got []bool
			for _, fn := range fns {
				if fn.Name != "run" {
					continue
				}
				for _, flag := range fn.Flags {
					got = append(got, flag.Branch)
				}
			}
			if len(got) != 1 || got[0] != testCase.want {
				t.Fatalf("Branch = %v, want [%v]", got, testCase.want)
			}
		})
	}
}

func TestFlagBranchThroughCall(t *testing.T) {
	t.Parallel()

	source := "package x\n\nfunc use(bool) bool { return true }\n\n" +
		"func run(on bool) {\n\tif use(on) {\n\t}\n}\n"
	for _, fn := range summarizeSource(t, source, plainSource(), "").Functions {
		if fn.Name == "run" && fn.Flags[0].Branch {
			t.Fatalf("Branch = true for a bool only passed to a call in the condition")
		}
	}
}
