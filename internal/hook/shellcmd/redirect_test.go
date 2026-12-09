package shellcmd

import (
	"reflect"
	"testing"
)

func TestCommands_Redirects(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		command string
		want    []Command
	}{
		{
			"descriptor duplication is a redirect",
			"go test 2>&1",
			[]Command{{
				Words: []string{"go", "test"}, Redirects: []Redirect{{Op: "2>&", Target: "1"}},
			}},
		},
		{
			"output redirect leaves the words",
			"echo x >> a.go",
			[]Command{{
				Words: []string{"echo", "x"}, Redirects: []Redirect{{Op: ">>", Target: "a.go"}},
			}},
		},
		{
			"glued redirect after a word",
			"echo x>a.go",
			[]Command{{
				Words: []string{"echo", "x"}, Redirects: []Redirect{{Op: ">", Target: "a.go"}},
			}},
		},
		{
			"both streams",
			"make &> log",
			[]Command{{Words: []string{"make"}, Redirects: []Redirect{{Op: "&>", Target: "log"}}}},
		},
		{
			"input redirect leaves the words",
			"tee -a log.txt < a_test.go",
			[]Command{{
				Words:     []string{"tee", "-a", "log.txt"},
				Redirects: []Redirect{{Op: "<", Target: "a_test.go"}},
			}},
		},
		{
			"quoted arrows are words",
			`grep -n ">" a "2>" '>>'`,
			[]Command{{Words: []string{"grep", "-n", ">", "a", "2>", ">>"}}},
		},
		{
			"quoted digit is no descriptor",
			`echo "2">a`,
			[]Command{{
				Words: []string{"echo", "2"}, Redirects: []Redirect{{Op: ">", Target: "a"}},
			}},
		},
		{
			"a bare redirect is a command",
			"> a.go",
			[]Command{{Redirects: []Redirect{{Op: ">", Target: "a.go"}}}},
		},
		{
			"here-string",
			"cat <<< x",
			[]Command{{Words: []string{"cat"}, Redirects: []Redirect{{Op: "<<<", Target: "x"}}}},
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
