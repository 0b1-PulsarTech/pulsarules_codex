package signatures

import "testing"

func TestCollect_Private(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		source string
		want   bool
	}{
		{"exported function", "package p\n\nfunc Load() {}\n", false},
		{"unexported function", "package p\n\nfunc load() {}\n", true},
		{"method on an exported type", "package p\n\nfunc (repo *Repo) Load() {}\n", false},
		{"generic receiver", "package p\n\nfunc (repo *Repo[Item]) Load() {}\n", false},
		{"method on an unexported type", "package p\n\nfunc (repo *repo) Load() {}\n", true},
		{"unexported method", "package p\n\nfunc (repo Repo) load() {}\n", true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			funcs, _ := collect(t, testCase.source)
			if len(funcs) != 1 || funcs[0].Private != testCase.want {
				t.Fatalf("funcs = %+v, want private %v", funcs, testCase.want)
			}
		})
	}
}
