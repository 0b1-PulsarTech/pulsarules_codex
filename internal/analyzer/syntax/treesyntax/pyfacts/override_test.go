package pyfacts

import "testing"

func TestCollect_Override(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		lines []string
		want  bool
	}{
		{
			"bare decorator",
			[]string{"class A:", "    @override", "    def m(self):", "        pass"},
			true,
		},
		{
			"typing attribute",
			[]string{"class A:", "    @typing.override", "    def m(self):", "        pass"},
			true,
		},
		{
			"stacked decorators",
			[]string{
				"class A:",
				"    @staticmethod",
				"    @override",
				"    def m():",
				"        pass",
			},
			true,
		},
		{
			"other decorator",
			[]string{"class A:", "    @cache", "    def m(self):", "        pass"},
			false,
		},
		{"plain method", []string{"class A:", "    def m(self):", "        pass"}, false},
		{
			"similar name",
			[]string{"class A:", "    @overrides_cache", "    def m(self):", "        pass"},
			false,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			fns := collect(t, testCase.lines...).Functions
			if len(fns) != 1 || fns[0].Override != testCase.want {
				t.Fatalf("functions %+v, want one with Override %v", fns, testCase.want)
			}
		})
	}
}
