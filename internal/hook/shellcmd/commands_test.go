package shellcmd

import (
	"reflect"
	"testing"
)

func TestCommands(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		command string
		want    []Command
	}{
		{"empty", "", nil},
		{"plain", "rg Foo", []Command{{Words: []string{"rg", "Foo"}}}},
		{
			"single quotes keep the spaces",
			"rg 'func NewServer'",
			[]Command{{Words: []string{"rg", "func NewServer"}}},
		},
		{
			"double quotes keep a pipe",
			`grep -E "a|b" x.go`,
			[]Command{{Words: []string{"grep", "-E", "a|b", "x.go"}}},
		},
		{
			"a quoted separator does not split",
			`echo "a && b"`,
			[]Command{{Words: []string{"echo", "a && b"}}},
		},
		{"empty quoted word kept", `a ""`, []Command{{Words: []string{"a", ""}}}},
		{"escaped space", `rg a\ b`, []Command{{Words: []string{"rg", "a b"}}}},
		{
			"escaped quote in double quotes",
			`rg "a\"b"`,
			[]Command{{Words: []string{"rg", `a"b`}}},
		},
		{
			"pipe marks the next command",
			"go test ./... | grep FAIL",
			[]Command{
				{Words: []string{"go", "test", "./..."}},
				{Words: []string{"grep", "FAIL"}, Piped: true},
			},
		},
		{
			"and then pipe",
			"cd a && rg Foo | head",
			[]Command{
				{Words: []string{"cd", "a"}},
				{Words: []string{"rg", "Foo"}},
				{Words: []string{"head"}, Piped: true},
			},
		},
		{
			"or and semicolon do not pipe",
			"a || b; c",
			[]Command{{Words: []string{"a"}}, {Words: []string{"b"}}, {Words: []string{"c"}}},
		},
		{"unterminated quote", `rg "abc`, []Command{{Words: []string{"rg", "abc"}}}},
		{
			"redirect ampersand stays",
			"go test 2>&1",
			[]Command{{Words: []string{"go", "test", "2>&1"}}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := Commands(testCase.command); !reflect.DeepEqual(got, testCase.want) {
				t.Errorf("Commands(%q) = %+v, want %+v", testCase.command, got, testCase.want)
			}
		})
	}
}
