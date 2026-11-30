package shellcmd

import (
	"reflect"
	"testing"
)

func TestSegments(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		command string
		want    [][]string
	}{
		{"empty", "", nil},
		{"blank", "  \n ", nil},
		{"one command", "git commit -m x", [][]string{{"git", "commit", "-m", "x"}}},
		{"and", "cd a && rg Foo", [][]string{{"cd", "a"}, {"rg", "Foo"}}},
		{"or", "make || echo no", [][]string{{"make"}, {"echo", "no"}}},
		{"semicolon", "a; b", [][]string{{"a"}, {"b"}}},
		{
			"pipe",
			"go test ./... | grep FAIL",
			[][]string{{"go", "test", "./..."}, {"grep", "FAIL"}},
		},
		{"newline", "a\nb", [][]string{{"a"}, {"b"}}},
		{"empty segments dropped", "a ;; | b", [][]string{{"a"}, {"b"}}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := Segments(testCase.command); !reflect.DeepEqual(got, testCase.want) {
				t.Errorf("Segments(%q) = %q, want %q", testCase.command, got, testCase.want)
			}
		})
	}
}
