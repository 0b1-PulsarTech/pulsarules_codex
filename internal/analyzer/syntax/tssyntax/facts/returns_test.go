package facts

import "testing"

func TestCollect_ReturnsAndPrivate(t *testing.T) {
	t.Parallel()

	type fact struct {
		returns string
		private bool
	}
	testCases := []struct {
		name   string
		source string
		want   fact
	}{
		{
			"declared", "function load(): Promise<Record<string, any>> { return row; }",
			fact{returns: "Promise<Record<string, any>>"},
		},
		{"inferred", "function load() { return row; }", fact{}},
		{
			"private method", "class Repo { private load(): Row { return row; } }",
			fact{returns: "Row", private: true},
		},
		{
			"protected method", "class Repo { protected load(): Row { return row; } }",
			fact{returns: "Row", private: true},
		},
		{"hash method", "class Repo { #load(): Row { return row; } }", fact{"Row", true}},
		{"public method", "class Repo { load(): Row { return row; } }", fact{returns: "Row"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			file := collectOf(t, testCase.source, Options{})
			if len(file.Functions) != 1 {
				t.Fatalf("functions = %d, want 1", len(file.Functions))
			}
			got := fact{file.Functions[0].Returns, file.Functions[0].Private}
			if got != testCase.want {
				t.Errorf("fact = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
