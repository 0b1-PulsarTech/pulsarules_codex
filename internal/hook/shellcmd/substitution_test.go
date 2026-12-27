package shellcmd

import (
	"reflect"
	"testing"
)

func TestCommands_Substitution(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		command string
		want    []Command
	}{
		{
			"each input keeps its own commands", "diff <(cut -f1 a | sort) <(cat b)",
			[]Command{{
				Words: []string{"diff", "<()", "<()"},
				Inputs: []Command{
					{Words: []string{"cut", "-f1", "a"}},
					{Words: []string{"sort"}, Piped: true},
					{Words: []string{"cat", "b"}},
				},
			}},
		},
		{
			"a quoted parenthesis does not close it", "comm <(rg ')' a) b",
			[]Command{{
				Words:  []string{"comm", "<()", "b"},
				Inputs: []Command{{Words: []string{"rg", ")", "a"}}},
			}},
		},
		{
			"a redirect from an input", "sort < <(cat a); ls",
			[]Command{
				{
					Words:     []string{"sort"},
					Redirects: []Redirect{{Op: "<", Target: "<()"}},
					Inputs:    []Command{{Words: []string{"cat", "a"}}},
				},
				{Words: []string{"ls"}},
			},
		},
		{
			"an open one stays a redirect", "diff <(cat a",
			[]Command{{
				Words:     []string{"diff", "a"},
				Redirects: []Redirect{{Op: "<", Target: "(cat"}},
			}},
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
