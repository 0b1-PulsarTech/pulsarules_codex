package facts

import "testing"

func TestFunctionFlagBranch(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want bool
	}{
		{"if condition", "function run(on: boolean) { if (on) {} }\n", true},
		{"ternary in arrow", "const run = (on: boolean) => on ? 1 : 2;\n", true},
		{"method switch", "class A { m(on: boolean) { switch (on) { default: } } }\n", true},
		{"stored", "function run(on: boolean) { box.value = on; }\n", false},
		{"passed through", "function run(on: boolean) { use(on); }\n", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var got []bool
			for _, fn := range functionsOf(t, testCase.text, Options{}).out {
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

func TestFunctionFlagBranchThroughCall(t *testing.T) {
	t.Parallel()

	fns := functionsOf(t, "function run(on: boolean) { if (use(on)) {} }\n", Options{}).out
	if len(fns) != 1 || len(fns[0].Flags) != 1 || fns[0].Flags[0].Branch {
		t.Fatalf("functions %+v, want one flag without Branch", fns)
	}
}
